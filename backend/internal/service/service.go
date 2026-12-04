package service

import (
	"context"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"sachviet/internal/model"
)

type Repository interface {
	Ping(ctx context.Context) error

	ListBooks(ctx context.Context, f model.BookFilter) ([]model.Book, int, error)
	GetBook(ctx context.Context, id int64) (model.Book, error)
	GetBooksByIDs(ctx context.Context, ids []int64) ([]model.Book, error)
	RelatedBooks(ctx context.Context, id int64, limit int) ([]model.Book, error)
	CreateBook(ctx context.Context, in model.BookInput) (model.Book, error)
	UpdateBook(ctx context.Context, id int64, in model.BookInput) (model.Book, error)
	DeleteBook(ctx context.Context, id int64) error

	ListCategories(ctx context.Context) ([]model.Category, error)
	CreateCategory(ctx context.Context, name, description string) (model.Category, error)
	UpdateCategory(ctx context.Context, id int64, name, description string) (model.Category, error)
	DeleteCategory(ctx context.Context, id int64) error
	ListAuthors(ctx context.Context, query string, page, size int) ([]model.Author, int, error)
	GetAuthor(ctx context.Context, id int64) (model.Author, error)

	CreateUser(ctx context.Context, u model.UserWithPassword) (model.User, error)
	GetUserByEmail(ctx context.Context, email string) (model.UserWithPassword, error)
	GetUser(ctx context.Context, id int64) (model.User, error)
	UpdateProfile(ctx context.Context, id int64, fullName, phone, address string) (model.User, error)
	ListUsers(ctx context.Context, query string, page, size int) ([]model.User, int, error)

	ListReviews(ctx context.Context, bookID int64, page, size int) ([]model.Review, int, error)
	ReviewSummary(ctx context.Context, bookID int64) (model.ReviewSummary, error)
	UpsertReview(ctx context.Context, r model.Review) (model.Review, error)
	DeleteReview(ctx context.Context, id, userID int64, isAdmin bool) error

	CartItems(ctx context.Context, userID int64) ([]model.CartItem, error)
	SetCartItem(ctx context.Context, userID, bookID int64, quantity int) error
	RemoveCartItem(ctx context.Context, userID, bookID int64) error
	ClearCart(ctx context.Context, userID int64) error

	CreateOrder(ctx context.Context, in model.NewOrder, shippingFee func(int) int) (model.Order, error)
	GetOrder(ctx context.Context, id int64) (model.Order, error)
	ListOrders(ctx context.Context, f model.OrderFilter) ([]model.Order, int, error)
	UpdateOrderStatus(ctx context.Context, id int64, next string, allowed func(from, to string) bool) (model.Order, string, error)

	Overview(ctx context.Context) (model.Overview, error)
	MonthlyRevenue(ctx context.Context, months int) ([]model.MonthlyRevenue, error)
	TopBooks(ctx context.Context, limit int) ([]model.TopBook, error)
}

type Event struct {
	Type      string    `json:"type"`
	UserID    int64     `json:"userId"`
	Data      any       `json:"data"`
	CreatedAt time.Time `json:"createdAt"`
}

const (
	EventOrderCreated       = "order.created"
	EventOrderStatusChanged = "order.status_changed"
	EventStockChanged       = "book.stock_changed"
)

type Publisher interface {
	Publish(e Event)
}

type noopPublisher struct{}

func (noopPublisher) Publish(Event) {}

type Services struct {
	Auth    *AuthService
	Catalog *CatalogService
	Cart    *CartService
	Orders  *OrderService
	Reviews *ReviewService
	Admin   *AdminService
}

func New(repo Repository, pub Publisher, jwtSecret string, jwtTTL time.Duration) *Services {
	if pub == nil {
		pub = noopPublisher{}
	}
	return &Services{
		Auth:    NewAuthService(repo, jwtSecret, jwtTTL),
		Catalog: &CatalogService{repo: repo},
		Cart:    &CartService{repo: repo},
		Orders:  &OrderService{repo: repo, pub: pub, now: time.Now},
		Reviews: &ReviewService{repo: repo},
		Admin:   &AdminService{repo: repo},
	}
}

const (
	FreeShippingThreshold = 300000
	StandardShippingFee   = 30000
)

func ShippingFee(subtotal int) int {
	if subtotal == 0 || subtotal >= FreeShippingThreshold {
		return 0
	}
	return StandardShippingFee
}

func normalizePage(page, size, defSize, maxSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = defSize
	}
	if size > maxSize {
		size = maxSize
	}
	return page, size
}

var (
	emailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]{2,}$`)
	phonePattern = regexp.MustCompile(`^0[35789][0-9]{8}$`)
	isbnPattern  = regexp.MustCompile(`^97[89][0-9]{10}$`)
)

func textLen(s string) int {
	return utf8.RuneCountInString(strings.TrimSpace(s))
}
