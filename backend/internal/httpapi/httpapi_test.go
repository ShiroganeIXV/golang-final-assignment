package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"sachviet/internal/memstore"
	"sachviet/internal/model"
	"sachviet/internal/service"
)

type testAPI struct {
	t      *testing.T
	router *gin.Engine
	routes []Route
	store  *memstore.Store
	svc    *service.Services
}

func newTestAPI(t *testing.T) *testAPI {
	t.Helper()
	gin.SetMode(gin.TestMode)
	store := memstore.New()
	hash, _ := bcrypt.GenerateFromPassword([]byte("Admin@123"), bcrypt.MinCost)
	store.AddUser(model.UserWithPassword{User: model.User{ID: 1, FullName: "Quản trị", Email: "admin@sachviet.vn", Role: model.RoleAdmin}, PasswordHash: string(hash)})
	hash, _ = bcrypt.GenerateFromPassword([]byte("Khach@123"), bcrypt.MinCost)
	store.AddUser(model.UserWithPassword{User: model.User{ID: 2, FullName: "Trần Minh Khoa", Email: "khach@sachviet.vn", Role: model.RoleCustomer}, PasswordHash: string(hash)})
	svc := service.New(store, nil, "khoa-bi-mat-dung-cho-kiem-thu-123", time.Hour)
	r, routes := NewRouter(Options{Services: svc, Ping: store.Ping})
	return &testAPI{t: t, router: r, routes: routes, store: store, svc: svc}
}

func (a *testAPI) do(method, path, token string, body any) (*httptest.ResponseRecorder, map[string]any) {
	a.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		switch b := body.(type) {
		case string:
			buf.WriteString(b)
		default:
			_ = json.NewEncoder(&buf).Encode(b)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	a.router.ServeHTTP(w, req)
	var out map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w, out
}

func (a *testAPI) login(email, password string) string {
	a.t.Helper()
	w, body := a.do(http.MethodPost, "/api/auth/login", "", map[string]string{"email": email, "password": password})
	if w.Code != http.StatusOK {
		a.t.Fatalf("đăng nhập %s thất bại: %d %s", email, w.Code, w.Body.String())
	}
	return body["token"].(string)
}

func TestHealth(t *testing.T) {
	api := newTestAPI(t)
	w, body := api.do(http.MethodGet, "/api/health", "", nil)
	if w.Code != http.StatusOK || body["database"] != "ok" {
		t.Fatalf("health sai: %d %v", w.Code, body)
	}
}

func TestListBooksAndDetail(t *testing.T) {
	api := newTestAPI(t)
	w, body := api.do(http.MethodGet, "/api/books?category=2&sort=price_asc&pageSize=1", "", nil)
	if w.Code != http.StatusOK {
		t.Fatal(w.Body.String())
	}
	if body["total"].(float64) != 2 || body["totalPages"].(float64) != 2 {
		t.Fatalf("phân trang sai: %v", body)
	}
	first := body["items"].([]any)[0].(map[string]any)
	if first["title"] != "Án mạng trên chuyến tàu tốc hành" {
		t.Fatalf("sắp xếp giá tăng dần sai: %v", first["title"])
	}
	w, body = api.do(http.MethodGet, "/api/books/1", "", nil)
	if w.Code != http.StatusOK || body["authors"].([]any)[0].(map[string]any)["name"] != "J.K. Rowling" {
		t.Fatalf("chi tiết sách sai: %s", w.Body.String())
	}
	if w, _ := api.do(http.MethodGet, "/api/books/999", "", nil); w.Code != http.StatusNotFound {
		t.Fatalf("sách không tồn tại phải 404, nhận %d", w.Code)
	}
	if w, _ := api.do(http.MethodGet, "/api/books/abc", "", nil); w.Code != http.StatusBadRequest {
		t.Fatalf("id không phải số phải 400, nhận %d", w.Code)
	}
}

func TestAuthFlowAndProtectedRoutes(t *testing.T) {
	api := newTestAPI(t)
	if w, _ := api.do(http.MethodGet, "/api/cart", "", nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("thiếu token phải 401, nhận %d", w.Code)
	}
	if w, _ := api.do(http.MethodGet, "/api/cart", "token-gia", nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("token giả phải 401, nhận %d", w.Code)
	}
	if w, _ := api.do(http.MethodPost, "/api/auth/login", "", map[string]string{"email": "khach@sachviet.vn", "password": "sai"}); w.Code != http.StatusUnauthorized {
		t.Fatalf("sai mật khẩu phải 401, nhận %d", w.Code)
	}
	w, body := api.do(http.MethodPost, "/api/auth/register", "", map[string]string{"fullName": "Võ Thị Mai", "email": "mai@gmail.com", "password": "MatKhau@123"})
	if w.Code != http.StatusCreated || body["token"] == "" {
		t.Fatalf("đăng ký phải 201: %s", w.Body.String())
	}
	w, body = api.do(http.MethodGet, "/api/me", body["token"].(string), nil)
	if w.Code != http.StatusOK || body["email"] != "mai@gmail.com" {
		t.Fatalf("/api/me sai: %s", w.Body.String())
	}
	customer := api.login("khach@sachviet.vn", "Khach@123")
	if w, _ := api.do(http.MethodGet, "/api/admin/dashboard", customer, nil); w.Code != http.StatusForbidden {
		t.Fatalf("khách vào trang quản trị phải 403, nhận %d", w.Code)
	}
	admin := api.login("admin@sachviet.vn", "Admin@123")
	if w, _ := api.do(http.MethodGet, "/api/admin/dashboard", admin, nil); w.Code != http.StatusOK {
		t.Fatalf("admin xem dashboard phải 200, nhận %d", w.Code)
	}
}

func TestValidationErrorsReturn422(t *testing.T) {
	api := newTestAPI(t)
	w, body := api.do(http.MethodPost, "/api/auth/register", "", map[string]string{"fullName": "A", "email": "x", "password": "1"})
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("phải 422, nhận %d", w.Code)
	}
	if len(body["fields"].(map[string]any)) != 3 {
		t.Fatalf("phải có 3 trường lỗi: %v", body["fields"])
	}
	if w, _ := api.do(http.MethodPost, "/api/auth/login", "", "{không phải json"); w.Code != http.StatusBadRequest {
		t.Fatalf("JSON hỏng phải 400, nhận %d", w.Code)
	}
}

func TestCartOrderAndAdminStatusFlow(t *testing.T) {
	api := newTestAPI(t)
	customer := api.login("khach@sachviet.vn", "Khach@123")
	admin := api.login("admin@sachviet.vn", "Admin@123")

	w, cart := api.do(http.MethodPost, "/api/cart/items", customer, map[string]any{"bookId": 1})
	if w.Code != http.StatusOK || cart["total"].(float64) != 180000 {
		t.Fatalf("thêm giỏ hàng sai (150k + 30k phí ship): %s", w.Body.String())
	}
	w, _ = api.do(http.MethodPut, "/api/cart/items/2", customer, map[string]any{"quantity": 9})
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("vượt tồn kho phải 422, nhận %d", w.Code)
	}
	w, order := api.do(http.MethodPost, "/api/orders", customer, map[string]any{
		"items":           []map[string]any{{"bookId": 1, "quantity": 2}},
		"shippingName":    "Trần Minh Khoa",
		"shippingPhone":   "0912345678",
		"shippingAddress": "45 Xuân Thủy, Cầu Giấy, Hà Nội",
		"paymentMethod":   "vnpay",
	})
	if w.Code != http.StatusCreated || order["status"] != "pending" || order["total"].(float64) != 300000 {
		t.Fatalf("đặt hàng sai: %s", w.Body.String())
	}
	id := int64(order["id"].(float64))
	path := "/api/admin/orders/" + strconv.FormatInt(id, 10) + "/status"
	if w, _ := api.do(http.MethodPatch, path, customer, map[string]string{"status": "confirmed"}); w.Code != http.StatusForbidden {
		t.Fatalf("khách đổi trạng thái phải 403, nhận %d", w.Code)
	}
	if w, _ := api.do(http.MethodPatch, path, admin, map[string]string{"status": "delivered"}); w.Code != http.StatusConflict {
		t.Fatalf("nhảy trạng thái sai phải 409, nhận %d", w.Code)
	}
	w, updated := api.do(http.MethodPatch, path, admin, map[string]string{"status": "confirmed"})
	if w.Code != http.StatusOK || updated["status"] != "confirmed" {
		t.Fatalf("xác nhận đơn sai: %s", w.Body.String())
	}
	if w, _ := api.do(http.MethodPost, "/api/orders/"+strconv.FormatInt(id, 10)+"/cancel", customer, nil); w.Code != http.StatusConflict {
		t.Fatalf("khách hủy đơn đã xác nhận phải 409, nhận %d", w.Code)
	}
	w, list := api.do(http.MethodGet, "/api/orders", customer, nil)
	if w.Code != http.StatusOK || list["total"].(float64) != 1 {
		t.Fatalf("danh sách đơn của tôi sai: %s", w.Body.String())
	}
}

func TestUnknownRoute(t *testing.T) {
	api := newTestAPI(t)
	w, body := api.do(http.MethodGet, "/api/khong-co", "", nil)
	if w.Code != http.StatusNotFound || !strings.Contains(body["error"].(string), "/api/khong-co") {
		t.Fatalf("route lạ phải 404 kèm đường dẫn: %d %v", w.Code, body)
	}
}

func TestOpenAPISpecCoversEveryRoute(t *testing.T) {
	api := newTestAPI(t)
	w := httptest.NewRecorder()
	api.router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/swagger/openapi.json", nil))
	if w.Code != http.StatusOK {
		t.Fatal(w.Code)
	}
	var spec struct {
		OpenAPI    string                               `json:"openapi"`
		Paths      map[string]map[string]map[string]any `json:"paths"`
		Components struct {
			Schemas map[string]any `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &spec); err != nil {
		t.Fatal(err)
	}
	if spec.OpenAPI != "3.0.3" {
		t.Fatalf("phiên bản OpenAPI sai: %s", spec.OpenAPI)
	}
	ops := 0
	for _, rt := range api.routes {
		path := ginParam.ReplaceAllString(rt.Path, "{$1}")
		op, ok := spec.Paths[path][strings.ToLower(rt.Method)]
		if !ok {
			t.Errorf("thiếu %s %s trong spec", rt.Method, path)
			continue
		}
		ops++
		if rt.Access != Public && op["security"] == nil {
			t.Errorf("%s %s cần khai báo security", rt.Method, path)
		}
	}
	if ops != len(api.routes) {
		t.Fatalf("spec có %d/%d thao tác", ops, len(api.routes))
	}
	for _, name := range []string{"Book", "PageBook", "Order", "PlaceOrderInput", "ErrorResponse"} {
		if spec.Components.Schemas[name] == nil {
			t.Errorf("thiếu schema %s", name)
		}
	}
	page := httptest.NewRecorder()
	api.router.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/swagger", nil))
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), "swagger-ui") {
		t.Fatal("trang Swagger UI không trả về")
	}
}
