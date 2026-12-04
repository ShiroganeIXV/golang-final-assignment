package repository

import (
	"context"

	"sachviet/internal/model"
)

func (s *Store) ListReviews(ctx context.Context, bookID int64, page, size int) ([]model.Review, int, error) {
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM reviews WHERE book_id = $1`, bookID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.pool.Query(ctx, `SELECT r.id, r.book_id, r.user_id, u.full_name, r.rating, r.comment, r.created_at
		FROM reviews r JOIN users u ON u.id = r.user_id WHERE r.book_id = $1
		ORDER BY r.created_at DESC LIMIT $2 OFFSET $3`, bookID, size, (page-1)*size)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []model.Review{}
	for rows.Next() {
		var r model.Review
		if err := rows.Scan(&r.ID, &r.BookID, &r.UserID, &r.UserName, &r.Rating, &r.Comment, &r.CreatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, r)
	}
	return out, total, rows.Err()
}

func (s *Store) ReviewSummary(ctx context.Context, bookID int64) (model.ReviewSummary, error) {
	var sum model.ReviewSummary
	rows, err := s.pool.Query(ctx, `SELECT rating, count(*) FROM reviews WHERE book_id = $1 GROUP BY rating`, bookID)
	if err != nil {
		return sum, err
	}
	defer rows.Close()
	totalStars := 0
	for rows.Next() {
		var rating, n int
		if err := rows.Scan(&rating, &n); err != nil {
			return sum, err
		}
		if rating >= 1 && rating <= 5 {
			sum.Distribution[rating-1] = n
		}
		sum.Count += n
		totalStars += rating * n
	}
	if sum.Count > 0 {
		sum.Average = float64(totalStars*100/sum.Count) / 100
	}
	return sum, rows.Err()
}

func (s *Store) UpsertReview(ctx context.Context, r model.Review) (model.Review, error) {
	err := s.pool.QueryRow(ctx, `INSERT INTO reviews (book_id, user_id, rating, comment) VALUES ($1, $2, $3, $4)
		ON CONFLICT (book_id, user_id) DO UPDATE SET rating = EXCLUDED.rating, comment = EXCLUDED.comment, created_at = now()
		RETURNING id, created_at, (SELECT full_name FROM users WHERE id = $2)`,
		r.BookID, r.UserID, r.Rating, r.Comment).Scan(&r.ID, &r.CreatedAt, &r.UserName)
	if isForeignKeyViolation(err) {
		return r, model.ErrNotFound
	}
	return r, err
}

func (s *Store) DeleteReview(ctx context.Context, id, userID int64, isAdmin bool) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM reviews WHERE id = $1 AND ($3 OR user_id = $2)`, id, userID, isAdmin)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return model.ErrNotFound
	}
	return nil
}
