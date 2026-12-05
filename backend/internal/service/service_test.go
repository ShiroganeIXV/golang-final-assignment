package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"sachviet/internal/memstore"
	"sachviet/internal/model"
)

type recorder struct {
	mu     sync.Mutex
	events []Event
}

func (r *recorder) Publish(e Event) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, e)
}

func (r *recorder) types() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, len(r.events))
	for i, e := range r.events {
		out[i] = e.Type
	}
	return out
}

const secret = "khoa-bi-mat-dung-cho-kiem-thu-123"

func setup(t *testing.T) (*Services, *memstore.Store, *recorder) {
	t.Helper()
	store := memstore.New()
	rec := &recorder{}
	return New(store, rec, secret, time.Hour), store, rec
}

func addCustomer(t *testing.T, store *memstore.Store, email string) model.User {
	t.Helper()
	hash, _ := bcrypt.GenerateFromPassword([]byte("MatKhau@123"), bcrypt.MinCost)
	return store.AddUser(model.UserWithPassword{User: model.User{FullName: "Nguyễn Văn An", Email: email, Role: model.RoleCustomer}, PasswordHash: string(hash)})
}

func fieldsOf(t *testing.T, err error) map[string]string {
	t.Helper()
	var v *model.ValidationError
	if !errors.As(err, &v) {
		t.Fatalf("mong đợi ValidationError, nhận %v", err)
	}
	return v.Fields
}

func TestShippingFee(t *testing.T) {
	cases := []struct{ subtotal, want int }{{0, 0}, {150000, 30000}, {299999, 30000}, {300000, 0}, {1200000, 0}}
	for _, c := range cases {
		if got := ShippingFee(c.subtotal); got != c.want {
			t.Errorf("ShippingFee(%d) = %d, muốn %d", c.subtotal, got, c.want)
		}
	}
}

func TestRegisterValidatesInput(t *testing.T) {
	svc, _, _ := setup(t)
	_, err := svc.Auth.Register(context.Background(), RegisterInput{FullName: "A", Email: "sai-email", Password: "123", Phone: "12345"})
	fields := fieldsOf(t, err)
	for _, f := range []string{"fullName", "email", "password", "phone"} {
		if fields[f] == "" {
			t.Errorf("thiếu lỗi cho trường %s: %v", f, fields)
		}
	}
}

func TestRegisterLoginAndVerify(t *testing.T) {
	svc, _, _ := setup(t)
	ctx := context.Background()
	res, err := svc.Auth.Register(ctx, RegisterInput{FullName: "Lê Thị Hoa", Email: " Hoa.Le@Gmail.com ", Password: "MatKhau@123", Phone: "0912345678"})
	if err != nil {
		t.Fatal(err)
	}
	if res.User.Email != "hoa.le@gmail.com" || res.User.Role != model.RoleCustomer {
		t.Fatalf("người dùng sai: %+v", res.User)
	}
	if _, err := svc.Auth.Register(ctx, RegisterInput{FullName: "Lê Thị Hoa", Email: "hoa.le@gmail.com", Password: "MatKhau@123"}); fieldsOf(t, err)["email"] == "" {
		t.Fatal("phải báo email đã được sử dụng")
	}
	if _, err := svc.Auth.Login(ctx, LoginInput{Email: "hoa.le@gmail.com", Password: "sai-mat-khau"}); !errors.Is(err, model.ErrInvalidLogin) {
		t.Fatalf("sai mật khẩu phải trả ErrInvalidLogin, nhận %v", err)
	}
	if _, err := svc.Auth.Login(ctx, LoginInput{Email: "khong-ton-tai@gmail.com", Password: "MatKhau@123"}); !errors.Is(err, model.ErrInvalidLogin) {
		t.Fatalf("email không tồn tại phải trả ErrInvalidLogin, nhận %v", err)
	}
	login, err := svc.Auth.Login(ctx, LoginInput{Email: "HOA.LE@gmail.com", Password: "MatKhau@123"})
	if err != nil {
		t.Fatal(err)
	}
	who, err := svc.Auth.Verify(login.Token)
	if err != nil {
		t.Fatal(err)
	}
	if who.UserID != res.User.ID || who.Role != model.RoleCustomer || who.IsAdmin() {
		t.Fatalf("identity sai: %+v", who)
	}
}

func TestVerifyRejectsBadTokens(t *testing.T) {
	svc, store, _ := setup(t)
	u := addCustomer(t, store, "an@gmail.com")
	res, err := svc.Auth.issue(u)
	if err != nil {
		t.Fatal(err)
	}
	other := NewAuthService(store, "mot-khoa-khac-hoan-toan-1234567", time.Hour)
	if _, err := other.Verify(res.Token); !errors.Is(err, model.ErrUnauthorized) {
		t.Fatal("token ký bằng khóa khác phải bị từ chối")
	}
	if _, err := svc.Auth.Verify(res.Token + "x"); !errors.Is(err, model.ErrUnauthorized) {
		t.Fatal("token bị sửa phải bị từ chối")
	}
	svc.Auth.now = func() time.Time { return time.Now().Add(2 * time.Hour) }
	if _, err := svc.Auth.Verify(res.Token); !errors.Is(err, model.ErrUnauthorized) {
		t.Fatal("token hết hạn phải bị từ chối")
	}
}

func TestListBooksNormalizesFilter(t *testing.T) {
	svc, _, _ := setup(t)
	page, err := svc.Catalog.ListBooks(context.Background(), model.BookFilter{Page: -3, PageSize: 1000, Sort: "khong-hop-le", MinPrice: 400000, MaxPrice: 100000})
	if err != nil {
		t.Fatal(err)
	}
	if page.Page != 1 || page.PageSize != 100 {
		t.Fatalf("phân trang chưa chuẩn hóa: %+v", page)
	}
	if page.Total != 2 {
		t.Fatalf("khoảng giá đảo ngược phải được hoán đổi (100k-400k có 2 sách), nhận %d", page.Total)
	}
}

func TestValidateBookInput(t *testing.T) {
	year := 3000
	in := model.BookInput{Title: " ", ISBN13: "123", CoverURL: "ftp://x", Price: 10, Stock: -1, PublicationYear: &year, AuthorNames: []string{" ", ""}}
	fields := fieldsOf(t, ValidateBookInput(&in))
	for _, f := range []string{"title", "isbn13", "coverUrl", "price", "stock", "publicationYear", "authorNames", "categoryIds"} {
		if fields[f] == "" {
			t.Errorf("thiếu lỗi cho %s", f)
		}
	}
	ok := model.BookInput{Title: "Dế Mèn phiêu lưu ký", ISBN13: "978-604-2-12345-6", Price: 45000, Stock: 10, AuthorNames: []string{"Tô Hoài", "Tô Hoài", " "}, CategoryIDs: []int64{1}}
	if err := ValidateBookInput(&ok); err != nil {
		t.Fatal(err)
	}
	if ok.ISBN13 != "9786042123456" || len(ok.AuthorNames) != 1 || ok.Language != "vi" {
		t.Fatalf("chuẩn hóa sai: %+v", ok)
	}
}

func TestCartRespectsStock(t *testing.T) {
	svc, store, _ := setup(t)
	ctx := context.Background()
	u := addCustomer(t, store, "binh@gmail.com")
	cart, err := svc.Cart.Add(ctx, u.ID, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	if cart.Subtotal != 300000 || cart.ShippingFee != 0 || cart.Total != 300000 {
		t.Fatalf("tổng giỏ hàng sai: %+v", cart)
	}
	cart, err = svc.Cart.Add(ctx, u.ID, 1, 3)
	if err != nil || cart.Items[0].Quantity != 5 {
		t.Fatalf("thêm lần hai phải cộng dồn thành 5: %+v %v", cart, err)
	}
	if _, err := svc.Cart.Add(ctx, u.ID, 2, 3); fieldsOf(t, err)["quantity"] != "chỉ còn 2 cuốn trong kho" {
		t.Fatalf("phải báo vượt tồn kho, nhận %v", err)
	}
	if _, err := svc.Cart.Set(ctx, u.ID, 3, 1); fieldsOf(t, err)["quantity"] != "sách đã hết hàng" {
		t.Fatal("sách hết hàng phải bị từ chối")
	}
	if _, err := svc.Cart.Set(ctx, u.ID, 1, 0); fieldsOf(t, err)["quantity"] == "" {
		t.Fatal("số lượng 0 phải bị từ chối")
	}
	if _, err := svc.Cart.Set(ctx, u.ID, 999, 1); !errors.Is(err, model.ErrNotFound) {
		t.Fatal("sách không tồn tại phải trả ErrNotFound")
	}
	cart, _ = svc.Cart.Remove(ctx, u.ID, 1)
	if len(cart.Items) != 0 || cart.Total != 0 {
		t.Fatalf("giỏ phải rỗng sau khi xóa: %+v", cart)
	}
}

func validOrder(items ...model.OrderLine) model.PlaceOrderInput {
	return model.PlaceOrderInput{Items: items, ShippingName: "Phạm Thu Trang", ShippingPhone: "0987654321", ShippingAddress: "12 Lê Lợi, Quận 1, TP. Hồ Chí Minh"}
}

func TestPlaceOrderValidation(t *testing.T) {
	svc, store, rec := setup(t)
	u := addCustomer(t, store, "trang@gmail.com")
	_, err := svc.Orders.Place(context.Background(), u.ID, model.PlaceOrderInput{ShippingPhone: "0123", PaymentMethod: "bitcoin"})
	fields := fieldsOf(t, err)
	for _, f := range []string{"items", "shippingName", "shippingPhone", "shippingAddress", "paymentMethod"} {
		if fields[f] == "" {
			t.Errorf("thiếu lỗi cho %s", f)
		}
	}
	if len(rec.types()) != 0 {
		t.Fatal("đơn không hợp lệ không được phát sự kiện")
	}
}

func TestPlaceOrderMergesLinesAndPublishes(t *testing.T) {
	svc, store, rec := setup(t)
	u := addCustomer(t, store, "minh@gmail.com")
	store.Carts[u.ID] = map[int64]int{1: 1, 2: 1}
	order, err := svc.Orders.Place(context.Background(), u.ID, validOrder(model.OrderLine{BookID: 1, Quantity: 1}, model.OrderLine{BookID: 1, Quantity: 2}))
	if err != nil {
		t.Fatal(err)
	}
	if len(order.Items) != 1 || order.Items[0].Quantity != 3 {
		t.Fatalf("hai dòng cùng sách phải gộp thành một: %+v", order.Items)
	}
	if order.Subtotal != 450000 || order.ShippingFee != 0 || order.Total != 450000 || order.PaymentMethod != "cod" {
		t.Fatalf("tiền đơn hàng sai: %+v", order)
	}
	if store.Books[1].Stock != 7 {
		t.Fatalf("tồn kho phải giảm còn 7, đang %d", store.Books[1].Stock)
	}
	if _, still := store.Carts[u.ID][1]; still {
		t.Fatal("sách đã đặt phải bị bỏ khỏi giỏ")
	}
	if _, kept := store.Carts[u.ID][2]; !kept {
		t.Fatal("sách chưa đặt phải còn trong giỏ")
	}
	got := rec.types()
	if len(got) != 2 || got[0] != EventOrderCreated || got[1] != EventStockChanged {
		t.Fatalf("sự kiện sai: %v", got)
	}
}

func TestPlaceOrderOutOfStock(t *testing.T) {
	svc, store, _ := setup(t)
	u := addCustomer(t, store, "lan@gmail.com")
	_, err := svc.Orders.Place(context.Background(), u.ID, validOrder(model.OrderLine{BookID: 2, Quantity: 5}))
	if fieldsOf(t, err)["items[0]"] == "" {
		t.Fatal("phải báo thiếu hàng ở items[0]")
	}
	if store.Books[2].Stock != 2 {
		t.Fatal("tồn kho không được thay đổi khi đặt thất bại")
	}
}

func TestCanTransition(t *testing.T) {
	allowed := [][2]string{{"pending", "confirmed"}, {"pending", "cancelled"}, {"confirmed", "shipping"}, {"confirmed", "cancelled"}, {"shipping", "delivered"}}
	for _, a := range allowed {
		if !CanTransition(a[0], a[1]) {
			t.Errorf("%s -> %s phải hợp lệ", a[0], a[1])
		}
	}
	denied := [][2]string{{"pending", "delivered"}, {"shipping", "cancelled"}, {"delivered", "pending"}, {"cancelled", "confirmed"}, {"pending", "pending"}}
	for _, d := range denied {
		if CanTransition(d[0], d[1]) {
			t.Errorf("%s -> %s phải bị chặn", d[0], d[1])
		}
	}
}

func TestOrderStatusRules(t *testing.T) {
	svc, store, rec := setup(t)
	ctx := context.Background()
	owner := addCustomer(t, store, "owner@gmail.com")
	stranger := addCustomer(t, store, "stranger@gmail.com")
	order, err := svc.Orders.Place(ctx, owner.ID, validOrder(model.OrderLine{BookID: 1, Quantity: 2}))
	if err != nil {
		t.Fatal(err)
	}
	customer := Identity{UserID: owner.ID, Role: model.RoleCustomer}
	admin := Identity{UserID: 1, Role: model.RoleAdmin}

	if _, err := svc.Orders.Get(ctx, Identity{UserID: stranger.ID, Role: model.RoleCustomer}, order.ID); !errors.Is(err, model.ErrNotFound) {
		t.Fatal("khách khác không được xem đơn")
	}
	if _, err := svc.Orders.UpdateStatus(ctx, customer, order.ID, model.OrderConfirmed); !errors.Is(err, model.ErrForbidden) {
		t.Fatal("khách không được tự xác nhận đơn")
	}
	if _, err := svc.Orders.UpdateStatus(ctx, admin, order.ID, "dang-bay"); fieldsOf(t, err)["status"] == "" {
		t.Fatal("trạng thái lạ phải bị từ chối")
	}
	if _, err := svc.Orders.UpdateStatus(ctx, admin, order.ID, model.OrderConfirmed); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Orders.UpdateStatus(ctx, customer, order.ID, model.OrderCancelled); !errors.Is(err, model.ErrInvalidStatus) {
		t.Fatal("khách chỉ hủy được đơn đang chờ xác nhận")
	}
	if _, err := svc.Orders.UpdateStatus(ctx, admin, order.ID, model.OrderDelivered); !errors.Is(err, model.ErrInvalidStatus) {
		t.Fatal("không được nhảy từ đã xác nhận sang đã giao")
	}
	cancelled, err := svc.Orders.UpdateStatus(ctx, admin, order.ID, model.OrderCancelled)
	if err != nil || cancelled.Status != model.OrderCancelled {
		t.Fatalf("admin phải hủy được đơn đã xác nhận: %v", err)
	}
	if store.Books[1].Stock != 10 {
		t.Fatalf("hủy đơn phải hoàn kho về 10, đang %d", store.Books[1].Stock)
	}
	var statusEvents int
	for _, e := range rec.events {
		if e.Type == EventOrderStatusChanged {
			statusEvents++
			if e.UserID != owner.ID {
				t.Fatal("sự kiện đổi trạng thái phải gắn với chủ đơn")
			}
		}
	}
	if statusEvents != 2 {
		t.Fatalf("phải có 2 sự kiện đổi trạng thái, có %d", statusEvents)
	}
}

func TestOrderListScopedToCustomer(t *testing.T) {
	svc, store, _ := setup(t)
	ctx := context.Background()
	a := addCustomer(t, store, "a@gmail.com")
	b := addCustomer(t, store, "b@gmail.com")
	for _, u := range []model.User{a, a, b} {
		if _, err := svc.Orders.Place(ctx, u.ID, validOrder(model.OrderLine{BookID: 1, Quantity: 1})); err != nil {
			t.Fatal(err)
		}
	}
	page, _ := svc.Orders.List(ctx, Identity{UserID: a.ID, Role: model.RoleCustomer}, model.OrderFilter{UserID: b.ID})
	if page.Total != 2 {
		t.Fatalf("khách chỉ thấy đơn của mình (2), nhận %d", page.Total)
	}
	page, _ = svc.Orders.List(ctx, Identity{UserID: 1, Role: model.RoleAdmin}, model.OrderFilter{})
	if page.Total != 3 {
		t.Fatalf("admin thấy tất cả (3), nhận %d", page.Total)
	}
	if _, err := svc.Orders.List(ctx, Identity{UserID: 1, Role: model.RoleAdmin}, model.OrderFilter{Status: "xyz"}); fieldsOf(t, err)["status"] == "" {
		t.Fatal("lọc trạng thái lạ phải báo lỗi")
	}
}

func TestReviews(t *testing.T) {
	svc, store, _ := setup(t)
	ctx := context.Background()
	u := addCustomer(t, store, "review@gmail.com")
	if _, err := svc.Reviews.Write(ctx, u.ID, 1, ReviewInput{Rating: 6, Comment: "hay"}); len(fieldsOf(t, err)) != 2 {
		t.Fatal("phải báo lỗi cả rating và comment")
	}
	r, err := svc.Reviews.Write(ctx, u.ID, 1, ReviewInput{Rating: 5, Comment: "  Rất hay, đọc một mạch  "})
	if err != nil || r.Comment != "Rất hay, đọc một mạch" {
		t.Fatalf("ghi đánh giá lỗi: %+v %v", r, err)
	}
	if _, err := svc.Reviews.Write(ctx, u.ID, 1, ReviewInput{Rating: 3, Comment: "Đọc lại thấy bình thường"}); err != nil {
		t.Fatal(err)
	}
	page, err := svc.Reviews.List(ctx, 1, 1, 10)
	if err != nil || page.Total != 1 || page.Summary.Distribution[2] != 1 {
		t.Fatalf("mỗi người chỉ một đánh giá, lần sau ghi đè: %+v %v", page, err)
	}
	if _, err := svc.Reviews.List(ctx, 999, 1, 10); !errors.Is(err, model.ErrNotFound) {
		t.Fatal("sách không tồn tại phải trả ErrNotFound")
	}
	other := addCustomer(t, store, "other@gmail.com")
	if err := svc.Reviews.Delete(ctx, Identity{UserID: other.ID, Role: model.RoleCustomer}, r.ID); !errors.Is(err, model.ErrNotFound) {
		t.Fatal("người khác không được xóa đánh giá")
	}
	if err := svc.Reviews.Delete(ctx, Identity{UserID: 1, Role: model.RoleAdmin}, r.ID); err != nil {
		t.Fatal("admin phải xóa được đánh giá")
	}
}

func TestAdminCategoryValidation(t *testing.T) {
	svc, _, _ := setup(t)
	ctx := context.Background()
	if _, err := svc.Admin.CreateCategory(ctx, CategoryInput{Name: " x "}); fieldsOf(t, err)["name"] == "" {
		t.Fatal("tên quá ngắn phải bị từ chối")
	}
	c, err := svc.Admin.CreateCategory(ctx, CategoryInput{Name: "  Sách nấu ăn ", Description: "Ẩm thực Việt"})
	if err != nil || c.Name != "Sách nấu ăn" {
		t.Fatalf("tạo thể loại lỗi: %+v %v", c, err)
	}
	if _, err := svc.Admin.CreateCategory(ctx, CategoryInput{Name: "Sách nấu ăn"}); fieldsOf(t, err)["name"] == "" {
		t.Fatal("trùng tên phải bị từ chối")
	}
}
