package model

import (
	"errors"
	"time"
)

var (
	ErrNotFound      = errors.New("không tìm thấy dữ liệu")
	ErrConflict      = errors.New("dữ liệu đã tồn tại")
	ErrUnauthorized  = errors.New("chưa đăng nhập hoặc phiên đăng nhập đã hết hạn")
	ErrForbidden     = errors.New("không có quyền thực hiện thao tác này")
	ErrInvalidLogin  = errors.New("email hoặc mật khẩu không đúng")
	ErrOutOfStock    = errors.New("sách không đủ số lượng tồn kho")
	ErrInvalidStatus = errors.New("không thể chuyển trạng thái đơn hàng như yêu cầu")
)

type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string {
	return "dữ liệu không hợp lệ"
}

func NewValidationError() *ValidationError {
	return &ValidationError{Fields: map[string]string{}}
}

func (e *ValidationError) Add(field, message string) {
	if _, ok := e.Fields[field]; !ok {
		e.Fields[field] = message
	}
}

func (e *ValidationError) OrNil() error {
	if len(e.Fields) == 0 {
		return nil
	}
	return e
}

const (
	RoleCustomer = "customer"
	RoleAdmin    = "admin"
)

type User struct {
	ID        int64     `json:"id"`
	FullName  string    `json:"fullName"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Address   string    `json:"address"`
	Role      string    `json:"role"`
	AvatarURL string    `json:"avatarUrl,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

type UserWithPassword struct {
	User
	PasswordHash string
}

type AuthorRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type CategoryRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type Author struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Slug      string `json:"slug"`
	BookCount int    `json:"bookCount"`
}

type Category struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	BookCount   int    `json:"bookCount"`
}

type Book struct {
	ID              int64         `json:"id"`
	Title           string        `json:"title"`
	OriginalTitle   string        `json:"originalTitle"`
	Slug            string        `json:"slug"`
	ISBN13          string        `json:"isbn13"`
	Description     string        `json:"description"`
	CoverURL        string        `json:"coverUrl"`
	Price           int           `json:"price"`
	Stock           int           `json:"stock"`
	PublicationYear *int          `json:"publicationYear"`
	Language        string        `json:"language"`
	AverageRating   float64       `json:"averageRating"`
	RatingsCount    int           `json:"ratingsCount"`
	SoldCount       int           `json:"soldCount"`
	Authors         []AuthorRef   `json:"authors"`
	Categories      []CategoryRef `json:"categories"`
	CreatedAt       time.Time     `json:"createdAt"`
	UpdatedAt       time.Time     `json:"updatedAt"`
}

type BookInput struct {
	Title           string   `json:"title"`
	OriginalTitle   string   `json:"originalTitle"`
	ISBN13          string   `json:"isbn13"`
	Description     string   `json:"description"`
	CoverURL        string   `json:"coverUrl"`
	Price           int      `json:"price"`
	Stock           int      `json:"stock"`
	PublicationYear *int     `json:"publicationYear"`
	Language        string   `json:"language"`
	AuthorNames     []string `json:"authorNames"`
	CategoryIDs     []int64  `json:"categoryIds"`
}

const (
	SortNewest     = "newest"
	SortPriceAsc   = "price_asc"
	SortPriceDesc  = "price_desc"
	SortRating     = "rating"
	SortBestseller = "bestseller"
	SortPopular    = "popular"
	SortTitle      = "title"
)

type BookFilter struct {
	Query      string
	CategoryID int64
	AuthorID   int64
	MinPrice   int
	MaxPrice   int
	MinRating  float64
	InStock    bool
	Sort       string
	Page       int
	PageSize   int
}

type Page[T any] struct {
	Items      []T `json:"items"`
	Total      int `json:"total"`
	Page       int `json:"page"`
	PageSize   int `json:"pageSize"`
	TotalPages int `json:"totalPages"`
}

func NewPage[T any](items []T, total, page, size int) Page[T] {
	if items == nil {
		items = []T{}
	}
	pages := 0
	if size > 0 {
		pages = (total + size - 1) / size
	}
	return Page[T]{Items: items, Total: total, Page: page, PageSize: size, TotalPages: pages}
}

type Review struct {
	ID        int64     `json:"id"`
	BookID    int64     `json:"bookId"`
	UserID    int64     `json:"userId"`
	UserName  string    `json:"userName"`
	Rating    int       `json:"rating"`
	Comment   string    `json:"comment"`
	CreatedAt time.Time `json:"createdAt"`
}

type ReviewSummary struct {
	Average      float64 `json:"average"`
	Count        int     `json:"count"`
	Distribution [5]int  `json:"distribution"`
}

type CartItem struct {
	BookID   int64     `json:"bookId"`
	Title    string    `json:"title"`
	Slug     string    `json:"slug"`
	CoverURL string    `json:"coverUrl"`
	Price    int       `json:"price"`
	Stock    int       `json:"stock"`
	Quantity int       `json:"quantity"`
	AddedAt  time.Time `json:"addedAt"`
}

type Cart struct {
	Items       []CartItem `json:"items"`
	Subtotal    int        `json:"subtotal"`
	ShippingFee int        `json:"shippingFee"`
	Total       int        `json:"total"`
}

const (
	OrderPending   = "pending"
	OrderConfirmed = "confirmed"
	OrderShipping  = "shipping"
	OrderDelivered = "delivered"
	OrderCancelled = "cancelled"
)

type OrderItem struct {
	BookID    int64  `json:"bookId"`
	Title     string `json:"title"`
	CoverURL  string `json:"coverUrl"`
	UnitPrice int    `json:"unitPrice"`
	Quantity  int    `json:"quantity"`
	LineTotal int    `json:"lineTotal"`
}

type Order struct {
	ID              int64       `json:"id"`
	Code            string      `json:"code"`
	UserID          int64       `json:"userId"`
	CustomerName    string      `json:"customerName"`
	CustomerEmail   string      `json:"customerEmail"`
	Status          string      `json:"status"`
	PaymentMethod   string      `json:"paymentMethod"`
	PaymentStatus   string      `json:"paymentStatus"`
	ShippingName    string      `json:"shippingName"`
	ShippingPhone   string      `json:"shippingPhone"`
	ShippingAddress string      `json:"shippingAddress"`
	Subtotal        int         `json:"subtotal"`
	ShippingFee     int         `json:"shippingFee"`
	Total           int         `json:"total"`
	Note            string      `json:"note"`
	ItemCount       int         `json:"itemCount"`
	Items           []OrderItem `json:"items,omitempty"`
	CreatedAt       time.Time   `json:"createdAt"`
	UpdatedAt       time.Time   `json:"updatedAt"`
}

type OrderLine struct {
	BookID   int64 `json:"bookId"`
	Quantity int   `json:"quantity"`
}

type PlaceOrderInput struct {
	Items           []OrderLine `json:"items"`
	ShippingName    string      `json:"shippingName"`
	ShippingPhone   string      `json:"shippingPhone"`
	ShippingAddress string      `json:"shippingAddress"`
	PaymentMethod   string      `json:"paymentMethod"`
	Note            string      `json:"note"`
}

type NewOrder struct {
	UserID          int64
	Lines           []OrderLine
	ShippingName    string
	ShippingPhone   string
	ShippingAddress string
	PaymentMethod   string
	Note            string
}

type OrderFilter struct {
	UserID   int64
	Status   string
	Query    string
	Page     int
	PageSize int
}

type Overview struct {
	Revenue       int64 `json:"revenue"`
	Orders        int   `json:"orders"`
	PendingOrders int   `json:"pendingOrders"`
	Customers     int   `json:"customers"`
	Books         int   `json:"books"`
	OutOfStock    int   `json:"outOfStock"`
}

type MonthlyRevenue struct {
	Month   string `json:"month"`
	Revenue int64  `json:"revenue"`
	Orders  int    `json:"orders"`
}

type TopBook struct {
	BookID   int64  `json:"bookId"`
	Title    string `json:"title"`
	CoverURL string `json:"coverUrl"`
	Sold     int    `json:"sold"`
	Revenue  int64  `json:"revenue"`
}
