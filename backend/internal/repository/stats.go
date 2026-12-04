package repository

import (
	"context"

	"sachviet/internal/model"
)

func (s *Store) Overview(ctx context.Context) (model.Overview, error) {
	var o model.Overview
	err := s.pool.QueryRow(ctx, `SELECT
		(SELECT coalesce(sum(total), 0) FROM orders WHERE status = 'delivered'),
		(SELECT count(*) FROM orders),
		(SELECT count(*) FROM orders WHERE status = 'pending'),
		(SELECT count(*) FROM users WHERE role = 'customer'),
		(SELECT count(*) FROM books),
		(SELECT count(*) FROM books WHERE stock = 0)`).Scan(&o.Revenue, &o.Orders, &o.PendingOrders, &o.Customers, &o.Books, &o.OutOfStock)
	return o, err
}

func (s *Store) MonthlyRevenue(ctx context.Context, months int) ([]model.MonthlyRevenue, error) {
	rows, err := s.pool.Query(ctx, `WITH m AS (
			SELECT generate_series(date_trunc('month', now() AT TIME ZONE 'Asia/Ho_Chi_Minh') - make_interval(months => $1 - 1),
				date_trunc('month', now() AT TIME ZONE 'Asia/Ho_Chi_Minh'), interval '1 month') AS month
		)
		SELECT to_char(m.month, 'YYYY-MM'), coalesce(sum(o.total) FILTER (WHERE o.status = 'delivered'), 0), count(o.id)
		FROM m LEFT JOIN orders o ON date_trunc('month', o.created_at AT TIME ZONE 'Asia/Ho_Chi_Minh') = m.month
		GROUP BY m.month ORDER BY m.month`, months)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.MonthlyRevenue{}
	for rows.Next() {
		var r model.MonthlyRevenue
		if err := rows.Scan(&r.Month, &r.Revenue, &r.Orders); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) TopBooks(ctx context.Context, limit int) ([]model.TopBook, error) {
	rows, err := s.pool.Query(ctx, `SELECT b.id, b.title, b.cover_url, sum(oi.quantity), sum(oi.line_total)::bigint
		FROM order_items oi JOIN orders o ON o.id = oi.order_id AND o.status <> 'cancelled'
		JOIN books b ON b.id = oi.book_id
		GROUP BY b.id ORDER BY sum(oi.quantity) DESC, b.id LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.TopBook{}
	for rows.Next() {
		var t model.TopBook
		if err := rows.Scan(&t.BookID, &t.Title, &t.CoverURL, &t.Sold, &t.Revenue); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
