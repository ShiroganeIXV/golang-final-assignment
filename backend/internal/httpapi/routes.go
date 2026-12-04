package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"sachviet/internal/model"
	"sachviet/internal/service"
)

type Access int

const (
	Public Access = iota
	Customer
	Admin
)

type Param struct {
	Name        string
	In          string
	Type        string
	Description string
	Enum        []string
}

type Route struct {
	Method      string
	Path        string
	Tag         string
	Summary     string
	Description string
	Access      Access
	Params      []Param
	Body        any
	Status      int
	Response    any
	handler     gin.HandlerFunc
}

func q(name, typ, desc string, enum ...string) Param {
	return Param{Name: name, In: "query", Type: typ, Description: desc, Enum: enum}
}

func p(name, desc string) Param {
	return Param{Name: name, In: "path", Type: "integer", Description: desc}
}

var pagingParams = []Param{
	q("page", "integer", "Số trang, bắt đầu từ 1"),
	q("pageSize", "integer", "Số bản ghi mỗi trang"),
}

func (h *Handler) Routes() []Route {
	bookQuery := append([]Param{
		q("q", "string", "Từ khóa: tên sách, tên gốc, tác giả hoặc ISBN-13"),
		q("category", "integer", "Mã thể loại"),
		q("author", "integer", "Mã tác giả"),
		q("minPrice", "integer", "Giá thấp nhất (VND)"),
		q("maxPrice", "integer", "Giá cao nhất (VND)"),
		q("minRating", "number", "Điểm đánh giá tối thiểu (0-5)"),
		q("inStock", "boolean", "Chỉ lấy sách còn hàng"),
		q("sort", "string", "Cách sắp xếp", model.SortPopular, model.SortNewest, model.SortPriceAsc, model.SortPriceDesc, model.SortRating, model.SortBestseller, model.SortTitle),
	}, pagingParams...)
	statusEnum := []string{model.OrderPending, model.OrderConfirmed, model.OrderShipping, model.OrderDelivered, model.OrderCancelled}
	return []Route{
		{Method: http.MethodGet, Path: "/api/health", Tag: "Hệ thống", Summary: "Kiểm tra tình trạng máy chủ và kết nối Neon", Response: HealthResponse{}, handler: h.health},

		{Method: http.MethodPost, Path: "/api/auth/register", Tag: "Xác thực", Summary: "Đăng ký tài khoản khách hàng", Body: service.RegisterInput{}, Status: http.StatusCreated, Response: service.AuthResult{}, handler: h.register},
		{Method: http.MethodPost, Path: "/api/auth/login", Tag: "Xác thực", Summary: "Đăng nhập, nhận JWT", Body: service.LoginInput{}, Response: service.AuthResult{}, handler: h.login},
		{Method: http.MethodGet, Path: "/api/me", Tag: "Xác thực", Summary: "Thông tin tài khoản đang đăng nhập", Access: Customer, Response: model.User{}, handler: h.me},
		{Method: http.MethodPut, Path: "/api/me", Tag: "Xác thực", Summary: "Cập nhật hồ sơ cá nhân", Access: Customer, Body: service.ProfileInput{}, Response: model.User{}, handler: h.updateMe},

		{Method: http.MethodGet, Path: "/api/books", Tag: "Sách", Summary: "Danh sách sách có tìm kiếm, lọc, sắp xếp và phân trang", Params: bookQuery, Response: model.Page[model.Book]{}, handler: h.listBooks},
		{Method: http.MethodGet, Path: "/api/books/:id", Tag: "Sách", Summary: "Chi tiết một cuốn sách", Params: []Param{p("id", "Mã sách")}, Response: model.Book{}, handler: h.getBook},
		{Method: http.MethodGet, Path: "/api/books/:id/related", Tag: "Sách", Summary: "Sách cùng thể loại được quan tâm nhiều", Params: []Param{p("id", "Mã sách")}, Response: []model.Book{}, handler: h.relatedBooks},
		{Method: http.MethodGet, Path: "/api/categories", Tag: "Danh mục", Summary: "Danh sách thể loại kèm số đầu sách", Response: []model.Category{}, handler: h.listCategories},
		{Method: http.MethodGet, Path: "/api/authors", Tag: "Danh mục", Summary: "Danh sách tác giả", Params: append([]Param{q("q", "string", "Tìm theo tên tác giả")}, pagingParams...), Response: model.Page[model.Author]{}, handler: h.listAuthors},
		{Method: http.MethodGet, Path: "/api/authors/:id", Tag: "Danh mục", Summary: "Thông tin tác giả", Params: []Param{p("id", "Mã tác giả")}, Response: model.Author{}, handler: h.getAuthor},

		{Method: http.MethodGet, Path: "/api/books/:id/reviews", Tag: "Đánh giá", Summary: "Đánh giá của một cuốn sách kèm thống kê số sao", Params: append([]Param{p("id", "Mã sách")}, pagingParams...), Response: service.ReviewPage{}, handler: h.listReviews},
		{Method: http.MethodPost, Path: "/api/books/:id/reviews", Tag: "Đánh giá", Summary: "Viết hoặc sửa đánh giá của mình", Access: Customer, Params: []Param{p("id", "Mã sách")}, Body: service.ReviewInput{}, Status: http.StatusCreated, Response: model.Review{}, handler: h.writeReview},
		{Method: http.MethodDelete, Path: "/api/reviews/:id", Tag: "Đánh giá", Summary: "Xóa đánh giá (chủ đánh giá hoặc quản trị viên)", Access: Customer, Params: []Param{p("id", "Mã đánh giá")}, Response: MessageResponse{}, handler: h.deleteReview},

		{Method: http.MethodGet, Path: "/api/cart", Tag: "Giỏ hàng", Summary: "Xem giỏ hàng", Access: Customer, Response: model.Cart{}, handler: h.getCart},
		{Method: http.MethodPost, Path: "/api/cart/items", Tag: "Giỏ hàng", Summary: "Thêm sách vào giỏ (cộng dồn số lượng)", Access: Customer, Body: CartItemInput{}, Response: model.Cart{}, handler: h.addCartItem},
		{Method: http.MethodPut, Path: "/api/cart/items/:bookId", Tag: "Giỏ hàng", Summary: "Đặt lại số lượng một cuốn trong giỏ", Access: Customer, Params: []Param{p("bookId", "Mã sách")}, Body: QuantityInput{}, Response: model.Cart{}, handler: h.setCartItem},
		{Method: http.MethodDelete, Path: "/api/cart/items/:bookId", Tag: "Giỏ hàng", Summary: "Bỏ một cuốn khỏi giỏ", Access: Customer, Params: []Param{p("bookId", "Mã sách")}, Response: model.Cart{}, handler: h.removeCartItem},
		{Method: http.MethodDelete, Path: "/api/cart", Tag: "Giỏ hàng", Summary: "Xóa toàn bộ giỏ hàng", Access: Customer, Response: model.Cart{}, handler: h.clearCart},

		{Method: http.MethodPost, Path: "/api/orders", Tag: "Đơn hàng", Summary: "Đặt hàng: kiểm tra tồn kho, trừ kho, tính phí giao hàng trong một giao dịch", Access: Customer, Body: model.PlaceOrderInput{}, Status: http.StatusCreated, Response: model.Order{}, handler: h.placeOrder},
		{Method: http.MethodGet, Path: "/api/orders", Tag: "Đơn hàng", Summary: "Đơn hàng của tôi", Access: Customer, Params: append([]Param{q("status", "string", "Lọc theo trạng thái", statusEnum...)}, pagingParams...), Response: model.Page[model.Order]{}, handler: h.listOrders},
		{Method: http.MethodGet, Path: "/api/orders/:id", Tag: "Đơn hàng", Summary: "Chi tiết đơn hàng", Access: Customer, Params: []Param{p("id", "Mã đơn hàng")}, Response: model.Order{}, handler: h.getOrder},
		{Method: http.MethodPost, Path: "/api/orders/:id/cancel", Tag: "Đơn hàng", Summary: "Khách hủy đơn khi đơn còn chờ xác nhận", Access: Customer, Params: []Param{p("id", "Mã đơn hàng")}, Response: model.Order{}, handler: h.cancelOrder},

		{Method: http.MethodGet, Path: "/api/admin/dashboard", Tag: "Quản trị", Summary: "Tổng quan, doanh thu 12 tháng, top sách bán chạy", Access: Admin, Response: service.Dashboard{}, handler: h.dashboard},
		{Method: http.MethodGet, Path: "/api/admin/orders", Tag: "Quản trị", Summary: "Tất cả đơn hàng", Access: Admin, Params: append([]Param{q("status", "string", "Lọc theo trạng thái", statusEnum...), q("q", "string", "Mã đơn, tên, email hoặc số điện thoại"), q("userId", "integer", "Mã khách hàng")}, pagingParams...), Response: model.Page[model.Order]{}, handler: h.adminOrders},
		{Method: http.MethodPatch, Path: "/api/admin/orders/:id/status", Tag: "Quản trị", Summary: "Chuyển trạng thái đơn hàng (phát sự kiện realtime)", Access: Admin, Params: []Param{p("id", "Mã đơn hàng")}, Body: StatusInput{}, Response: model.Order{}, handler: h.updateOrderStatus},
		{Method: http.MethodPost, Path: "/api/admin/books", Tag: "Quản trị", Summary: "Thêm sách", Access: Admin, Body: model.BookInput{}, Status: http.StatusCreated, Response: model.Book{}, handler: h.createBook},
		{Method: http.MethodPut, Path: "/api/admin/books/:id", Tag: "Quản trị", Summary: "Sửa sách", Access: Admin, Params: []Param{p("id", "Mã sách")}, Body: model.BookInput{}, Response: model.Book{}, handler: h.updateBook},
		{Method: http.MethodDelete, Path: "/api/admin/books/:id", Tag: "Quản trị", Summary: "Xóa sách chưa phát sinh đơn hàng", Access: Admin, Params: []Param{p("id", "Mã sách")}, Response: MessageResponse{}, handler: h.deleteBook},
		{Method: http.MethodPost, Path: "/api/admin/categories", Tag: "Quản trị", Summary: "Thêm thể loại", Access: Admin, Body: service.CategoryInput{}, Status: http.StatusCreated, Response: model.Category{}, handler: h.createCategory},
		{Method: http.MethodPut, Path: "/api/admin/categories/:id", Tag: "Quản trị", Summary: "Sửa thể loại", Access: Admin, Params: []Param{p("id", "Mã thể loại")}, Body: service.CategoryInput{}, Response: model.Category{}, handler: h.updateCategory},
		{Method: http.MethodDelete, Path: "/api/admin/categories/:id", Tag: "Quản trị", Summary: "Xóa thể loại", Access: Admin, Params: []Param{p("id", "Mã thể loại")}, Response: MessageResponse{}, handler: h.deleteCategory},
		{Method: http.MethodGet, Path: "/api/admin/users", Tag: "Quản trị", Summary: "Danh sách người dùng", Access: Admin, Params: append([]Param{q("q", "string", "Tên hoặc email")}, pagingParams...), Response: model.Page[model.User]{}, handler: h.adminUsers},
	}
}
