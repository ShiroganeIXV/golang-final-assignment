package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"sachviet/internal/model"
	"sachviet/internal/textutil"
)

type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

const bookColumns = `b.id, b.title, b.original_title, b.slug, coalesce(b.isbn13, ''), b.description, b.cover_url,
	b.price, b.stock, b.publication_year, b.language, b.average_rating::float8, b.ratings_count, b.sold_count, b.created_at, b.updated_at`

func scanBook(row pgx.Row) (model.Book, error) {
	var b model.Book
	var year *int16
	err := row.Scan(&b.ID, &b.Title, &b.OriginalTitle, &b.Slug, &b.ISBN13, &b.Description, &b.CoverURL,
		&b.Price, &b.Stock, &year, &b.Language, &b.AverageRating, &b.RatingsCount, &b.SoldCount, &b.CreatedAt, &b.UpdatedAt)
	if year != nil {
		y := int(*year)
		b.PublicationYear = &y
	}
	b.Authors = []model.AuthorRef{}
	b.Categories = []model.CategoryRef{}
	return b, err
}

func bookOrder(sort string) string {
	switch sort {
	case model.SortPriceAsc:
		return "b.price ASC, b.id"
	case model.SortPriceDesc:
		return "b.price DESC, b.id"
	case model.SortRating:
		return "b.average_rating DESC, b.ratings_count DESC, b.id"
	case model.SortBestseller:
		return "b.sold_count DESC, b.id"
	case model.SortTitle:
		return "b.title ASC, b.id"
	case model.SortNewest:
		return "b.created_at DESC, b.id DESC"
	}
	return "b.ratings_count DESC, b.id"
}

func (s *Store) ListBooks(ctx context.Context, f model.BookFilter) ([]model.Book, int, error) {
	var where []string
	var args []any
	arg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}
	if q := strings.TrimSpace(f.Query); q != "" {
		p := arg("%" + q + "%")
		where = append(where, fmt.Sprintf(`(b.title ILIKE %[1]s OR b.original_title ILIKE %[1]s OR b.isbn13 = %[2]s OR EXISTS (
			SELECT 1 FROM book_authors ba JOIN authors a ON a.id = ba.author_id WHERE ba.book_id = b.id AND a.name ILIKE %[1]s))`, p, arg(q)))
	}
	if f.CategoryID > 0 {
		where = append(where, "EXISTS (SELECT 1 FROM book_categories bc WHERE bc.book_id = b.id AND bc.category_id = "+arg(f.CategoryID)+")")
	}
	if f.AuthorID > 0 {
		where = append(where, "EXISTS (SELECT 1 FROM book_authors ba WHERE ba.book_id = b.id AND ba.author_id = "+arg(f.AuthorID)+")")
	}
	if f.MinPrice > 0 {
		where = append(where, "b.price >= "+arg(f.MinPrice))
	}
	if f.MaxPrice > 0 {
		where = append(where, "b.price <= "+arg(f.MaxPrice))
	}
	if f.MinRating > 0 {
		where = append(where, "b.average_rating >= "+arg(f.MinRating))
	}
	if f.InStock {
		where = append(where, "b.stock > 0")
	}
	cond := ""
	if len(where) > 0 {
		cond = "WHERE " + strings.Join(where, " AND ")
	}
	var total int
	if err := s.pool.QueryRow(ctx, "SELECT count(*) FROM books b "+cond, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	query := fmt.Sprintf("SELECT %s FROM books b %s ORDER BY %s LIMIT %s OFFSET %s",
		bookColumns, cond, bookOrder(f.Sort), arg(f.PageSize), arg((f.Page-1)*f.PageSize))
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var books []model.Book
	for rows.Next() {
		b, err := scanBook(rows)
		if err != nil {
			return nil, 0, err
		}
		books = append(books, b)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	if err := s.attachRelations(ctx, books); err != nil {
		return nil, 0, err
	}
	return books, total, nil
}

func (s *Store) attachRelations(ctx context.Context, books []model.Book) error {
	if len(books) == 0 {
		return nil
	}
	ids := make([]int64, len(books))
	index := make(map[int64]int, len(books))
	for i, b := range books {
		ids[i] = b.ID
		index[b.ID] = i
	}
	rows, err := s.pool.Query(ctx, `SELECT ba.book_id, a.id, a.name, a.slug FROM book_authors ba
		JOIN authors a ON a.id = ba.author_id WHERE ba.book_id = ANY($1) ORDER BY ba.book_id, ba.position`, ids)
	if err != nil {
		return err
	}
	for rows.Next() {
		var bookID int64
		var a model.AuthorRef
		if err := rows.Scan(&bookID, &a.ID, &a.Name, &a.Slug); err != nil {
			rows.Close()
			return err
		}
		books[index[bookID]].Authors = append(books[index[bookID]].Authors, a)
	}
	rows.Close()
	rows, err = s.pool.Query(ctx, `SELECT bc.book_id, c.id, c.name, c.slug FROM book_categories bc
		JOIN categories c ON c.id = bc.category_id WHERE bc.book_id = ANY($1) ORDER BY bc.book_id, c.id`, ids)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var bookID int64
		var c model.CategoryRef
		if err := rows.Scan(&bookID, &c.ID, &c.Name, &c.Slug); err != nil {
			return err
		}
		books[index[bookID]].Categories = append(books[index[bookID]].Categories, c)
	}
	return rows.Err()
}

func (s *Store) GetBook(ctx context.Context, id int64) (model.Book, error) {
	b, err := scanBook(s.pool.QueryRow(ctx, "SELECT "+bookColumns+" FROM books b WHERE b.id = $1", id))
	if errors.Is(err, pgx.ErrNoRows) {
		return b, model.ErrNotFound
	}
	if err != nil {
		return b, err
	}
	list := []model.Book{b}
	if err := s.attachRelations(ctx, list); err != nil {
		return b, err
	}
	return list[0], nil
}

func (s *Store) GetBooksByIDs(ctx context.Context, ids []int64) ([]model.Book, error) {
	rows, err := s.pool.Query(ctx, "SELECT "+bookColumns+" FROM books b WHERE b.id = ANY($1)", ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var books []model.Book
	for rows.Next() {
		b, err := scanBook(rows)
		if err != nil {
			return nil, err
		}
		books = append(books, b)
	}
	return books, rows.Err()
}

func (s *Store) RelatedBooks(ctx context.Context, id int64, limit int) ([]model.Book, error) {
	rows, err := s.pool.Query(ctx, "SELECT "+bookColumns+` FROM books b
		WHERE b.id <> $1 AND EXISTS (
			SELECT 1 FROM book_categories bc WHERE bc.book_id = b.id
			AND bc.category_id IN (SELECT category_id FROM book_categories WHERE book_id = $1))
		ORDER BY b.ratings_count DESC LIMIT $2`, id, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var books []model.Book
	for rows.Next() {
		b, err := scanBook(rows)
		if err != nil {
			return nil, err
		}
		books = append(books, b)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return books, s.attachRelations(ctx, books)
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func isForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23503"
}

func (s *Store) CreateBook(ctx context.Context, in model.BookInput) (model.Book, error) {
	var id int64
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var year any
		if in.PublicationYear != nil {
			year = int16(*in.PublicationYear)
		}
		var isbn any
		if in.ISBN13 != "" {
			isbn = in.ISBN13
		}
		if err := tx.QueryRow(ctx, `INSERT INTO books (title, original_title, slug, isbn13, description, cover_url, price, stock, publication_year, language)
			VALUES ($1, $2, 'tam-' || md5(random()::text), $3, $4, $5, $6, $7, $8, $9) RETURNING id`,
			in.Title, in.OriginalTitle, isbn, in.Description, in.CoverURL, in.Price, in.Stock, year, in.Language).Scan(&id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE books SET slug = $2 WHERE id = $1`, id, fmt.Sprintf("%s-%d", textutil.Slugify(in.Title), id)); err != nil {
			return err
		}
		return writeBookRelations(ctx, tx, id, in)
	})
	if err != nil {
		if isForeignKeyViolation(err) {
			return model.Book{}, fieldError("categoryIds", "thể loại không tồn tại")
		}
		return model.Book{}, err
	}
	return s.GetBook(ctx, id)
}

func (s *Store) UpdateBook(ctx context.Context, id int64, in model.BookInput) (model.Book, error) {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var year any
		if in.PublicationYear != nil {
			year = int16(*in.PublicationYear)
		}
		var isbn any
		if in.ISBN13 != "" {
			isbn = in.ISBN13
		}
		tag, err := tx.Exec(ctx, `UPDATE books SET title = $2, original_title = $3, slug = $4, isbn13 = $5, description = $6,
			cover_url = $7, price = $8, stock = $9, publication_year = $10, language = $11, updated_at = now() WHERE id = $1`,
			id, in.Title, in.OriginalTitle, fmt.Sprintf("%s-%d", textutil.Slugify(in.Title), id), isbn, in.Description,
			in.CoverURL, in.Price, in.Stock, year, in.Language)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return model.ErrNotFound
		}
		if _, err := tx.Exec(ctx, `DELETE FROM book_authors WHERE book_id = $1`, id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM book_categories WHERE book_id = $1`, id); err != nil {
			return err
		}
		return writeBookRelations(ctx, tx, id, in)
	})
	if err != nil {
		if isForeignKeyViolation(err) {
			return model.Book{}, fieldError("categoryIds", "thể loại không tồn tại")
		}
		return model.Book{}, err
	}
	return s.GetBook(ctx, id)
}

func writeBookRelations(ctx context.Context, tx pgx.Tx, bookID int64, in model.BookInput) error {
	for i, name := range in.AuthorNames {
		var authorID int64
		err := tx.QueryRow(ctx, `INSERT INTO authors (name, slug) VALUES ($1, $2)
			ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name RETURNING id`, name, textutil.Slugify(name)+"-"+fmt.Sprint(bookID)).Scan(&authorID)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO book_authors (book_id, author_id, position) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, bookID, authorID, i+1); err != nil {
			return err
		}
	}
	for _, cid := range in.CategoryIDs {
		if _, err := tx.Exec(ctx, `INSERT INTO book_categories (book_id, category_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, bookID, cid); err != nil {
			return err
		}
	}
	return nil
}

func fieldError(field, msg string) error {
	v := model.NewValidationError()
	v.Add(field, msg)
	return v
}

func (s *Store) DeleteBook(ctx context.Context, id int64) error {
	var used bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM order_items WHERE book_id = $1)`, id).Scan(&used); err != nil {
		return err
	}
	if used {
		return fieldError("id", "sách đã có trong đơn hàng, chỉ có thể đặt tồn kho về 0")
	}
	tag, err := s.pool.Exec(ctx, `DELETE FROM books WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return model.ErrNotFound
	}
	return nil
}
