package memstore

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"sachviet/internal/model"
)

type Store struct {
	mu         sync.Mutex
	Books      map[int64]model.Book
	Categories map[int64]model.Category
	Users      map[int64]model.UserWithPassword
	Reviews    map[int64]model.Review
	Carts      map[int64]map[int64]int
	Orders     map[int64]model.Order
	nextID     int64
	Now        time.Time
}

func New() *Store {
	s := &Store{
		Books:      map[int64]model.Book{},
		Categories: map[int64]model.Category{},
		Users:      map[int64]model.UserWithPassword{},
		Reviews:    map[int64]model.Review{},
		Carts:      map[int64]map[int64]int{},
		Orders:     map[int64]model.Order{},
		nextID:     1000,
		Now:        time.Date(2026, 12, 5, 9, 0, 0, 0, time.UTC),
	}
	s.Categories[1] = model.Category{ID: 1, Name: "Giả tưởng", Slug: "gia-tuong", Description: "Thế giới phép thuật"}
	s.Categories[2] = model.Category{ID: 2, Name: "Trinh thám", Slug: "trinh-tham", Description: "Phá án"}
	year := 1997
	s.Books[1] = model.Book{ID: 1, Title: "Harry Potter và Hòn đá Phù thủy", Slug: "harry-potter-1", Price: 150000, Stock: 10, PublicationYear: &year,
		AverageRating: 4.44, RatingsCount: 100, Authors: []model.AuthorRef{{ID: 1, Name: "J.K. Rowling", Slug: "jk-rowling"}},
		Categories: []model.CategoryRef{{ID: 1, Name: "Giả tưởng", Slug: "gia-tuong"}}}
	s.Books[2] = model.Book{ID: 2, Title: "Sherlock Holmes toàn tập", Slug: "sherlock-holmes-2", Price: 320000, Stock: 2,
		AverageRating: 4.5, RatingsCount: 80, Authors: []model.AuthorRef{{ID: 2, Name: "Arthur Conan Doyle", Slug: "arthur-conan-doyle"}},
		Categories: []model.CategoryRef{{ID: 2, Name: "Trinh thám", Slug: "trinh-tham"}}}
	s.Books[3] = model.Book{ID: 3, Title: "Án mạng trên chuyến tàu tốc hành", Slug: "an-mang-3", Price: 98000, Stock: 0,
		AverageRating: 4.2, RatingsCount: 50, Authors: []model.AuthorRef{{ID: 3, Name: "Agatha Christie", Slug: "agatha-christie"}},
		Categories: []model.CategoryRef{{ID: 2, Name: "Trinh thám", Slug: "trinh-tham"}}}
	return s
}

func (s *Store) id() int64 {
	s.nextID++
	return s.nextID
}

func (s *Store) AddUser(u model.UserWithPassword) model.User {
	s.mu.Lock()
	defer s.mu.Unlock()
	if u.ID == 0 {
		u.ID = s.id()
	}
	s.Users[u.ID] = u
	return u.User
}

func (s *Store) Ping(context.Context) error { return nil }

func (s *Store) ListBooks(_ context.Context, f model.BookFilter) ([]model.Book, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []model.Book
	for _, b := range s.Books {
		if f.Query != "" && !strings.Contains(strings.ToLower(b.Title), strings.ToLower(f.Query)) {
			continue
		}
		if f.CategoryID > 0 && !hasCategory(b, f.CategoryID) {
			continue
		}
		if f.InStock && b.Stock == 0 {
			continue
		}
		if f.MaxPrice > 0 && b.Price > f.MaxPrice {
			continue
		}
		if b.Price < f.MinPrice {
			continue
		}
		out = append(out, b)
	}
	sort.Slice(out, func(i, j int) bool {
		if f.Sort == model.SortPriceAsc {
			return out[i].Price < out[j].Price
		}
		return out[i].ID < out[j].ID
	})
	total := len(out)
	start := (f.Page - 1) * f.PageSize
	if start > total {
		start = total
	}
	end := min(start+f.PageSize, total)
	return out[start:end], total, nil
}

func hasCategory(b model.Book, id int64) bool {
	for _, c := range b.Categories {
		if c.ID == id {
			return true
		}
	}
	return false
}

func (s *Store) GetBook(_ context.Context, id int64) (model.Book, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.Books[id]
	if !ok {
		return b, model.ErrNotFound
	}
	return b, nil
}

func (s *Store) GetBooksByIDs(ctx context.Context, ids []int64) ([]model.Book, error) {
	var out []model.Book
	for _, id := range ids {
		if b, err := s.GetBook(ctx, id); err == nil {
			out = append(out, b)
		}
	}
	return out, nil
}

func (s *Store) RelatedBooks(_ context.Context, id int64, limit int) ([]model.Book, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	src, ok := s.Books[id]
	if !ok {
		return nil, nil
	}
	var out []model.Book
	for _, b := range s.Books {
		if b.ID != id && len(src.Categories) > 0 && hasCategory(b, src.Categories[0].ID) {
			out = append(out, b)
		}
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (s *Store) CreateBook(_ context.Context, in model.BookInput) (model.Book, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b := model.Book{ID: s.id(), Title: in.Title, Price: in.Price, Stock: in.Stock, Language: in.Language}
	for i, n := range in.AuthorNames {
		b.Authors = append(b.Authors, model.AuthorRef{ID: int64(100 + i), Name: n})
	}
	for _, c := range in.CategoryIDs {
		cat, ok := s.Categories[c]
		if !ok {
			v := model.NewValidationError()
			v.Add("categoryIds", "thể loại không tồn tại")
			return model.Book{}, v
		}
		b.Categories = append(b.Categories, model.CategoryRef{ID: cat.ID, Name: cat.Name, Slug: cat.Slug})
	}
	s.Books[b.ID] = b
	return b, nil
}

func (s *Store) UpdateBook(ctx context.Context, id int64, in model.BookInput) (model.Book, error) {
	s.mu.Lock()
	b, ok := s.Books[id]
	if !ok {
		s.mu.Unlock()
		return b, model.ErrNotFound
	}
	b.Title, b.Price, b.Stock = in.Title, in.Price, in.Stock
	s.Books[id] = b
	s.mu.Unlock()
	return s.GetBook(ctx, id)
}

func (s *Store) DeleteBook(_ context.Context, id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.Books[id]; !ok {
		return model.ErrNotFound
	}
	delete(s.Books, id)
	return nil
}

func (s *Store) ListCategories(context.Context) ([]model.Category, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []model.Category
	for _, c := range s.Categories {
		c.BookCount = 0
		for _, b := range s.Books {
			if hasCategory(b, c.ID) {
				c.BookCount++
			}
		}
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (s *Store) CreateCategory(_ context.Context, name, description string) (model.Category, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range s.Categories {
		if c.Name == name {
			v := model.NewValidationError()
			v.Add("name", "tên thể loại đã tồn tại")
			return model.Category{}, v
		}
	}
	c := model.Category{ID: s.id(), Name: name, Description: description}
	s.Categories[c.ID] = c
	return c, nil
}

func (s *Store) UpdateCategory(_ context.Context, id int64, name, description string) (model.Category, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.Categories[id]
	if !ok {
		return c, model.ErrNotFound
	}
	c.Name, c.Description = name, description
	s.Categories[id] = c
	return c, nil
}

func (s *Store) DeleteCategory(_ context.Context, id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.Categories[id]; !ok {
		return model.ErrNotFound
	}
	delete(s.Categories, id)
	return nil
}

func (s *Store) ListAuthors(_ context.Context, query string, page, size int) ([]model.Author, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	seen := map[int64]*model.Author{}
	for _, b := range s.Books {
		for _, a := range b.Authors {
			if query != "" && !strings.Contains(strings.ToLower(a.Name), strings.ToLower(query)) {
				continue
			}
			if seen[a.ID] == nil {
				seen[a.ID] = &model.Author{ID: a.ID, Name: a.Name, Slug: a.Slug}
			}
			seen[a.ID].BookCount++
		}
	}
	var out []model.Author
	for _, a := range seen {
		out = append(out, *a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, len(out), nil
}

func (s *Store) GetAuthor(ctx context.Context, id int64) (model.Author, error) {
	all, _, _ := s.ListAuthors(ctx, "", 1, 1000)
	for _, a := range all {
		if a.ID == id {
			return a, nil
		}
	}
	return model.Author{}, model.ErrNotFound
}

func (s *Store) CreateUser(_ context.Context, u model.UserWithPassword) (model.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, existing := range s.Users {
		if existing.Email == u.Email {
			return model.User{}, model.ErrConflict
		}
	}
	u.ID = s.id()
	u.CreatedAt = s.Now
	s.Users[u.ID] = u
	return u.User, nil
}

func (s *Store) GetUserByEmail(_ context.Context, email string) (model.UserWithPassword, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, u := range s.Users {
		if u.Email == email {
			return u, nil
		}
	}
	return model.UserWithPassword{}, model.ErrNotFound
}

func (s *Store) GetUser(_ context.Context, id int64) (model.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.Users[id]
	if !ok {
		return model.User{}, model.ErrNotFound
	}
	return u.User, nil
}

func (s *Store) UpdateProfile(_ context.Context, id int64, fullName, phone, address string) (model.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.Users[id]
	if !ok {
		return model.User{}, model.ErrNotFound
	}
	u.FullName, u.Phone, u.Address = fullName, phone, address
	s.Users[id] = u
	return u.User, nil
}

func (s *Store) ListUsers(_ context.Context, query string, page, size int) ([]model.User, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []model.User
	for _, u := range s.Users {
		out = append(out, u.User)
	}
	return out, len(out), nil
}

func (s *Store) ListReviews(_ context.Context, bookID int64, page, size int) ([]model.Review, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []model.Review
	for _, r := range s.Reviews {
		if r.BookID == bookID {
			out = append(out, r)
		}
	}
	return out, len(out), nil
}

func (s *Store) ReviewSummary(ctx context.Context, bookID int64) (model.ReviewSummary, error) {
	items, _, _ := s.ListReviews(ctx, bookID, 1, 1000)
	var sum model.ReviewSummary
	stars := 0
	for _, r := range items {
		sum.Distribution[r.Rating-1]++
		sum.Count++
		stars += r.Rating
	}
	if sum.Count > 0 {
		sum.Average = float64(stars) / float64(sum.Count)
	}
	return sum, nil
}

func (s *Store) UpsertReview(_ context.Context, r model.Review) (model.Review, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.Books[r.BookID]; !ok {
		return r, model.ErrNotFound
	}
	for id, existing := range s.Reviews {
		if existing.BookID == r.BookID && existing.UserID == r.UserID {
			r.ID = id
		}
	}
	if r.ID == 0 {
		r.ID = s.id()
	}
	r.UserName = s.Users[r.UserID].FullName
	r.CreatedAt = s.Now
	s.Reviews[r.ID] = r
	return r, nil
}

func (s *Store) DeleteReview(_ context.Context, id, userID int64, isAdmin bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.Reviews[id]
	if !ok || (!isAdmin && r.UserID != userID) {
		return model.ErrNotFound
	}
	delete(s.Reviews, id)
	return nil
}

func (s *Store) CartItems(_ context.Context, userID int64) ([]model.CartItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []model.CartItem
	for bookID, qty := range s.Carts[userID] {
		b := s.Books[bookID]
		out = append(out, model.CartItem{BookID: b.ID, Title: b.Title, Price: b.Price, Stock: b.Stock, Quantity: qty})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].BookID < out[j].BookID })
	return out, nil
}

func (s *Store) SetCartItem(_ context.Context, userID, bookID int64, quantity int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.Books[bookID]; !ok {
		return model.ErrNotFound
	}
	if s.Carts[userID] == nil {
		s.Carts[userID] = map[int64]int{}
	}
	s.Carts[userID][bookID] = quantity
	return nil
}

func (s *Store) RemoveCartItem(_ context.Context, userID, bookID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.Carts[userID], bookID)
	return nil
}

func (s *Store) ClearCart(_ context.Context, userID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.Carts, userID)
	return nil
}

func (s *Store) CreateOrder(_ context.Context, in model.NewOrder, shippingFee func(int) int) (model.Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	subtotal := 0
	v := model.NewValidationError()
	for i, l := range in.Lines {
		b, ok := s.Books[l.BookID]
		if !ok {
			v.Add(fmt.Sprintf("items[%d]", i), "sách không tồn tại")
			continue
		}
		if b.Stock < l.Quantity {
			v.Add(fmt.Sprintf("items[%d]", i), fmt.Sprintf("“%s” chỉ còn %d cuốn", b.Title, b.Stock))
			continue
		}
		subtotal += b.Price * l.Quantity
	}
	if err := v.OrNil(); err != nil {
		return model.Order{}, err
	}
	o := model.Order{
		ID: s.id(), UserID: in.UserID, Status: model.OrderPending, PaymentMethod: in.PaymentMethod, PaymentStatus: "unpaid",
		ShippingName: in.ShippingName, ShippingPhone: in.ShippingPhone, ShippingAddress: in.ShippingAddress, Note: in.Note,
		Subtotal: subtotal, ShippingFee: shippingFee(subtotal), CreatedAt: s.Now, UpdatedAt: s.Now,
	}
	o.Code = fmt.Sprintf("SV261205%04d", o.ID)
	o.Total = o.Subtotal + o.ShippingFee
	for _, l := range in.Lines {
		b := s.Books[l.BookID]
		b.Stock -= l.Quantity
		b.SoldCount += l.Quantity
		s.Books[b.ID] = b
		o.Items = append(o.Items, model.OrderItem{BookID: b.ID, Title: b.Title, UnitPrice: b.Price, Quantity: l.Quantity, LineTotal: b.Price * l.Quantity})
		o.ItemCount += l.Quantity
		delete(s.Carts[in.UserID], b.ID)
	}
	s.Orders[o.ID] = o
	return o, nil
}

func (s *Store) GetOrder(_ context.Context, id int64) (model.Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	o, ok := s.Orders[id]
	if !ok {
		return o, model.ErrNotFound
	}
	return o, nil
}

func (s *Store) ListOrders(_ context.Context, f model.OrderFilter) ([]model.Order, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []model.Order{}
	for _, o := range s.Orders {
		if f.UserID > 0 && o.UserID != f.UserID {
			continue
		}
		if f.Status != "" && o.Status != f.Status {
			continue
		}
		out = append(out, o)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	return out, len(out), nil
}

func (s *Store) UpdateOrderStatus(_ context.Context, id int64, next string, allowed func(from, to string) bool) (model.Order, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	o, ok := s.Orders[id]
	if !ok {
		return o, "", model.ErrNotFound
	}
	prev := o.Status
	if !allowed(prev, next) {
		return model.Order{}, prev, model.ErrInvalidStatus
	}
	o.Status = next
	if next == model.OrderDelivered {
		o.PaymentStatus = "paid"
	}
	if next == model.OrderCancelled {
		for _, it := range o.Items {
			b := s.Books[it.BookID]
			b.Stock += it.Quantity
			b.SoldCount -= it.Quantity
			s.Books[b.ID] = b
		}
	}
	s.Orders[id] = o
	return o, prev, nil
}

func (s *Store) Overview(context.Context) (model.Overview, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	o := model.Overview{Orders: len(s.Orders), Books: len(s.Books)}
	for _, ord := range s.Orders {
		if ord.Status == model.OrderDelivered {
			o.Revenue += int64(ord.Total)
		}
		if ord.Status == model.OrderPending {
			o.PendingOrders++
		}
	}
	for _, b := range s.Books {
		if b.Stock == 0 {
			o.OutOfStock++
		}
	}
	for _, u := range s.Users {
		if u.Role == model.RoleCustomer {
			o.Customers++
		}
	}
	return o, nil
}

func (s *Store) MonthlyRevenue(context.Context, int) ([]model.MonthlyRevenue, error) {
	return []model.MonthlyRevenue{{Month: "2026-12", Revenue: 0, Orders: len(s.Orders)}}, nil
}

func (s *Store) TopBooks(context.Context, int) ([]model.TopBook, error) {
	return []model.TopBook{}, nil
}
