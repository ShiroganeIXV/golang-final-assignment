package service

import (
	"context"
	"strings"

	"sachviet/internal/model"
)

type ReviewService struct {
	repo Repository
}

type ReviewInput struct {
	Rating  int    `json:"rating"`
	Comment string `json:"comment"`
}

type ReviewPage struct {
	model.Page[model.Review]
	Summary model.ReviewSummary `json:"summary"`
}

func (s *ReviewService) List(ctx context.Context, bookID int64, page, size int) (ReviewPage, error) {
	page, size = normalizePage(page, size, 10, 50)
	if _, err := s.repo.GetBook(ctx, bookID); err != nil {
		return ReviewPage{}, err
	}
	items, total, err := s.repo.ListReviews(ctx, bookID, page, size)
	if err != nil {
		return ReviewPage{}, err
	}
	sum, err := s.repo.ReviewSummary(ctx, bookID)
	if err != nil {
		return ReviewPage{}, err
	}
	return ReviewPage{Page: model.NewPage(items, total, page, size), Summary: sum}, nil
}

func (s *ReviewService) Write(ctx context.Context, userID, bookID int64, in ReviewInput) (model.Review, error) {
	v := model.NewValidationError()
	in.Comment = strings.TrimSpace(in.Comment)
	if in.Rating < 1 || in.Rating > 5 {
		v.Add("rating", "số sao phải từ 1 đến 5")
	}
	if n := textLen(in.Comment); n < 5 || n > 2000 {
		v.Add("comment", "nội dung đánh giá phải từ 5 đến 2000 ký tự")
	}
	if err := v.OrNil(); err != nil {
		return model.Review{}, err
	}
	return s.repo.UpsertReview(ctx, model.Review{BookID: bookID, UserID: userID, Rating: in.Rating, Comment: in.Comment})
}

func (s *ReviewService) Delete(ctx context.Context, who Identity, id int64) error {
	return s.repo.DeleteReview(ctx, id, who.UserID, who.IsAdmin())
}
