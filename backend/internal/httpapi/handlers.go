package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"sachviet/internal/model"
	"sachviet/internal/service"
)

type Handler struct {
	svc  *service.Services
	ping func(ctx context.Context) error
}

type HealthResponse struct {
	Status   string `json:"status"`
	Database string `json:"database"`
	Time     string `json:"time"`
}

func (h *Handler) health(c *gin.Context) {
	db := "ok"
	status := http.StatusOK
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()
	if h.ping != nil {
		if err := h.ping(ctx); err != nil {
			db = "lỗi: " + err.Error()
			status = http.StatusServiceUnavailable
		}
	}
	c.JSON(status, HealthResponse{Status: map[bool]string{true: "ok", false: "degraded"}[status == http.StatusOK], Database: db, Time: time.Now().Format(time.RFC3339)})
}

func (h *Handler) listBooks(c *gin.Context) {
	page, err := h.svc.Catalog.ListBooks(c.Request.Context(), model.BookFilter{
		Query:      c.Query("q"),
		CategoryID: queryInt64(c, "category"),
		AuthorID:   queryInt64(c, "author"),
		MinPrice:   queryInt(c, "minPrice"),
		MaxPrice:   queryInt(c, "maxPrice"),
		MinRating:  queryFloat(c, "minRating"),
		InStock:    queryBool(c, "inStock"),
		Sort:       c.Query("sort"),
		Page:       queryInt(c, "page"),
		PageSize:   queryInt(c, "pageSize"),
	})
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, page)
}

func (h *Handler) getBook(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	book, err := h.svc.Catalog.GetBook(c.Request.Context(), id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, book)
}

func (h *Handler) relatedBooks(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	books, err := h.svc.Catalog.RelatedBooks(c.Request.Context(), id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, books)
}

func (h *Handler) listCategories(c *gin.Context) {
	cats, err := h.svc.Catalog.Categories(c.Request.Context())
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, cats)
}

func (h *Handler) listAuthors(c *gin.Context) {
	page, err := h.svc.Catalog.Authors(c.Request.Context(), c.Query("q"), queryInt(c, "page"), queryInt(c, "pageSize"))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, page)
}

func (h *Handler) getAuthor(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	a, err := h.svc.Catalog.Author(c.Request.Context(), id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, a)
}

func (h *Handler) register(c *gin.Context) {
	var in service.RegisterInput
	if !bindJSON(c, &in) {
		return
	}
	res, err := h.svc.Auth.Register(c.Request.Context(), in)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

func (h *Handler) login(c *gin.Context) {
	var in service.LoginInput
	if !bindJSON(c, &in) {
		return
	}
	res, err := h.svc.Auth.Login(c.Request.Context(), in)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) me(c *gin.Context) {
	u, err := h.svc.Auth.Me(c.Request.Context(), identity(c).UserID)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, u)
}

func (h *Handler) updateMe(c *gin.Context) {
	var in service.ProfileInput
	if !bindJSON(c, &in) {
		return
	}
	u, err := h.svc.Auth.UpdateProfile(c.Request.Context(), identity(c).UserID, in)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, u)
}

type CartItemInput struct {
	BookID   int64 `json:"bookId"`
	Quantity int   `json:"quantity"`
}

type QuantityInput struct {
	Quantity int `json:"quantity"`
}

func (h *Handler) getCart(c *gin.Context) {
	cart, err := h.svc.Cart.Get(c.Request.Context(), identity(c).UserID)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, cart)
}

func (h *Handler) addCartItem(c *gin.Context) {
	var in CartItemInput
	if !bindJSON(c, &in) {
		return
	}
	if in.Quantity == 0 {
		in.Quantity = 1
	}
	cart, err := h.svc.Cart.Add(c.Request.Context(), identity(c).UserID, in.BookID, in.Quantity)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, cart)
}

func (h *Handler) setCartItem(c *gin.Context) {
	bookID, ok := pathID(c, "bookId")
	if !ok {
		return
	}
	var in QuantityInput
	if !bindJSON(c, &in) {
		return
	}
	cart, err := h.svc.Cart.Set(c.Request.Context(), identity(c).UserID, bookID, in.Quantity)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, cart)
}

func (h *Handler) removeCartItem(c *gin.Context) {
	bookID, ok := pathID(c, "bookId")
	if !ok {
		return
	}
	cart, err := h.svc.Cart.Remove(c.Request.Context(), identity(c).UserID, bookID)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, cart)
}

func (h *Handler) clearCart(c *gin.Context) {
	if err := h.svc.Cart.Clear(c.Request.Context(), identity(c).UserID); err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, service.BuildCart(nil))
}

func (h *Handler) placeOrder(c *gin.Context) {
	var in model.PlaceOrderInput
	if !bindJSON(c, &in) {
		return
	}
	order, err := h.svc.Orders.Place(c.Request.Context(), identity(c).UserID, in)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, order)
}

func (h *Handler) listOrders(c *gin.Context) {
	who := identity(c)
	page, err := h.svc.Orders.List(c.Request.Context(), service.Identity{UserID: who.UserID, Role: model.RoleCustomer}, model.OrderFilter{
		Status: c.Query("status"), Page: queryInt(c, "page"), PageSize: queryInt(c, "pageSize"),
	})
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, page)
}

func (h *Handler) getOrder(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	o, err := h.svc.Orders.Get(c.Request.Context(), identity(c), id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, o)
}

func (h *Handler) cancelOrder(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	who := identity(c)
	o, err := h.svc.Orders.UpdateStatus(c.Request.Context(), service.Identity{UserID: who.UserID, Role: model.RoleCustomer}, id, model.OrderCancelled)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, o)
}

func (h *Handler) listReviews(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	page, err := h.svc.Reviews.List(c.Request.Context(), id, queryInt(c, "page"), queryInt(c, "pageSize"))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, page)
}

func (h *Handler) writeReview(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	var in service.ReviewInput
	if !bindJSON(c, &in) {
		return
	}
	r, err := h.svc.Reviews.Write(c.Request.Context(), identity(c).UserID, id, in)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, r)
}

func (h *Handler) deleteReview(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.Reviews.Delete(c.Request.Context(), identity(c), id); err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, MessageResponse{Message: "đã xóa đánh giá"})
}

func (h *Handler) dashboard(c *gin.Context) {
	d, err := h.svc.Admin.Dashboard(c.Request.Context())
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, d)
}

func (h *Handler) adminOrders(c *gin.Context) {
	page, err := h.svc.Orders.List(c.Request.Context(), identity(c), model.OrderFilter{
		Status: c.Query("status"), Query: c.Query("q"), UserID: queryInt64(c, "userId"),
		Page: queryInt(c, "page"), PageSize: queryInt(c, "pageSize"),
	})
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, page)
}

type StatusInput struct {
	Status string `json:"status"`
}

func (h *Handler) updateOrderStatus(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	var in StatusInput
	if !bindJSON(c, &in) {
		return
	}
	o, err := h.svc.Orders.UpdateStatus(c.Request.Context(), identity(c), id, in.Status)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, o)
}

func (h *Handler) createBook(c *gin.Context) {
	var in model.BookInput
	if !bindJSON(c, &in) {
		return
	}
	b, err := h.svc.Admin.CreateBook(c.Request.Context(), in)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, b)
}

func (h *Handler) updateBook(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	var in model.BookInput
	if !bindJSON(c, &in) {
		return
	}
	b, err := h.svc.Admin.UpdateBook(c.Request.Context(), id, in)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, b)
}

func (h *Handler) deleteBook(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.Admin.DeleteBook(c.Request.Context(), id); err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, MessageResponse{Message: "đã xóa sách"})
}

func (h *Handler) createCategory(c *gin.Context) {
	var in service.CategoryInput
	if !bindJSON(c, &in) {
		return
	}
	cat, err := h.svc.Admin.CreateCategory(c.Request.Context(), in)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, cat)
}

func (h *Handler) updateCategory(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	var in service.CategoryInput
	if !bindJSON(c, &in) {
		return
	}
	cat, err := h.svc.Admin.UpdateCategory(c.Request.Context(), id, in)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, cat)
}

func (h *Handler) deleteCategory(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.Admin.DeleteCategory(c.Request.Context(), id); err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, MessageResponse{Message: "đã xóa thể loại"})
}

func (h *Handler) adminUsers(c *gin.Context) {
	page, err := h.svc.Admin.Users(c.Request.Context(), c.Query("q"), queryInt(c, "page"), queryInt(c, "pageSize"))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, page)
}
