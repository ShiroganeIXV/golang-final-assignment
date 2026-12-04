package repository

import (
	"context"

	"sachviet/internal/model"
)

func (s *Store) CartItems(ctx context.Context, userID int64) ([]model.CartItem, error) {
	rows, err := s.pool.Query(ctx, `SELECT b.id, b.title, b.slug, b.cover_url, b.price, b.stock, c.quantity, c.added_at
		FROM cart_items c JOIN books b ON b.id = c.book_id WHERE c.user_id = $1 ORDER BY c.added_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.CartItem{}
	for rows.Next() {
		var it model.CartItem
		if err := rows.Scan(&it.BookID, &it.Title, &it.Slug, &it.CoverURL, &it.Price, &it.Stock, &it.Quantity, &it.AddedAt); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (s *Store) SetCartItem(ctx context.Context, userID, bookID int64, quantity int) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO cart_items (user_id, book_id, quantity) VALUES ($1, $2, $3)
		ON CONFLICT (user_id, book_id) DO UPDATE SET quantity = EXCLUDED.quantity`, userID, bookID, quantity)
	if isForeignKeyViolation(err) {
		return model.ErrNotFound
	}
	return err
}

func (s *Store) RemoveCartItem(ctx context.Context, userID, bookID int64) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM cart_items WHERE user_id = $1 AND book_id = $2`, userID, bookID)
	return err
}

func (s *Store) ClearCart(ctx context.Context, userID int64) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM cart_items WHERE user_id = $1`, userID)
	return err
}
