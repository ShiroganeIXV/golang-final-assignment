package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	pb "sachviet/internal/grpcapi/bookstorev1"
)

func login(api, email, password string) (string, error) {
	body, _ := json.Marshal(map[string]string{"email": email, "password": password})
	resp, err := http.Post(api+"/api/auth/login", "application/json", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var out struct {
		Token string `json:"token"`
		Error string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	if out.Token == "" {
		return "", fmt.Errorf("đăng nhập thất bại: %s", out.Error)
	}
	return out.Token, nil
}

func formatVND(n int64) string {
	s := fmt.Sprint(n)
	var parts []string
	for len(s) > 3 {
		parts = append([]string{s[len(s)-3:]}, parts...)
		s = s[:len(s)-3]
	}
	return strings.Join(append([]string{s}, parts...), ".") + "đ"
}

func main() {
	addr := flag.String("addr", "localhost:9090", "địa chỉ máy chủ gRPC")
	api := flag.String("api", "http://localhost:8080", "địa chỉ REST API để lấy JWT")
	query := flag.String("q", "harry potter", "từ khóa tìm sách")
	email := flag.String("email", "", "email để theo dõi đơn hàng (bỏ trống để bỏ qua)")
	password := flag.String("password", "", "mật khẩu")
	watch := flag.Duration("watch", 0, "thời gian lắng nghe sự kiện đơn hàng, ví dụ 30s")
	flag.Parse()

	conn, err := grpc.NewClient(*addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	books := pb.NewBookServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	cats, err := books.ListCategories(ctx, &pb.ListCategoriesRequest{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("== ListCategories: %d thể loại\n", len(cats.Categories))
	for _, c := range cats.Categories[:5] {
		fmt.Printf("   %-26s %5d đầu sách\n", c.Name, c.BookCount)
	}

	res, err := books.SearchBooks(ctx, &pb.SearchBooksRequest{Query: *query, Sort: "rating", PageSize: 5})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("== SearchBooks(%q): %d kết quả\n", *query, res.Total)
	var ids []int64
	for _, b := range res.Books {
		ids = append(ids, b.Id)
		fmt.Printf("   #%-5d %-55.55s %10s  %.2f sao\n", b.Id, b.Title, formatVND(b.Price), b.AverageRating)
	}

	if len(ids) > 0 {
		b, err := books.GetBook(ctx, &pb.GetBookRequest{Id: ids[0]})
		if err != nil {
			log.Fatal(err)
		}
		var authors []string
		for _, a := range b.Authors {
			authors = append(authors, a.Name)
		}
		fmt.Printf("== GetBook(%d): %s, tác giả %s, năm %d\n", b.Id, b.Title, strings.Join(authors, ", "), b.PublicationYear)

		stock, err := books.CheckStock(ctx, &pb.CheckStockRequest{BookIds: append(ids, 999999)})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("== CheckStock")
		for _, s := range stock.Items {
			fmt.Printf("   #%-7d còn %-4d có hàng=%v\n", s.BookId, s.Stock, s.Available)
		}
	}

	if *email == "" || *watch <= 0 {
		return
	}
	token, err := login(*api, *email, *password)
	if err != nil {
		log.Fatal(err)
	}
	orders := pb.NewOrderServiceClient(conn)
	wctx, wcancel := context.WithTimeout(metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer "+token), *watch)
	defer wcancel()
	stream, err := orders.WatchOrders(wctx, &pb.WatchOrdersRequest{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("== WatchOrders: đang lắng nghe sự kiện đơn hàng của %s trong %s\n", *email, *watch)
	for {
		ev, err := stream.Recv()
		if status.Code(err) == codes.DeadlineExceeded {
			fmt.Printf("== Hết %s theo dõi, đóng luồng\n", *watch)
			return
		}
		if err != nil {
			fmt.Println("   kết thúc luồng:", err)
			return
		}
		fmt.Printf("   [%s] %s: %s\n", ev.CreatedAt, ev.Type, describeEvent(ev.Type, ev.PayloadJson))
	}
}

func describeEvent(kind, payload string) string {
	var data map[string]any
	if err := json.Unmarshal([]byte(payload), &data); err != nil {
		return payload
	}
	switch kind {
	case "order.created":
		return fmt.Sprintf("đơn %v mới, %v cuốn, tổng %.0fđ", data["code"], data["itemCount"], data["total"])
	case "order.status_changed":
		return fmt.Sprintf("đơn %v chuyển %v -> %v (%v)", data["code"], data["from"], data["to"], data["label"])
	default:
		return payload
	}
}
