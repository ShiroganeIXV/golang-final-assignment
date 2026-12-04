package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"sachviet/internal/model"
)

var vietnamTime = time.FixedZone("ICT", 7*3600)

const orderColumns = `o.id, o.code, o.user_id, u.full_name, u.email, o.status, o.payment_method, o.payment_status,
	o.shipping_name, o.shipping_phone, o.shipping_address, o.subtotal, o.shipping_fee, o.total, o.note,
	(SELECT coalesce(sum(quantity), 0) FROM order_items WHERE order_id = o.id), o.created_at, o.updated_at`

func scanOrder(row pgx.Row) (model.Order, error) {
	var o model.Order
	err := row.Scan(&o.ID, &o.Code, &o.UserID, &o.CustomerName, &o.CustomerEmail, &o.Status, &o.PaymentMethod, &o.PaymentStatus,
		&o.ShippingName, &o.ShippingPhone, &o.ShippingAddress, &o.Subtotal, &o.ShippingFee, &o.Total, &o.Note,
		&o.ItemCount, &o.CreatedAt, &o.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return o, model.ErrNotFound
	}
	return o, err
}

func (s *Store) CreateOrder(ctx context.Context, in model.NewOrder, shippingFee func(int) int) (model.Order, error) {
	var orderID int64
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(20261204)`); err != nil {
			return err
		}
		ids := make([]int64, len(in.Lines))
		for i, l := range in.Lines {
			ids[i] = l.BookID
		}
		rows, err := tx.Query(ctx, `SELECT id, title, price, stock FROM books WHERE id = ANY($1) ORDER BY id FOR UPDATE`, ids)
		if err != nil {
			return err
		}
		type stockInfo struct {
			title string
			price int
			stock int
		}
		books := map[int64]stockInfo{}
		for rows.Next() {
			var id int64
			var info stockInfo
			if err := rows.Scan(&id, &info.title, &info.price, &info.stock); err != nil {
				rows.Close()
				return err
			}
			books[id] = info
		}
		rows.Close()
		subtotal := 0
		outOfStock := model.NewValidationError()
		for i, l := range in.Lines {
			info, ok := books[l.BookID]
			if !ok {
				outOfStock.Add(fmt.Sprintf("items[%d]", i), "sách không tồn tại")
				continue
			}
			if info.stock < l.Quantity {
				outOfStock.Add(fmt.Sprintf("items[%d]", i), fmt.Sprintf("“%s” chỉ còn %d cuốn", info.title, info.stock))
				continue
			}
			subtotal += info.price * l.Quantity
		}
		if err := outOfStock.OrNil(); err != nil {
			return err
		}
		day := time.Now().In(vietnamTime).Format("060102")
		var seq int
		if err := tx.QueryRow(ctx, `SELECT count(*) + 1 FROM orders WHERE code LIKE $1`, "SV"+day+"%").Scan(&seq); err != nil {
			return err
		}
		fee := shippingFee(subtotal)
		code := fmt.Sprintf("SV%s%04d", day, seq)
		if err := tx.QueryRow(ctx, `INSERT INTO orders (code, user_id, payment_method, shipping_name, shipping_phone, shipping_address, subtotal, shipping_fee, total, note)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING id`,
			code, in.UserID, in.PaymentMethod, in.ShippingName, in.ShippingPhone, in.ShippingAddress, subtotal, fee, subtotal+fee, in.Note).Scan(&orderID); err != nil {
			return err
		}
		for _, l := range in.Lines {
			info := books[l.BookID]
			if _, err := tx.Exec(ctx, `INSERT INTO order_items (order_id, book_id, title, unit_price, quantity, line_total) VALUES ($1, $2, $3, $4, $5, $6)`,
				orderID, l.BookID, info.title, info.price, l.Quantity, info.price*l.Quantity); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `UPDATE books SET stock = stock - $2, sold_count = sold_count + $2, updated_at = now() WHERE id = $1`, l.BookID, l.Quantity); err != nil {
				return err
			}
		}
		_, err = tx.Exec(ctx, `DELETE FROM cart_items WHERE user_id = $1 AND book_id = ANY($2)`, in.UserID, ids)
		return err
	})
	if err != nil {
		return model.Order{}, err
	}
	return s.GetOrder(ctx, orderID)
}

func (s *Store) GetOrder(ctx context.Context, id int64) (model.Order, error) {
	o, err := scanOrder(s.pool.QueryRow(ctx, `SELECT `+orderColumns+` FROM orders o JOIN users u ON u.id = o.user_id WHERE o.id = $1`, id))
	if err != nil {
		return o, err
	}
	rows, err := s.pool.Query(ctx, `SELECT oi.book_id, oi.title, b.cover_url, oi.unit_price, oi.quantity, oi.line_total
		FROM order_items oi JOIN books b ON b.id = oi.book_id WHERE oi.order_id = $1 ORDER BY oi.id`, id)
	if err != nil {
		return o, err
	}
	defer rows.Close()
	o.Items = []model.OrderItem{}
	for rows.Next() {
		var it model.OrderItem
		if err := rows.Scan(&it.BookID, &it.Title, &it.CoverURL, &it.UnitPrice, &it.Quantity, &it.LineTotal); err != nil {
			return o, err
		}
		o.Items = append(o.Items, it)
	}
	return o, rows.Err()
}

func (s *Store) ListOrders(ctx context.Context, f model.OrderFilter) ([]model.Order, int, error) {
	var where []string
	var args []any
	arg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}
	if f.UserID > 0 {
		where = append(where, "o.user_id = "+arg(f.UserID))
	}
	if f.Status != "" {
		where = append(where, "o.status = "+arg(f.Status))
	}
	if q := strings.TrimSpace(f.Query); q != "" {
		p := arg("%" + q + "%")
		where = append(where, fmt.Sprintf("(o.code ILIKE %[1]s OR o.shipping_name ILIKE %[1]s OR u.email ILIKE %[1]s OR o.shipping_phone ILIKE %[1]s)", p))
	}
	cond := ""
	if len(where) > 0 {
		cond = "WHERE " + strings.Join(where, " AND ")
	}
	var total int
	if err := s.pool.QueryRow(ctx, "SELECT count(*) FROM orders o JOIN users u ON u.id = o.user_id "+cond, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.pool.Query(ctx, fmt.Sprintf("SELECT %s FROM orders o JOIN users u ON u.id = o.user_id %s ORDER BY o.created_at DESC, o.id DESC LIMIT %s OFFSET %s",
		orderColumns, cond, arg(f.PageSize), arg((f.Page-1)*f.PageSize)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []model.Order{}
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, o)
	}
	return out, total, rows.Err()
}

func (s *Store) UpdateOrderStatus(ctx context.Context, id int64, next string, allowed func(from, to string) bool) (model.Order, string, error) {
	var previous string
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var method, payment string
		err := tx.QueryRow(ctx, `SELECT status, payment_method, payment_status FROM orders WHERE id = $1 FOR UPDATE`, id).Scan(&previous, &method, &payment)
		if errors.Is(err, pgx.ErrNoRows) {
			return model.ErrNotFound
		}
		if err != nil {
			return err
		}
		if !allowed(previous, next) {
			return model.ErrInvalidStatus
		}
		switch {
		case next == model.OrderDelivered:
			payment = "paid"
		case next == model.OrderCancelled && payment == "paid":
			payment = "refunded"
		case next == model.OrderConfirmed && method != "cod":
			payment = "paid"
		}
		if _, err := tx.Exec(ctx, `UPDATE orders SET status = $2, payment_status = $3, updated_at = now() WHERE id = $1`, id, next, payment); err != nil {
			return err
		}
		if next == model.OrderCancelled {
			_, err := tx.Exec(ctx, `UPDATE books b SET stock = b.stock + oi.quantity, sold_count = greatest(b.sold_count - oi.quantity, 0), updated_at = now()
				FROM order_items oi WHERE oi.order_id = $1 AND oi.book_id = b.id`, id)
			return err
		}
		return nil
	})
	if err != nil {
		return model.Order{}, previous, err
	}
	o, err := s.GetOrder(ctx, id)
	return o, previous, err
}
