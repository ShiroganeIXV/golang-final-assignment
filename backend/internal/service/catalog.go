package service

import (
	"context"
	"strings"

	"sachviet/internal/model"
)

type CatalogService struct {
	repo Repository
}

var validSorts = map[string]bool{
	model.SortNewest: true, model.SortPriceAsc: true, model.SortPriceDesc: true, model.SortRating: true,
	model.SortBestseller: true, model.SortPopular: true, model.SortTitle: true,
}

func (s *CatalogService) ListBooks(ctx context.Context, f model.BookFilter) (model.Page[model.Book], error) {
	f.Page, f.PageSize = normalizePage(f.Page, f.PageSize, 24, 100)
	if !validSorts[f.Sort] {
		f.Sort = model.SortPopular
	}
	f.Query = strings.TrimSpace(f.Query)
	if f.MinPrice < 0 {
		f.MinPrice = 0
	}
	if f.MaxPrice > 0 && f.MinPrice > f.MaxPrice {
		f.MinPrice, f.MaxPrice = f.MaxPrice, f.MinPrice
	}
	books, total, err := s.repo.ListBooks(ctx, f)
	if err != nil {
		return model.Page[model.Book]{}, err
	}
	return model.NewPage(books, total, f.Page, f.PageSize), nil
}

func (s *CatalogService) GetBook(ctx context.Context, id int64) (model.Book, error) {
	if id <= 0 {
		return model.Book{}, model.ErrNotFound
	}
	return s.repo.GetBook(ctx, id)
}

func (s *CatalogService) RelatedBooks(ctx context.Context, id int64) ([]model.Book, error) {
	books, err := s.repo.RelatedBooks(ctx, id, 8)
	if books == nil {
		books = []model.Book{}
	}
	return books, err
}

func (s *CatalogService) Categories(ctx context.Context) ([]model.Category, error) {
	return s.repo.ListCategories(ctx)
}

func (s *CatalogService) Authors(ctx context.Context, query string, page, size int) (model.Page[model.Author], error) {
	page, size = normalizePage(page, size, 30, 100)
	items, total, err := s.repo.ListAuthors(ctx, strings.TrimSpace(query), page, size)
	if err != nil {
		return model.Page[model.Author]{}, err
	}
	return model.NewPage(items, total, page, size), nil
}

func (s *CatalogService) Author(ctx context.Context, id int64) (model.Author, error) {
	return s.repo.GetAuthor(ctx, id)
}

func ValidateBookInput(in *model.BookInput) error {
	v := model.NewValidationError()
	in.Title = strings.TrimSpace(in.Title)
	in.OriginalTitle = strings.TrimSpace(in.OriginalTitle)
	in.ISBN13 = strings.ReplaceAll(strings.TrimSpace(in.ISBN13), "-", "")
	in.Description = strings.TrimSpace(in.Description)
	in.CoverURL = strings.TrimSpace(in.CoverURL)
	in.Language = strings.TrimSpace(in.Language)
	if in.Language == "" {
		in.Language = "vi"
	}
	if n := textLen(in.Title); n < 1 || n > 300 {
		v.Add("title", "tên sách phải từ 1 đến 300 ký tự")
	}
	if in.ISBN13 != "" && !isbnPattern.MatchString(in.ISBN13) {
		v.Add("isbn13", "ISBN-13 phải gồm 13 chữ số, bắt đầu bằng 978 hoặc 979")
	}
	if in.CoverURL != "" && !strings.HasPrefix(in.CoverURL, "http://") && !strings.HasPrefix(in.CoverURL, "https://") {
		v.Add("coverUrl", "đường dẫn ảnh bìa phải bắt đầu bằng http:// hoặc https://")
	}
	if in.Price < 1000 || in.Price > 10000000 {
		v.Add("price", "giá bán phải từ 1.000đ đến 10.000.000đ")
	}
	if in.Stock < 0 || in.Stock > 100000 {
		v.Add("stock", "tồn kho phải từ 0 đến 100.000")
	}
	if in.PublicationYear != nil && (*in.PublicationYear < -3000 || *in.PublicationYear > 2100) {
		v.Add("publicationYear", "năm xuất bản không hợp lệ")
	}
	var names []string
	seen := map[string]bool{}
	for _, n := range in.AuthorNames {
		n = strings.TrimSpace(n)
		if n != "" && !seen[n] {
			seen[n] = true
			names = append(names, n)
		}
	}
	in.AuthorNames = names
	if len(names) == 0 {
		v.Add("authorNames", "cần ít nhất một tác giả")
	}
	if len(in.CategoryIDs) == 0 {
		v.Add("categoryIds", "cần chọn ít nhất một thể loại")
	}
	return v.OrNil()
}
