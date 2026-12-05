package grpcapi

import (
	"context"
	"net"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	pb "sachviet/internal/grpcapi/bookstorev1"
	"sachviet/internal/memstore"
	"sachviet/internal/model"
	"sachviet/internal/realtime"
	"sachviet/internal/service"
)

type harness struct {
	conn   *grpc.ClientConn
	svc    *service.Services
	store  *memstore.Store
	hub    *realtime.Hub
	books  pb.BookServiceClient
	orders pb.OrderServiceClient
}

func start(t *testing.T) *harness {
	t.Helper()
	store := memstore.New()
	hub := realtime.NewHub(nil)
	svc := service.New(store, hub, "khoa-bi-mat-dung-cho-kiem-thu-123", time.Hour)
	lis := bufconn.Listen(1 << 20)
	srv := NewServer(svc, hub)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return &harness{conn: conn, svc: svc, store: store, hub: hub, books: pb.NewBookServiceClient(conn), orders: pb.NewOrderServiceClient(conn)}
}

func (h *harness) tokenFor(t *testing.T, name, email string) string {
	t.Helper()
	res, err := h.svc.Auth.Register(context.Background(), service.RegisterInput{FullName: name, Email: email, Password: "MatKhau@123"})
	if err != nil {
		t.Fatal(err)
	}
	return res.Token
}

func withToken(token string) context.Context {
	return metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer "+token)
}

func TestSearchAndGetBook(t *testing.T) {
	h := start(t)
	ctx := context.Background()
	res, err := h.books.SearchBooks(ctx, &pb.SearchBooksRequest{CategoryId: 2, Sort: "price_asc", PageSize: 10})
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 2 || res.Books[0].Price != 98000 {
		t.Fatalf("kết quả tìm kiếm sai: %v", res)
	}
	b, err := h.books.GetBook(ctx, &pb.GetBookRequest{Id: 1})
	if err != nil {
		t.Fatal(err)
	}
	if b.Authors[0].Name != "J.K. Rowling" || b.PublicationYear != 1997 || b.Categories[0].Slug != "gia-tuong" {
		t.Fatalf("chuyển đổi sách sang protobuf sai: %v", b)
	}
	_, err = h.books.GetBook(ctx, &pb.GetBookRequest{Id: 404})
	if status.Code(err) != codes.NotFound {
		t.Fatalf("sách không tồn tại phải NotFound, nhận %v", err)
	}
}

func TestListCategoriesAndCheckStock(t *testing.T) {
	h := start(t)
	ctx := context.Background()
	cats, err := h.books.ListCategories(ctx, &pb.ListCategoriesRequest{})
	if err != nil || len(cats.Categories) != 2 || cats.Categories[1].BookCount != 2 {
		t.Fatalf("thể loại sai: %v %v", cats, err)
	}
	stock, err := h.books.CheckStock(ctx, &pb.CheckStockRequest{BookIds: []int64{2, 3, 77}})
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		stock     int32
		available bool
	}{{2, true}, {0, false}, {0, false}}
	for i, w := range want {
		if stock.Items[i].Stock != w.stock || stock.Items[i].Available != w.available {
			t.Errorf("dòng %d sai: %v", i, stock.Items[i])
		}
	}
	_, err = h.books.CheckStock(ctx, &pb.CheckStockRequest{})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("danh sách rỗng phải InvalidArgument, nhận %v", err)
	}
}

func TestOrderServiceRequiresToken(t *testing.T) {
	h := start(t)
	_, err := h.orders.GetOrder(context.Background(), &pb.GetOrderRequest{Id: 1})
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("thiếu token phải Unauthenticated, nhận %v", err)
	}
	_, err = h.orders.GetOrder(withToken("token-gia"), &pb.GetOrderRequest{Id: 1})
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("token giả phải Unauthenticated, nhận %v", err)
	}
	ctx := metadata.AppendToOutgoingContext(context.Background(), "authorization", "Basic abc")
	_, err = h.orders.GetOrder(ctx, &pb.GetOrderRequest{Id: 1})
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("sai kiểu header phải Unauthenticated, nhận %v", err)
	}
}

func TestGetOrderOwnership(t *testing.T) {
	h := start(t)
	owner := h.tokenFor(t, "Chủ đơn", "chu@gmail.com")
	other := h.tokenFor(t, "Người khác", "khac@gmail.com")
	who, _ := h.svc.Auth.Verify(owner)
	order, err := h.svc.Orders.Place(context.Background(), who.UserID, model.PlaceOrderInput{
		Items: []model.OrderLine{{BookID: 1, Quantity: 1}}, ShippingName: "Chủ đơn", ShippingPhone: "0912345678", ShippingAddress: "10 Trần Phú, Nha Trang, Khánh Hòa",
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := h.orders.GetOrder(withToken(owner), &pb.GetOrderRequest{Id: order.ID})
	if err != nil || got.Code != order.Code || got.Total != 180000 || len(got.Items) != 1 {
		t.Fatalf("chủ đơn phải xem được đơn: %v %v", got, err)
	}
	_, err = h.orders.GetOrder(withToken(other), &pb.GetOrderRequest{Id: order.ID})
	if status.Code(err) != codes.NotFound {
		t.Fatalf("người khác xem đơn phải NotFound, nhận %v", err)
	}
}

func TestWatchOrdersStreamsOnlyOwnEvents(t *testing.T) {
	h := start(t)
	owner := h.tokenFor(t, "Chủ đơn", "chu@gmail.com")
	other := h.tokenFor(t, "Người khác", "khac@gmail.com")
	ownerID, _ := h.svc.Auth.Verify(owner)
	otherID, _ := h.svc.Auth.Verify(other)

	ctx, cancel := context.WithTimeout(withToken(owner), 3*time.Second)
	defer cancel()
	stream, err := h.orders.WatchOrders(ctx, &pb.WatchOrdersRequest{})
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for h.hub.Subscribers() == 0 {
		if time.Now().After(deadline) {
			t.Fatal("luồng chưa đăng ký nhận sự kiện")
		}
		time.Sleep(10 * time.Millisecond)
	}
	place := func(userID int64) {
		_, err := h.svc.Orders.Place(context.Background(), userID, model.PlaceOrderInput{
			Items: []model.OrderLine{{BookID: 1, Quantity: 1}}, ShippingName: "Người nhận", ShippingPhone: "0912345678", ShippingAddress: "10 Trần Phú, Nha Trang, Khánh Hòa",
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	place(otherID.UserID)
	place(ownerID.UserID)
	ev, err := stream.Recv()
	if err != nil {
		t.Fatal(err)
	}
	if ev.Type != service.EventOrderCreated || ev.UserId != ownerID.UserID {
		t.Fatalf("chỉ được nhận sự kiện đơn của mình, nhận %v", ev)
	}
}
