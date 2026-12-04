package service

import (
	"context"
	"strings"

	"sachviet/internal/model"
)

type AdminService struct {
	repo Repository
}

type Dashboard struct {
	Overview model.Overview         `json:"overview"`
	Monthly  []model.MonthlyRevenue `json:"monthly"`
	TopBooks []model.TopBook        `json:"topBooks"`
}

func (s *AdminService) Dashboard(ctx context.Context) (Dashboard, error) {
	var d Dashboard
	var err error
	if d.Overview, err = s.repo.Overview(ctx); err != nil {
		return d, err
	}
	if d.Monthly, err = s.repo.MonthlyRevenue(ctx, 12); err != nil {
		return d, err
	}
	d.TopBooks, err = s.repo.TopBooks(ctx, 10)
	return d, err
}

func (s *AdminService) CreateBook(ctx context.Context, in model.BookInput) (model.Book, error) {
	if err := ValidateBookInput(&in); err != nil {
		return model.Book{}, err
	}
	return s.repo.CreateBook(ctx, in)
}

func (s *AdminService) UpdateBook(ctx context.Context, id int64, in model.BookInput) (model.Book, error) {
	if err := ValidateBookInput(&in); err != nil {
		return model.Book{}, err
	}
	return s.repo.UpdateBook(ctx, id, in)
}

func (s *AdminService) DeleteBook(ctx context.Context, id int64) error {
	return s.repo.DeleteBook(ctx, id)
}

type CategoryInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (in *CategoryInput) validate() error {
	v := model.NewValidationError()
	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(in.Description)
	if n := textLen(in.Name); n < 2 || n > 100 {
		v.Add("name", "tên thể loại phải từ 2 đến 100 ký tự")
	}
	if textLen(in.Description) > 1000 {
		v.Add("description", "mô tả tối đa 1000 ký tự")
	}
	return v.OrNil()
}

func (s *AdminService) CreateCategory(ctx context.Context, in CategoryInput) (model.Category, error) {
	if err := in.validate(); err != nil {
		return model.Category{}, err
	}
	return s.repo.CreateCategory(ctx, in.Name, in.Description)
}

func (s *AdminService) UpdateCategory(ctx context.Context, id int64, in CategoryInput) (model.Category, error) {
	if err := in.validate(); err != nil {
		return model.Category{}, err
	}
	return s.repo.UpdateCategory(ctx, id, in.Name, in.Description)
}

func (s *AdminService) DeleteCategory(ctx context.Context, id int64) error {
	return s.repo.DeleteCategory(ctx, id)
}

func (s *AdminService) Users(ctx context.Context, query string, page, size int) (model.Page[model.User], error) {
	page, size = normalizePage(page, size, 20, 100)
	items, total, err := s.repo.ListUsers(ctx, strings.TrimSpace(query), page, size)
	if err != nil {
		return model.Page[model.User]{}, err
	}
	return model.NewPage(items, total, page, size), nil
}
