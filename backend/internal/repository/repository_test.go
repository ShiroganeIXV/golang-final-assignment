package repository

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sachviet/internal/database"
	"sachviet/internal/model"
	"sachviet/migrations"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("đặt TEST_DATABASE_URL để chạy kiểm thử tích hợp với Postgres")
	}
	ctx := context.Background()
	schema := fmt.Sprintf("kiem_thu_%d_%d", time.Now().Unix(), rand.IntN(100000))
	admin, err := database.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		_, err := conn.Exec(ctx, "SET search_path TO "+schema+", public")
		return err
	}
	cfg.MaxConns = 6
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		_, _ = admin.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		admin.Close()
	})
	var current string
	if err := pool.QueryRow(ctx, "SELECT current_schema()").Scan(&current); err != nil || current != schema {
		t.Fatalf("không chuyển được sang schema kiểm thử: %q %v", current, err)
	}
	if _, err := database.Migrate(ctx, pool, migrations.Files); err != nil {
		t.Fatal(err)
	}
	return New(pool)
}

func flatFee(subtotal int) int {
	if subtotal >= 300000 {
		return 0
	}
	return 30000
}

func seedBasics(t *testing.T, s *Store) (model.User, model.Book, model.Book) {
	t.Helper()
	ctx := context.Background()
	u, err := s.CreateUser(ctx, model.UserWithPassword{User: model.User{FullName: "Ngô Thanh Tâm", Email: "tam@gmail.com", Phone: "0933444555", Role: model.RoleCustomer}, PasswordHash: "bam"})
	if err != nil {
		t.Fatal(err)
	}
	cat, err := s.CreateCategory(ctx, "Văn học Việt Nam", "Tác phẩm của các nhà văn Việt Nam")
	if err != nil {
		t.Fatal(err)
	}
	year := 1941
	b1, err := s.CreateBook(ctx, model.BookInput{Title: "Dế Mèn phiêu lưu ký", ISBN13: "9786042090465", CoverURL: "https://covers.openlibrary.org/b/id/1-L.jpg",
		Price: 45000, Stock: 5, PublicationYear: &year, Language: "vi", AuthorNames: []string{"Tô Hoài"}, CategoryIDs: []int64{cat.ID}})
	if err != nil {
		t.Fatal(err)
	}
	b2, err := s.CreateBook(ctx, model.BookInput{Title: "Số đỏ", Price: 320000, Stock: 1, Language: "vi", AuthorNames: []string{"Vũ Trọng Phụng"}, CategoryIDs: []int64{cat.ID}})
	if err != nil {
		t.Fatal(err)
	}
	return u, b1, b2
}

func TestUsersAndCatalog(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	u, b1, b2 := seedBasics(t, s)
	if _, err := s.CreateUser(ctx, model.UserWithPassword{User: model.User{FullName: "Trùng", Email: "tam@gmail.com", Role: model.RoleCustomer}, PasswordHash: "x"}); !errors.Is(err, model.ErrConflict) {
		t.Fatalf("email trùng phải trả ErrConflict, nhận %v", err)
	}
	found, err := s.GetUserByEmail(ctx, "tam@gmail.com")
	if err != nil || found.ID != u.ID || found.PasswordHash != "bam" {
		t.Fatalf("tìm theo email sai: %+v %v", found, err)
	}
	if b1.Slug != fmt.Sprintf("de-men-phieu-luu-ky-%d", b1.ID) || b1.Authors[0].Name != "Tô Hoài" || *b1.PublicationYear != 1941 {
		t.Fatalf("tạo sách sai: %+v", b1)
	}
	books, total, err := s.ListBooks(ctx, model.BookFilter{Query: "vũ trọng", Page: 1, PageSize: 10, Sort: model.SortPriceDesc})
	if err != nil || total != 1 || books[0].ID != b2.ID {
		t.Fatalf("tìm theo tên tác giả sai: %d %v", total, err)
	}
	books, total, _ = s.ListBooks(ctx, model.BookFilter{MaxPrice: 100000, InStock: true, Page: 1, PageSize: 10})
	if total != 1 || books[0].ID != b1.ID {
		t.Fatalf("lọc giá sai: %d", total)
	}
	cats, err := s.ListCategories(ctx)
	if err != nil || len(cats) != 1 || cats[0].BookCount != 2 {
		t.Fatalf("đếm sách theo thể loại sai: %+v %v", cats, err)
	}
	if _, err := s.CreateCategory(ctx, "Văn học Việt Nam", ""); err == nil {
		t.Fatal("trùng tên thể loại phải lỗi")
	}
	if _, err := s.GetBook(ctx, 987654); !errors.Is(err, model.ErrNotFound) {
		t.Fatal("sách không tồn tại phải ErrNotFound")
	}
}

func TestCreateOrderTransaction(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	u, b1, b2 := seedBasics(t, s)
	if err := s.SetCartItem(ctx, u.ID, b1.ID, 2); err != nil {
		t.Fatal(err)
	}
	order, err := s.CreateOrder(ctx, model.NewOrder{UserID: u.ID, Lines: []model.OrderLine{{BookID: b1.ID, Quantity: 2}}, ShippingName: "Ngô Thanh Tâm",
		ShippingPhone: "0933444555", ShippingAddress: "21 Lê Duẩn, Hải Châu, Đà Nẵng", PaymentMethod: "cod"}, flatFee)
	if err != nil {
		t.Fatal(err)
	}
	if order.Subtotal != 90000 || order.ShippingFee != 30000 || order.Total != 120000 || order.Items[0].Title != b1.Title {
		t.Fatalf("đơn hàng sai: %+v", order)
	}
	if len(order.Code) != 12 || order.Code[:2] != "SV" {
		t.Fatalf("mã đơn sai định dạng: %s", order.Code)
	}
	after, _ := s.GetBook(ctx, b1.ID)
	if after.Stock != 3 || after.SoldCount != 2 {
		t.Fatalf("tồn kho/đã bán sai: %d/%d", after.Stock, after.SoldCount)
	}
	cart, _ := s.CartItems(ctx, u.ID)
	if len(cart) != 0 {
		t.Fatal("giỏ phải được dọn sau khi đặt")
	}
	_, err = s.CreateOrder(ctx, model.NewOrder{UserID: u.ID, Lines: []model.OrderLine{{BookID: b1.ID, Quantity: 1}, {BookID: b2.ID, Quantity: 2}},
		ShippingName: "Tâm", ShippingPhone: "0933444555", ShippingAddress: "21 Lê Duẩn, Hải Châu, Đà Nẵng", PaymentMethod: "cod"}, flatFee)
	var verr *model.ValidationError
	if !errors.As(err, &verr) || verr.Fields["items[1]"] == "" {
		t.Fatalf("thiếu hàng phải báo ở items[1]: %v", err)
	}
	unchanged, _ := s.GetBook(ctx, b1.ID)
	if unchanged.Stock != 3 {
		t.Fatal("giao dịch thất bại không được trừ kho dòng hợp lệ")
	}

	cancelled, prev, err := s.UpdateOrderStatus(ctx, order.ID, model.OrderCancelled, func(from, to string) bool { return from == model.OrderPending })
	if err != nil || prev != model.OrderPending || cancelled.Status != model.OrderCancelled {
		t.Fatalf("hủy đơn sai: %v %s", err, prev)
	}
	restored, _ := s.GetBook(ctx, b1.ID)
	if restored.Stock != 5 || restored.SoldCount != 0 {
		t.Fatalf("hủy đơn phải hoàn kho: %d/%d", restored.Stock, restored.SoldCount)
	}
	if _, _, err := s.UpdateOrderStatus(ctx, order.ID, model.OrderConfirmed, func(from, to string) bool { return false }); !errors.Is(err, model.ErrInvalidStatus) {
		t.Fatal("chuyển trạng thái bị chặn phải trả ErrInvalidStatus")
	}
}

func TestConcurrentOrdersDoNotOversell(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	u, _, last := seedBasics(t, s)
	var wg sync.WaitGroup
	var mu sync.Mutex
	succeeded := 0
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := s.CreateOrder(ctx, model.NewOrder{UserID: u.ID, Lines: []model.OrderLine{{BookID: last.ID, Quantity: 1}},
				ShippingName: "Tâm", ShippingPhone: "0933444555", ShippingAddress: "21 Lê Duẩn, Hải Châu, Đà Nẵng", PaymentMethod: "vnpay"}, flatFee)
			if err == nil {
				mu.Lock()
				succeeded++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	b, _ := s.GetBook(ctx, last.ID)
	if succeeded != 1 || b.Stock != 0 {
		t.Fatalf("chỉ được bán đúng 1 cuốn cuối cùng: thành công %d, tồn %d", succeeded, b.Stock)
	}
}

func TestReviewsAndStats(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	u, b1, _ := seedBasics(t, s)
	if _, err := s.UpsertReview(ctx, model.Review{BookID: b1.ID, UserID: u.ID, Rating: 4, Comment: "Tuổi thơ của mình"}); err != nil {
		t.Fatal(err)
	}
	r, err := s.UpsertReview(ctx, model.Review{BookID: b1.ID, UserID: u.ID, Rating: 5, Comment: "Đọc lại còn hay hơn"})
	if err != nil || r.UserName != "Ngô Thanh Tâm" {
		t.Fatalf("ghi đè đánh giá sai: %+v %v", r, err)
	}
	sum, _ := s.ReviewSummary(ctx, b1.ID)
	if sum.Count != 1 || sum.Average != 5 || sum.Distribution[4] != 1 {
		t.Fatalf("thống kê đánh giá sai: %+v", sum)
	}
	if _, err := s.UpsertReview(ctx, model.Review{BookID: 999999, UserID: u.ID, Rating: 5, Comment: "x"}); !errors.Is(err, model.ErrNotFound) {
		t.Fatal("đánh giá sách không tồn tại phải ErrNotFound")
	}
	order, err := s.CreateOrder(ctx, model.NewOrder{UserID: u.ID, Lines: []model.OrderLine{{BookID: b1.ID, Quantity: 1}}, ShippingName: "Tâm",
		ShippingPhone: "0933444555", ShippingAddress: "21 Lê Duẩn, Hải Châu, Đà Nẵng", PaymentMethod: "cod"}, flatFee)
	if err != nil {
		t.Fatal(err)
	}
	ov, err := s.Overview(ctx)
	if err != nil || ov.Orders != 1 || ov.PendingOrders != 1 || ov.Customers != 1 || ov.Books != 2 {
		t.Fatalf("tổng quan sai: %+v %v", ov, err)
	}
	months, err := s.MonthlyRevenue(ctx, 12)
	if err != nil || len(months) != 12 || months[11].Orders != 1 {
		t.Fatalf("doanh thu theo tháng sai: %+v %v", months, err)
	}
	top, _ := s.TopBooks(ctx, 5)
	if len(top) != 1 || top[0].BookID != b1.ID || top[0].Sold != 1 {
		t.Fatalf("top sách sai: %+v", top)
	}
	list, total, _ := s.ListOrders(ctx, model.OrderFilter{Query: order.Code, Page: 1, PageSize: 10})
	if total != 1 || list[0].ItemCount != 1 || list[0].CustomerEmail != "tam@gmail.com" {
		t.Fatalf("tìm đơn theo mã sai: %+v", list)
	}
	if err := s.DeleteBook(ctx, b1.ID); err == nil {
		t.Fatal("sách đã có đơn không được xóa")
	}
}
