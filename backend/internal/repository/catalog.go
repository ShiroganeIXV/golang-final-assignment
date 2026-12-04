package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"sachviet/internal/model"
	"sachviet/internal/textutil"
)

func (s *Store) ListCategories(ctx context.Context) ([]model.Category, error) {
	rows, err := s.pool.Query(ctx, `SELECT c.id, c.name, c.slug, c.description, count(bc.book_id)
		FROM categories c LEFT JOIN book_categories bc ON bc.category_id = c.id
		GROUP BY c.id ORDER BY count(bc.book_id) DESC, c.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Category{}
	for rows.Next() {
		var c model.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Slug, &c.Description, &c.BookCount); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) CreateCategory(ctx context.Context, name, description string) (model.Category, error) {
	c := model.Category{Name: name, Description: description, Slug: textutil.Slugify(name)}
	err := s.pool.QueryRow(ctx, `INSERT INTO categories (name, slug, description) VALUES ($1, $2, $3) RETURNING id`,
		c.Name, c.Slug, c.Description).Scan(&c.ID)
	if isUniqueViolation(err) {
		return c, fieldError("name", "tên thể loại đã tồn tại")
	}
	return c, err
}

func (s *Store) UpdateCategory(ctx context.Context, id int64, name, description string) (model.Category, error) {
	c := model.Category{ID: id, Name: name, Description: description, Slug: textutil.Slugify(name)}
	tag, err := s.pool.Exec(ctx, `UPDATE categories SET name = $2, slug = $3, description = $4 WHERE id = $1`, id, c.Name, c.Slug, c.Description)
	if isUniqueViolation(err) {
		return c, fieldError("name", "tên thể loại đã tồn tại")
	}
	if err == nil && tag.RowsAffected() == 0 {
		return c, model.ErrNotFound
	}
	return c, err
}

func (s *Store) DeleteCategory(ctx context.Context, id int64) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM categories WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return model.ErrNotFound
	}
	return nil
}

func (s *Store) ListAuthors(ctx context.Context, query string, page, size int) ([]model.Author, int, error) {
	pattern := "%" + query + "%"
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM authors WHERE name ILIKE $1`, pattern).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.pool.Query(ctx, `SELECT a.id, a.name, a.slug, count(ba.book_id) AS n
		FROM authors a LEFT JOIN book_authors ba ON ba.author_id = a.id
		WHERE a.name ILIKE $1 GROUP BY a.id ORDER BY n DESC, a.name LIMIT $2 OFFSET $3`, pattern, size, (page-1)*size)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []model.Author{}
	for rows.Next() {
		var a model.Author
		if err := rows.Scan(&a.ID, &a.Name, &a.Slug, &a.BookCount); err != nil {
			return nil, 0, err
		}
		out = append(out, a)
	}
	return out, total, rows.Err()
}

func (s *Store) GetAuthor(ctx context.Context, id int64) (model.Author, error) {
	var a model.Author
	err := s.pool.QueryRow(ctx, `SELECT a.id, a.name, a.slug, (SELECT count(*) FROM book_authors WHERE author_id = a.id)
		FROM authors a WHERE a.id = $1`, id).Scan(&a.ID, &a.Name, &a.Slug, &a.BookCount)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, model.ErrNotFound
	}
	return a, err
}
