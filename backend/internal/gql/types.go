package gql

import (
	"context"
	"sync"
	"time"

	graphql "github.com/graph-gophers/graphql-go"

	"sachviet/internal/model"
	"sachviet/internal/service"
)

type BookPage struct {
	Items    []*Book
	PageInfo PageInfo
}

type AuthorPage struct {
	Items    []*Author
	PageInfo PageInfo
}

type OrderPage struct {
	Items    []*Order
	PageInfo PageInfo
}

type Book struct {
	b model.Book
	r *Resolver
}

func (b *Book) ID() graphql.ID         { return gid(b.b.ID) }
func (b *Book) Title() string          { return b.b.Title }
func (b *Book) OriginalTitle() string  { return b.b.OriginalTitle }
func (b *Book) Slug() string           { return b.b.Slug }
func (b *Book) Isbn13() string         { return b.b.ISBN13 }
func (b *Book) Description() string    { return b.b.Description }
func (b *Book) CoverUrl() string       { return b.b.CoverURL }
func (b *Book) Price() int32           { return int32(b.b.Price) }
func (b *Book) Stock() int32           { return int32(b.b.Stock) }
func (b *Book) Language() string       { return b.b.Language }
func (b *Book) AverageRating() float64 { return b.b.AverageRating }
func (b *Book) RatingsCount() int32    { return int32(b.b.RatingsCount) }
func (b *Book) SoldCount() int32       { return int32(b.b.SoldCount) }

func (b *Book) PublicationYear() *int32 {
	if b.b.PublicationYear == nil {
		return nil
	}
	y := int32(*b.b.PublicationYear)
	return &y
}

func (b *Book) Authors() []*Author {
	out := make([]*Author, 0, len(b.b.Authors))
	for _, a := range b.b.Authors {
		out = append(out, &Author{a: model.Author{ID: a.ID, Name: a.Name, Slug: a.Slug}, r: b.r})
	}
	return out
}

func (b *Book) Categories(ctx context.Context) ([]*Category, error) {
	all, err := b.r.svc.Catalog.Categories(ctx)
	if err != nil {
		return nil, err
	}
	byID := make(map[int64]model.Category, len(all))
	for _, c := range all {
		byID[c.ID] = c
	}
	out := make([]*Category, 0, len(b.b.Categories))
	for _, ref := range b.b.Categories {
		c, ok := byID[ref.ID]
		if !ok {
			c = model.Category{ID: ref.ID, Name: ref.Name, Slug: ref.Slug}
		}
		out = append(out, &Category{c: c, r: b.r})
	}
	return out, nil
}

type PagingArgs struct {
	Page     *int32
	PageSize *int32
}

func (b *Book) Reviews(ctx context.Context, a PagingArgs) (*ReviewPage, error) {
	p, err := b.r.svc.Reviews.List(ctx, b.b.ID, optInt(a.Page), optInt(a.PageSize))
	if err != nil {
		return nil, err
	}
	out := &ReviewPage{PageInfo: pageInfo(p.Page), Summary: &ReviewSummary{s: p.Summary}}
	for _, rv := range p.Items {
		out.Items = append(out.Items, &Review{rv: rv})
	}
	return out, nil
}

func (b *Book) Related(ctx context.Context) ([]*Book, error) {
	books, err := b.r.svc.Catalog.RelatedBooks(ctx, b.b.ID)
	if err != nil {
		return nil, err
	}
	out := make([]*Book, 0, len(books))
	for _, rb := range books {
		out = append(out, &Book{b: rb, r: b.r})
	}
	return out, nil
}

type Author struct {
	a      model.Author
	loaded bool
	r      *Resolver
	mu     sync.Mutex
	count  int
}

func (a *Author) ID() graphql.ID { return gid(a.a.ID) }
func (a *Author) Name() string   { return a.a.Name }
func (a *Author) Slug() string   { return a.a.Slug }

func (a *Author) BookCount(ctx context.Context) (int32, error) {
	if a.loaded {
		return int32(a.a.BookCount), nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.count == 0 {
		full, err := a.r.svc.Catalog.Author(ctx, a.a.ID)
		if err != nil {
			return 0, err
		}
		a.count = full.BookCount
	}
	return int32(a.count), nil
}

type ListArgs struct {
	Page     *int32
	PageSize *int32
	Sort     *string
}

func (a *Author) Books(ctx context.Context, args ListArgs) (*BookPage, error) {
	return a.r.bookPage(ctx, model.BookFilter{AuthorID: a.a.ID, Page: optInt(args.Page), PageSize: optInt(args.PageSize), Sort: optString(args.Sort)})
}

type Category struct {
	c model.Category
	r *Resolver
}

func (c *Category) ID() graphql.ID      { return gid(c.c.ID) }
func (c *Category) Name() string        { return c.c.Name }
func (c *Category) Slug() string        { return c.c.Slug }
func (c *Category) Description() string { return c.c.Description }
func (c *Category) BookCount() int32    { return int32(c.c.BookCount) }

func (c *Category) Books(ctx context.Context, args ListArgs) (*BookPage, error) {
	return c.r.bookPage(ctx, model.BookFilter{CategoryID: c.c.ID, Page: optInt(args.Page), PageSize: optInt(args.PageSize), Sort: optString(args.Sort)})
}

type Review struct {
	rv model.Review
}

func (r *Review) ID() graphql.ID    { return gid(r.rv.ID) }
func (r *Review) Rating() int32     { return int32(r.rv.Rating) }
func (r *Review) Comment() string   { return r.rv.Comment }
func (r *Review) UserName() string  { return r.rv.UserName }
func (r *Review) CreatedAt() string { return r.rv.CreatedAt.Format(time.RFC3339) }

type ReviewSummary struct {
	s model.ReviewSummary
}

func (s *ReviewSummary) Average() float64 { return s.s.Average }
func (s *ReviewSummary) Count() int32     { return int32(s.s.Count) }

func (s *ReviewSummary) Distribution() []int32 {
	out := make([]int32, len(s.s.Distribution))
	for i, n := range s.s.Distribution {
		out[i] = int32(n)
	}
	return out
}

type ReviewPage struct {
	Items    []*Review
	PageInfo PageInfo
	Summary  *ReviewSummary
}

type User struct {
	u model.User
}

func (u *User) ID() graphql.ID   { return gid(u.u.ID) }
func (u *User) FullName() string { return u.u.FullName }
func (u *User) Email() string    { return u.u.Email }
func (u *User) Phone() string    { return u.u.Phone }
func (u *User) Address() string  { return u.u.Address }
func (u *User) Role() string     { return u.u.Role }

type AuthPayload struct {
	Token     string
	ExpiresAt string
	User      *User
}

type Cart struct {
	c model.Cart
	r *Resolver
}

func (c *Cart) Subtotal() int32    { return int32(c.c.Subtotal) }
func (c *Cart) ShippingFee() int32 { return int32(c.c.ShippingFee) }
func (c *Cart) Total() int32       { return int32(c.c.Total) }

func (c *Cart) Items(ctx context.Context) ([]*CartItem, error) {
	out := make([]*CartItem, 0, len(c.c.Items))
	for _, it := range c.c.Items {
		b, err := c.r.svc.Catalog.GetBook(ctx, it.BookID)
		if err != nil {
			return nil, err
		}
		out = append(out, &CartItem{book: &Book{b: b, r: c.r}, it: it})
	}
	return out, nil
}

type CartItem struct {
	book *Book
	it   model.CartItem
}

func (c *CartItem) Book() *Book      { return c.book }
func (c *CartItem) Quantity() int32  { return int32(c.it.Quantity) }
func (c *CartItem) LineTotal() int32 { return int32(c.it.Quantity * c.it.Price) }

type Order struct {
	o     model.Order
	r     *Resolver
	mu    sync.Mutex
	items []model.OrderItem
}

func (o *Order) ID() graphql.ID          { return gid(o.o.ID) }
func (o *Order) Code() string            { return o.o.Code }
func (o *Order) Status() string          { return o.o.Status }
func (o *Order) StatusLabel() string     { return service.StatusLabels[o.o.Status] }
func (o *Order) PaymentMethod() string   { return o.o.PaymentMethod }
func (o *Order) PaymentStatus() string   { return o.o.PaymentStatus }
func (o *Order) ShippingName() string    { return o.o.ShippingName }
func (o *Order) ShippingPhone() string   { return o.o.ShippingPhone }
func (o *Order) ShippingAddress() string { return o.o.ShippingAddress }
func (o *Order) Subtotal() int32         { return int32(o.o.Subtotal) }
func (o *Order) ShippingFee() int32      { return int32(o.o.ShippingFee) }
func (o *Order) Total() int32            { return int32(o.o.Total) }
func (o *Order) Note() string            { return o.o.Note }
func (o *Order) CreatedAt() string       { return o.o.CreatedAt.Format(time.RFC3339) }

func (o *Order) Items(ctx context.Context) ([]*OrderItem, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.items == nil {
		o.items = o.o.Items
	}
	if o.items == nil {
		full, err := o.r.svc.Orders.Get(ctx, service.Identity{Role: model.RoleAdmin}, o.o.ID)
		if err != nil {
			return nil, err
		}
		o.items = full.Items
	}
	out := make([]*OrderItem, 0, len(o.items))
	for _, it := range o.items {
		out = append(out, &OrderItem{it: it})
	}
	return out, nil
}

type OrderItem struct {
	it model.OrderItem
}

func (i *OrderItem) BookID() graphql.ID { return gid(i.it.BookID) }
func (i *OrderItem) Title() string      { return i.it.Title }
func (i *OrderItem) CoverUrl() string   { return i.it.CoverURL }
func (i *OrderItem) UnitPrice() int32   { return int32(i.it.UnitPrice) }
func (i *OrderItem) Quantity() int32    { return int32(i.it.Quantity) }
func (i *OrderItem) LineTotal() int32   { return int32(i.it.LineTotal) }

type Dashboard struct {
	d service.Dashboard
}

func (d *Dashboard) Overview() *Overview { return &Overview{o: d.d.Overview} }

func (d *Dashboard) Monthly() []*MonthlyRevenue {
	out := make([]*MonthlyRevenue, 0, len(d.d.Monthly))
	for _, m := range d.d.Monthly {
		out = append(out, &MonthlyRevenue{m: m})
	}
	return out
}

func (d *Dashboard) TopBooks() []*TopBook {
	out := make([]*TopBook, 0, len(d.d.TopBooks))
	for _, t := range d.d.TopBooks {
		out = append(out, &TopBook{t: t})
	}
	return out
}

type Overview struct {
	o model.Overview
}

func (o *Overview) Revenue() float64     { return float64(o.o.Revenue) }
func (o *Overview) Orders() int32        { return int32(o.o.Orders) }
func (o *Overview) PendingOrders() int32 { return int32(o.o.PendingOrders) }
func (o *Overview) Customers() int32     { return int32(o.o.Customers) }
func (o *Overview) Books() int32         { return int32(o.o.Books) }
func (o *Overview) OutOfStock() int32    { return int32(o.o.OutOfStock) }

type MonthlyRevenue struct {
	m model.MonthlyRevenue
}

func (m *MonthlyRevenue) Month() string    { return m.m.Month }
func (m *MonthlyRevenue) Revenue() float64 { return float64(m.m.Revenue) }
func (m *MonthlyRevenue) Orders() int32    { return int32(m.m.Orders) }

type TopBook struct {
	t model.TopBook
}

func (t *TopBook) BookID() graphql.ID { return gid(t.t.BookID) }
func (t *TopBook) Title() string      { return t.t.Title }
func (t *TopBook) Sold() int32        { return int32(t.t.Sold) }
func (t *TopBook) Revenue() float64   { return float64(t.t.Revenue) }
