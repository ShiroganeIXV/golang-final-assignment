package service

import (
	"context"

	"sachviet/internal/model"
)

type CartService struct {
	repo Repository
}

func (s *CartService) Get(ctx context.Context, userID int64) (model.Cart, error) {
	items, err := s.repo.CartItems(ctx, userID)
	if err != nil {
		return model.Cart{}, err
	}
	return BuildCart(items), nil
}

func BuildCart(items []model.CartItem) model.Cart {
	if items == nil {
		items = []model.CartItem{}
	}
	subtotal := 0
	for _, it := range items {
		subtotal += it.Price * it.Quantity
	}
	fee := ShippingFee(subtotal)
	return model.Cart{Items: items, Subtotal: subtotal, ShippingFee: fee, Total: subtotal + fee}
}

func (s *CartService) Set(ctx context.Context, userID, bookID int64, quantity int) (model.Cart, error) {
	if quantity < 1 || quantity > 99 {
		v := model.NewValidationError()
		v.Add("quantity", "số lượng phải từ 1 đến 99")
		return model.Cart{}, v
	}
	book, err := s.repo.GetBook(ctx, bookID)
	if err != nil {
		return model.Cart{}, err
	}
	if book.Stock < quantity {
		v := model.NewValidationError()
		if book.Stock == 0 {
			v.Add("quantity", "sách đã hết hàng")
		} else {
			v.Add("quantity", "chỉ còn "+itoa(book.Stock)+" cuốn trong kho")
		}
		return model.Cart{}, v
	}
	if err := s.repo.SetCartItem(ctx, userID, bookID, quantity); err != nil {
		return model.Cart{}, err
	}
	return s.Get(ctx, userID)
}

func (s *CartService) Add(ctx context.Context, userID, bookID int64, quantity int) (model.Cart, error) {
	items, err := s.repo.CartItems(ctx, userID)
	if err != nil {
		return model.Cart{}, err
	}
	for _, it := range items {
		if it.BookID == bookID {
			quantity += it.Quantity
		}
	}
	return s.Set(ctx, userID, bookID, quantity)
}

func (s *CartService) Remove(ctx context.Context, userID, bookID int64) (model.Cart, error) {
	if err := s.repo.RemoveCartItem(ctx, userID, bookID); err != nil {
		return model.Cart{}, err
	}
	return s.Get(ctx, userID)
}

func (s *CartService) Clear(ctx context.Context, userID int64) error {
	return s.repo.ClearCart(ctx, userID)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
