package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"sachviet/internal/model"
)

type OrderService struct {
	repo Repository
	pub  Publisher
	now  func() time.Time
}

var transitions = map[string][]string{
	model.OrderPending:   {model.OrderConfirmed, model.OrderCancelled},
	model.OrderConfirmed: {model.OrderShipping, model.OrderCancelled},
	model.OrderShipping:  {model.OrderDelivered},
}

func CanTransition(from, to string) bool {
	for _, s := range transitions[from] {
		if s == to {
			return true
		}
	}
	return false
}

var paymentMethods = map[string]bool{"cod": true, "bank_transfer": true, "vnpay": true}

var StatusLabels = map[string]string{
	model.OrderPending:   "Chờ xác nhận",
	model.OrderConfirmed: "Đã xác nhận",
	model.OrderShipping:  "Đang giao",
	model.OrderDelivered: "Đã giao",
	model.OrderCancelled: "Đã hủy",
}

func validatePlaceOrder(in *model.PlaceOrderInput) error {
	v := model.NewValidationError()
	in.ShippingName = strings.TrimSpace(in.ShippingName)
	in.ShippingPhone = strings.TrimSpace(in.ShippingPhone)
	in.ShippingAddress = strings.TrimSpace(in.ShippingAddress)
	in.Note = strings.TrimSpace(in.Note)
	if in.PaymentMethod == "" {
		in.PaymentMethod = "cod"
	}
	if len(in.Items) == 0 {
		v.Add("items", "đơn hàng phải có ít nhất một cuốn sách")
	}
	if len(in.Items) > 50 {
		v.Add("items", "một đơn hàng tối đa 50 đầu sách")
	}
	merged := map[int64]int{}
	var order []int64
	for i, it := range in.Items {
		if it.BookID <= 0 {
			v.Add(fmt.Sprintf("items[%d].bookId", i), "mã sách không hợp lệ")
			continue
		}
		if it.Quantity < 1 || it.Quantity > 99 {
			v.Add(fmt.Sprintf("items[%d].quantity", i), "số lượng phải từ 1 đến 99")
			continue
		}
		if _, ok := merged[it.BookID]; !ok {
			order = append(order, it.BookID)
		}
		merged[it.BookID] += it.Quantity
	}
	lines := make([]model.OrderLine, 0, len(order))
	for _, id := range order {
		lines = append(lines, model.OrderLine{BookID: id, Quantity: merged[id]})
	}
	in.Items = lines
	if n := textLen(in.ShippingName); n < 2 || n > 120 {
		v.Add("shippingName", "tên người nhận phải từ 2 đến 120 ký tự")
	}
	if !phonePattern.MatchString(in.ShippingPhone) {
		v.Add("shippingPhone", "số điện thoại người nhận không hợp lệ")
	}
	if n := textLen(in.ShippingAddress); n < 10 || n > 255 {
		v.Add("shippingAddress", "địa chỉ giao hàng phải từ 10 đến 255 ký tự")
	}
	if !paymentMethods[in.PaymentMethod] {
		v.Add("paymentMethod", "phương thức thanh toán phải là cod, bank_transfer hoặc vnpay")
	}
	if textLen(in.Note) > 500 {
		v.Add("note", "ghi chú tối đa 500 ký tự")
	}
	return v.OrNil()
}

func (s *OrderService) Place(ctx context.Context, userID int64, in model.PlaceOrderInput) (model.Order, error) {
	if err := validatePlaceOrder(&in); err != nil {
		return model.Order{}, err
	}
	order, err := s.repo.CreateOrder(ctx, model.NewOrder{
		UserID:          userID,
		Lines:           in.Items,
		ShippingName:    in.ShippingName,
		ShippingPhone:   in.ShippingPhone,
		ShippingAddress: in.ShippingAddress,
		PaymentMethod:   in.PaymentMethod,
		Note:            in.Note,
	}, ShippingFee)
	if err != nil {
		return model.Order{}, err
	}
	s.pub.Publish(Event{Type: EventOrderCreated, UserID: userID, Data: order, CreatedAt: s.now()})
	for _, it := range order.Items {
		s.pub.Publish(Event{Type: EventStockChanged, Data: map[string]any{"bookId": it.BookID, "delta": -it.Quantity}, CreatedAt: s.now()})
	}
	return order, nil
}

func (s *OrderService) Get(ctx context.Context, who Identity, id int64) (model.Order, error) {
	o, err := s.repo.GetOrder(ctx, id)
	if err != nil {
		return o, err
	}
	if !who.IsAdmin() && o.UserID != who.UserID {
		return model.Order{}, model.ErrNotFound
	}
	return o, nil
}

func (s *OrderService) List(ctx context.Context, who Identity, f model.OrderFilter) (model.Page[model.Order], error) {
	f.Page, f.PageSize = normalizePage(f.Page, f.PageSize, 10, 100)
	if !who.IsAdmin() {
		f.UserID = who.UserID
	}
	if f.Status != "" {
		if _, ok := StatusLabels[f.Status]; !ok {
			v := model.NewValidationError()
			v.Add("status", "trạng thái không hợp lệ")
			return model.Page[model.Order]{}, v
		}
	}
	items, total, err := s.repo.ListOrders(ctx, f)
	if err != nil {
		return model.Page[model.Order]{}, err
	}
	return model.NewPage(items, total, f.Page, f.PageSize), nil
}

func (s *OrderService) UpdateStatus(ctx context.Context, who Identity, id int64, next string) (model.Order, error) {
	if _, ok := StatusLabels[next]; !ok {
		v := model.NewValidationError()
		v.Add("status", "trạng thái không hợp lệ")
		return model.Order{}, v
	}
	if !who.IsAdmin() {
		if next != model.OrderCancelled {
			return model.Order{}, model.ErrForbidden
		}
		current, err := s.Get(ctx, who, id)
		if err != nil {
			return model.Order{}, err
		}
		if current.Status != model.OrderPending {
			return model.Order{}, model.ErrInvalidStatus
		}
	}
	order, previous, err := s.repo.UpdateOrderStatus(ctx, id, next, CanTransition)
	if err != nil {
		return model.Order{}, err
	}
	s.pub.Publish(Event{Type: EventOrderStatusChanged, UserID: order.UserID, CreatedAt: s.now(), Data: map[string]any{
		"orderId": order.ID, "code": order.Code, "from": previous, "to": order.Status,
		"label": StatusLabels[order.Status], "paymentStatus": order.PaymentStatus,
	}})
	if next == model.OrderCancelled {
		for _, it := range order.Items {
			s.pub.Publish(Event{Type: EventStockChanged, Data: map[string]any{"bookId": it.BookID, "delta": it.Quantity}, CreatedAt: s.now()})
		}
	}
	return order, nil
}
