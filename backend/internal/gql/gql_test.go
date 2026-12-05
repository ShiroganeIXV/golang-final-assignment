package gql

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"sachviet/internal/memstore"
	"sachviet/internal/model"
	"sachviet/internal/service"
)

type env struct {
	t       *testing.T
	handler http.Handler
	svc     *service.Services
}

func newEnv(t *testing.T) *env {
	t.Helper()
	svc := service.New(memstore.New(), nil, "khoa-bi-mat-dung-cho-kiem-thu-123", time.Hour)
	schema, err := NewSchema(svc)
	if err != nil {
		t.Fatalf("schema không hợp lệ: %v", err)
	}
	return &env{t: t, handler: Handler(schema, svc.Auth), svc: svc}
}

type result struct {
	Data   map[string]any `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

func (e *env) exec(token, query string, vars map[string]any) result {
	e.t.Helper()
	body, _ := json.Marshal(map[string]any{"query": query, "variables": vars})
	req := httptest.NewRequest(http.MethodPost, "/graphql", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	e.handler.ServeHTTP(w, req)
	var r result
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
		e.t.Fatalf("phản hồi không phải JSON: %s", w.Body.String())
	}
	return r
}

func (e *env) customerToken() string {
	e.t.Helper()
	res, err := e.svc.Auth.Register(context.Background(), service.RegisterInput{FullName: "Đỗ Quang Huy", Email: "huy@gmail.com", Password: "MatKhau@123"})
	if err != nil {
		e.t.Fatal(err)
	}
	return res.Token
}

func TestBooksQueryWithNestedFields(t *testing.T) {
	e := newEnv(t)
	r := e.exec("", `query($c: ID) { books(categoryId: $c, sort: price_asc, pageSize: 5) {
		pageInfo { total totalPages }
		items { id title price publicationYear authors { name bookCount } categories { name bookCount } }
	} }`, map[string]any{"c": "2"})
	if len(r.Errors) > 0 {
		t.Fatal(r.Errors)
	}
	books := r.Data["books"].(map[string]any)
	if books["pageInfo"].(map[string]any)["total"].(float64) != 2 {
		t.Fatalf("tổng sai: %v", books)
	}
	first := books["items"].([]any)[0].(map[string]any)
	if first["price"].(float64) != 98000 || first["publicationYear"] != nil {
		t.Fatalf("sách đầu tiên sai: %v", first)
	}
	cat := first["categories"].([]any)[0].(map[string]any)
	if cat["name"] != "Trinh thám" || cat["bookCount"].(float64) != 2 {
		t.Fatalf("thể loại lồng nhau sai: %v", cat)
	}
	if first["authors"].([]any)[0].(map[string]any)["bookCount"].(float64) != 1 {
		t.Fatal("bookCount của tác giả phải được tải bổ sung")
	}
}

func TestBookNotFoundReturnsNull(t *testing.T) {
	e := newEnv(t)
	r := e.exec("", `{ book(id: "999") { title } }`, nil)
	if len(r.Errors) > 0 || r.Data["book"] != nil {
		t.Fatalf("sách không tồn tại phải trả null: %+v", r)
	}
	r = e.exec("", `{ book(id: "abc") { title } }`, nil)
	if len(r.Errors) == 0 {
		t.Fatal("id không hợp lệ phải báo lỗi")
	}
}

func TestProtectedFieldsNeedToken(t *testing.T) {
	e := newEnv(t)
	r := e.exec("", `{ me { email } }`, nil)
	if len(r.Errors) > 0 || r.Data["me"] != nil {
		t.Fatalf("me khi chưa đăng nhập phải là null: %+v", r)
	}
	r = e.exec("", `{ cart { total } }`, nil)
	if len(r.Errors) == 0 || !strings.Contains(r.Errors[0].Message, "chưa đăng nhập") {
		t.Fatalf("cart phải báo chưa đăng nhập: %+v", r)
	}
	r = e.exec(e.customerToken(), `{ me { fullName } dashboard { overview { books } } }`, nil)
	if r.Data["me"].(map[string]any)["fullName"] != "Đỗ Quang Huy" {
		t.Fatalf("me sai: %+v", r)
	}
	if r.Data["dashboard"] != nil || len(r.Errors) != 1 || !strings.Contains(r.Errors[0].Message, "không có quyền") {
		t.Fatalf("khách không được xem dashboard: %+v", r)
	}
}

func TestCartAndPlaceOrderMutations(t *testing.T) {
	e := newEnv(t)
	token := e.customerToken()
	r := e.exec(token, `mutation { addToCart(bookId: "1", quantity: 2) { subtotal shippingFee total items { quantity lineTotal book { title } } } }`, nil)
	if len(r.Errors) > 0 {
		t.Fatal(r.Errors)
	}
	cart := r.Data["addToCart"].(map[string]any)
	if cart["total"].(float64) != 300000 || cart["shippingFee"].(float64) != 0 {
		t.Fatalf("giỏ hàng sai: %v", cart)
	}
	r = e.exec(token, `mutation($in: PlaceOrderInput!) { placeOrder(input: $in) { code status statusLabel total paymentMethod items { title quantity } } }`, map[string]any{
		"in": map[string]any{
			"items":           []map[string]any{{"bookId": "2", "quantity": 1}},
			"shippingName":    "Đỗ Quang Huy",
			"shippingPhone":   "0901112233",
			"shippingAddress": "88 Hùng Vương, TP. Huế, Thừa Thiên Huế",
			"paymentMethod":   "bank_transfer",
		},
	})
	if len(r.Errors) > 0 {
		t.Fatal(r.Errors)
	}
	order := r.Data["placeOrder"].(map[string]any)
	if order["statusLabel"] != "Chờ xác nhận" || order["total"].(float64) != 320000 || order["paymentMethod"] != "bank_transfer" {
		t.Fatalf("đơn hàng sai: %v", order)
	}
	r = e.exec(token, `{ myOrders { pageInfo { total } items { code items { title } } } }`, nil)
	if r.Data["myOrders"].(map[string]any)["pageInfo"].(map[string]any)["total"].(float64) != 1 {
		t.Fatalf("myOrders sai: %+v", r)
	}
	r = e.exec(token, `mutation { updateOrderStatus(id: "1", status: confirmed) { status } }`, nil)
	if len(r.Errors) == 0 {
		t.Fatal("khách không được đổi trạng thái đơn")
	}
}

func TestReviewMutationValidation(t *testing.T) {
	e := newEnv(t)
	token := e.customerToken()
	r := e.exec(token, `mutation { writeReview(bookId: "1", rating: 9, comment: "ok") { id } }`, nil)
	if len(r.Errors) == 0 || r.Errors[0].Message != (&model.ValidationError{}).Error() {
		t.Fatalf("đánh giá không hợp lệ phải báo lỗi: %+v", r)
	}
	r = e.exec(token, `mutation { writeReview(bookId: "1", rating: 5, comment: "Truyện tuổi thơ, đọc lại vẫn hay") { rating userName } }`, nil)
	if len(r.Errors) > 0 || r.Data["writeReview"].(map[string]any)["userName"] != "Đỗ Quang Huy" {
		t.Fatalf("ghi đánh giá sai: %+v", r)
	}
	r = e.exec("", `{ book(id: "1") { reviews { summary { count average distribution } items { comment } } } }`, nil)
	summary := r.Data["book"].(map[string]any)["reviews"].(map[string]any)["summary"].(map[string]any)
	if summary["count"].(float64) != 1 || summary["distribution"].([]any)[4].(float64) != 1 {
		t.Fatalf("thống kê đánh giá sai: %v", summary)
	}
}

func TestPlaygroundServedForBrowsers(t *testing.T) {
	e := newEnv(t)
	req := httptest.NewRequest(http.MethodGet, "/graphql", nil)
	req.Header.Set("Accept", "text/html")
	w := httptest.NewRecorder()
	e.handler.ServeHTTP(w, req)
	if !strings.Contains(w.Body.String(), "GraphiQL") {
		t.Fatal("trình duyệt phải nhận trang GraphiQL")
	}
	get := httptest.NewRequest(http.MethodGet, `/graphql?query={categories{name}}`, nil)
	w = httptest.NewRecorder()
	e.handler.ServeHTTP(w, get)
	if !strings.Contains(w.Body.String(), "Giả tưởng") {
		t.Fatalf("truy vấn GET phải chạy được: %s", w.Body.String())
	}
}

func TestDepthLimitAllowsIntrospectionButRejectsAbuse(t *testing.T) {
	e := newEnv(t)
	typeRef := "name"
	for i := 0; i < 9; i++ {
		typeRef = "kind name ofType { " + typeRef + " }"
	}
	r := e.exec("", `{ __schema { types { name fields { name type { `+typeRef+` } } } } }`, nil)
	if len(r.Errors) > 0 {
		t.Fatalf("introspection của GraphiQL phải chạy được, lỗi: %v", r.Errors)
	}
	nested := "name"
	for i := 0; i < 5; i++ {
		nested = "books { items { authors { " + nested + " } } }"
	}
	r = e.exec("", `{ `+nested+` }`, nil)
	if len(r.Errors) == 0 || !strings.Contains(r.Errors[0].Message, "depth") {
		t.Fatalf("truy vấn lồng quá sâu phải bị từ chối vì độ sâu, nhận: %v", r.Errors)
	}
}
