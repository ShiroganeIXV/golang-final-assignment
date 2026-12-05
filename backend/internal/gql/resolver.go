package gql

import (
	"context"
	_ "embed"
	"strconv"
	"time"

	graphql "github.com/graph-gophers/graphql-go"

	"sachviet/internal/model"
	"sachviet/internal/service"
)

//go:embed schema.graphql
var SchemaSource string

type ctxKey struct{}

func WithIdentity(ctx context.Context, who service.Identity) context.Context {
	return context.WithValue(ctx, ctxKey{}, who)
}

func identityFrom(ctx context.Context) (service.Identity, error) {
	who, ok := ctx.Value(ctxKey{}).(service.Identity)
	if !ok || who.UserID == 0 {
		return service.Identity{}, model.ErrUnauthorized
	}
	return who, nil
}

func adminFrom(ctx context.Context) (service.Identity, error) {
	who, err := identityFrom(ctx)
	if err != nil {
		return who, err
	}
	if !who.IsAdmin() {
		return who, model.ErrForbidden
	}
	return who, nil
}

type Resolver struct {
	svc *service.Services
}

func NewSchema(svc *service.Services) (*graphql.Schema, error) {
	return graphql.ParseSchema(SchemaSource, &Resolver{svc: svc}, graphql.UseFieldResolvers(), graphql.MaxDepth(15))
}

func parseID(id graphql.ID) (int64, error) {
	n, err := strconv.ParseInt(string(id), 10, 64)
	if err != nil || n <= 0 {
		v := model.NewValidationError()
		v.Add("id", "mã không hợp lệ")
		return 0, v
	}
	return n, nil
}

func optID(id *graphql.ID) int64 {
	if id == nil {
		return 0
	}
	n, _ := strconv.ParseInt(string(*id), 10, 64)
	return n
}

func optInt(v *int32) int {
	if v == nil {
		return 0
	}
	return int(*v)
}

func optString(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

func gid(n int64) graphql.ID {
	return graphql.ID(strconv.FormatInt(n, 10))
}

type PageInfo struct {
	Total      int32
	Page       int32
	PageSize   int32
	TotalPages int32
}

func pageInfo[T any](p model.Page[T]) PageInfo {
	return PageInfo{Total: int32(p.Total), Page: int32(p.Page), PageSize: int32(p.PageSize), TotalPages: int32(p.TotalPages)}
}

type BooksArgs struct {
	Query      *string
	CategoryID *graphql.ID
	AuthorID   *graphql.ID
	MinPrice   *int32
	MaxPrice   *int32
	MinRating  *float64
	InStock    *bool
	Sort       *string
	Page       *int32
	PageSize   *int32
}

func (r *Resolver) Books(ctx context.Context, a BooksArgs) (*BookPage, error) {
	f := model.BookFilter{
		Query:      optString(a.Query),
		CategoryID: optID(a.CategoryID),
		AuthorID:   optID(a.AuthorID),
		MinPrice:   optInt(a.MinPrice),
		MaxPrice:   optInt(a.MaxPrice),
		Sort:       optString(a.Sort),
		Page:       optInt(a.Page),
		PageSize:   optInt(a.PageSize),
	}
	if a.MinRating != nil {
		f.MinRating = *a.MinRating
	}
	if a.InStock != nil {
		f.InStock = *a.InStock
	}
	return r.bookPage(ctx, f)
}

func (r *Resolver) bookPage(ctx context.Context, f model.BookFilter) (*BookPage, error) {
	p, err := r.svc.Catalog.ListBooks(ctx, f)
	if err != nil {
		return nil, err
	}
	out := &BookPage{PageInfo: pageInfo(p)}
	for _, b := range p.Items {
		out.Items = append(out.Items, &Book{b: b, r: r})
	}
	return out, nil
}

func (r *Resolver) Book(ctx context.Context, a struct{ ID graphql.ID }) (*Book, error) {
	id, err := parseID(a.ID)
	if err != nil {
		return nil, err
	}
	b, err := r.svc.Catalog.GetBook(ctx, id)
	if err == model.ErrNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &Book{b: b, r: r}, nil
}

func (r *Resolver) Categories(ctx context.Context) ([]*Category, error) {
	cats, err := r.svc.Catalog.Categories(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*Category, 0, len(cats))
	for _, c := range cats {
		out = append(out, &Category{c: c, r: r})
	}
	return out, nil
}

type AuthorsArgs struct {
	Query    *string
	Page     *int32
	PageSize *int32
}

func (r *Resolver) Authors(ctx context.Context, a AuthorsArgs) (*AuthorPage, error) {
	p, err := r.svc.Catalog.Authors(ctx, optString(a.Query), optInt(a.Page), optInt(a.PageSize))
	if err != nil {
		return nil, err
	}
	out := &AuthorPage{PageInfo: pageInfo(p)}
	for _, au := range p.Items {
		out.Items = append(out.Items, &Author{a: au, loaded: true, r: r})
	}
	return out, nil
}

func (r *Resolver) Author(ctx context.Context, a struct{ ID graphql.ID }) (*Author, error) {
	id, err := parseID(a.ID)
	if err != nil {
		return nil, err
	}
	au, err := r.svc.Catalog.Author(ctx, id)
	if err == model.ErrNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &Author{a: au, loaded: true, r: r}, nil
}

func (r *Resolver) Me(ctx context.Context) (*User, error) {
	who, err := identityFrom(ctx)
	if err != nil {
		return nil, nil
	}
	u, err := r.svc.Auth.Me(ctx, who.UserID)
	if err != nil {
		return nil, err
	}
	return &User{u: u}, nil
}

func (r *Resolver) Cart(ctx context.Context) (*Cart, error) {
	who, err := identityFrom(ctx)
	if err != nil {
		return nil, err
	}
	c, err := r.svc.Cart.Get(ctx, who.UserID)
	if err != nil {
		return nil, err
	}
	return &Cart{c: c, r: r}, nil
}

type OrdersArgs struct {
	Status   *string
	Page     *int32
	PageSize *int32
}

func (r *Resolver) MyOrders(ctx context.Context, a OrdersArgs) (*OrderPage, error) {
	who, err := identityFrom(ctx)
	if err != nil {
		return nil, err
	}
	p, err := r.svc.Orders.List(ctx, service.Identity{UserID: who.UserID, Role: model.RoleCustomer}, model.OrderFilter{
		Status: optString(a.Status), Page: optInt(a.Page), PageSize: optInt(a.PageSize),
	})
	if err != nil {
		return nil, err
	}
	out := &OrderPage{PageInfo: pageInfo(p)}
	for _, o := range p.Items {
		out.Items = append(out.Items, &Order{o: o, r: r})
	}
	return out, nil
}

func (r *Resolver) Order(ctx context.Context, a struct{ ID graphql.ID }) (*Order, error) {
	who, err := identityFrom(ctx)
	if err != nil {
		return nil, err
	}
	id, err := parseID(a.ID)
	if err != nil {
		return nil, err
	}
	o, err := r.svc.Orders.Get(ctx, who, id)
	if err == model.ErrNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &Order{o: o, r: r}, nil
}

func (r *Resolver) Dashboard(ctx context.Context) (*Dashboard, error) {
	if _, err := adminFrom(ctx); err != nil {
		return nil, err
	}
	d, err := r.svc.Admin.Dashboard(ctx)
	if err != nil {
		return nil, err
	}
	return &Dashboard{d: d}, nil
}

func (r *Resolver) Login(ctx context.Context, a struct{ Email, Password string }) (*AuthPayload, error) {
	res, err := r.svc.Auth.Login(ctx, service.LoginInput{Email: a.Email, Password: a.Password})
	if err != nil {
		return nil, err
	}
	return &AuthPayload{Token: res.Token, ExpiresAt: res.ExpiresAt.Format(time.RFC3339), User: &User{u: res.User}}, nil
}

func (r *Resolver) AddToCart(ctx context.Context, a struct {
	BookID   graphql.ID
	Quantity *int32
}) (*Cart, error) {
	who, err := identityFrom(ctx)
	if err != nil {
		return nil, err
	}
	id, err := parseID(a.BookID)
	if err != nil {
		return nil, err
	}
	qty := optInt(a.Quantity)
	if qty == 0 {
		qty = 1
	}
	c, err := r.svc.Cart.Add(ctx, who.UserID, id, qty)
	if err != nil {
		return nil, err
	}
	return &Cart{c: c, r: r}, nil
}

func (r *Resolver) RemoveFromCart(ctx context.Context, a struct{ BookID graphql.ID }) (*Cart, error) {
	who, err := identityFrom(ctx)
	if err != nil {
		return nil, err
	}
	id, err := parseID(a.BookID)
	if err != nil {
		return nil, err
	}
	c, err := r.svc.Cart.Remove(ctx, who.UserID, id)
	if err != nil {
		return nil, err
	}
	return &Cart{c: c, r: r}, nil
}

type OrderLineInput struct {
	BookID   graphql.ID
	Quantity int32
}

type PlaceOrderInput struct {
	Items           []OrderLineInput
	ShippingName    string
	ShippingPhone   string
	ShippingAddress string
	PaymentMethod   *string
	Note            *string
}

func (r *Resolver) PlaceOrder(ctx context.Context, a struct{ Input PlaceOrderInput }) (*Order, error) {
	who, err := identityFrom(ctx)
	if err != nil {
		return nil, err
	}
	in := model.PlaceOrderInput{
		ShippingName:    a.Input.ShippingName,
		ShippingPhone:   a.Input.ShippingPhone,
		ShippingAddress: a.Input.ShippingAddress,
		PaymentMethod:   optString(a.Input.PaymentMethod),
		Note:            optString(a.Input.Note),
	}
	for _, l := range a.Input.Items {
		id, err := parseID(l.BookID)
		if err != nil {
			return nil, err
		}
		in.Items = append(in.Items, model.OrderLine{BookID: id, Quantity: int(l.Quantity)})
	}
	o, err := r.svc.Orders.Place(ctx, who.UserID, in)
	if err != nil {
		return nil, err
	}
	return &Order{o: o, r: r}, nil
}

func (r *Resolver) CancelOrder(ctx context.Context, a struct{ ID graphql.ID }) (*Order, error) {
	who, err := identityFrom(ctx)
	if err != nil {
		return nil, err
	}
	id, err := parseID(a.ID)
	if err != nil {
		return nil, err
	}
	o, err := r.svc.Orders.UpdateStatus(ctx, service.Identity{UserID: who.UserID, Role: model.RoleCustomer}, id, model.OrderCancelled)
	if err != nil {
		return nil, err
	}
	return &Order{o: o, r: r}, nil
}

func (r *Resolver) WriteReview(ctx context.Context, a struct {
	BookID  graphql.ID
	Rating  int32
	Comment string
}) (*Review, error) {
	who, err := identityFrom(ctx)
	if err != nil {
		return nil, err
	}
	id, err := parseID(a.BookID)
	if err != nil {
		return nil, err
	}
	rv, err := r.svc.Reviews.Write(ctx, who.UserID, id, service.ReviewInput{Rating: int(a.Rating), Comment: a.Comment})
	if err != nil {
		return nil, err
	}
	return &Review{rv: rv}, nil
}

func (r *Resolver) UpdateOrderStatus(ctx context.Context, a struct {
	ID     graphql.ID
	Status string
}) (*Order, error) {
	who, err := adminFrom(ctx)
	if err != nil {
		return nil, err
	}
	id, err := parseID(a.ID)
	if err != nil {
		return nil, err
	}
	o, err := r.svc.Orders.UpdateStatus(ctx, who, id, a.Status)
	if err != nil {
		return nil, err
	}
	return &Order{o: o, r: r}, nil
}
