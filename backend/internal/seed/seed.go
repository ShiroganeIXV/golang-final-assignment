package seed

import (
	"context"
	"encoding/csv"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"sachviet/internal/textutil"
)

type Options struct {
	DataDir        string
	Customers      int
	Orders         int
	Reviews        int
	CartUsers      int
	AdminPassword  string
	CustomerPasswd string
	Now            time.Time
	Log            func(format string, args ...any)
}

type Summary map[string]int64

type bookRow struct {
	id         int64
	title      string
	price      int
	stock      int
	avgRating  float64
	ratings    int
	categories []int64
}

type userRow struct {
	id        int64
	name      string
	phone     string
	address   string
	createdAt time.Time
}

type generator struct {
	opt        Options
	rng        *rand.Rand
	books      []bookRow
	bookWeight []float64
	users      []userRow
}

func Run(ctx context.Context, pool *pgxpool.Pool, opt Options) (Summary, error) {
	if opt.Log == nil {
		opt.Log = func(string, ...any) {}
	}
	g := &generator{opt: opt, rng: rand.New(rand.NewPCG(20261204, 512))}
	steps := []struct {
		name string
		fn   func(context.Context, *pgxpool.Pool) error
	}{
		{"xóa dữ liệu cũ", g.reset},
		{"thể loại", g.seedCategories},
		{"tác giả và sách", g.seedBooks},
		{"người dùng", g.seedUsers},
		{"đánh giá", g.seedReviews},
		{"đơn hàng", g.seedOrders},
		{"giỏ hàng", g.seedCarts},
		{"cập nhật thống kê", g.finalize},
	}
	for _, s := range steps {
		start := time.Now()
		if err := s.fn(ctx, pool); err != nil {
			return nil, fmt.Errorf("%s: %w", s.name, err)
		}
		opt.Log("Xong bước %s (%s)", s.name, time.Since(start).Round(time.Millisecond))
	}
	return Count(ctx, pool)
}

func Count(ctx context.Context, pool *pgxpool.Pool) (Summary, error) {
	out := Summary{}
	for _, t := range []string{"users", "authors", "categories", "books", "book_authors", "book_categories", "reviews", "orders", "order_items", "cart_items"} {
		var n int64
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM "+t).Scan(&n); err != nil {
			return nil, err
		}
		out[t] = n
	}
	return out, nil
}

func (g *generator) reset(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `TRUNCATE order_items, orders, cart_items, reviews, book_categories, book_authors, books, authors, categories, users RESTART IDENTITY CASCADE`)
	return err
}

func readCSV(path string) ([]map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	records, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("%s rỗng", path)
	}
	header := records[0]
	rows := make([]map[string]string, 0, len(records)-1)
	for _, rec := range records[1:] {
		row := make(map[string]string, len(header))
		for i, h := range header {
			row[h] = rec[i]
		}
		rows = append(rows, row)
	}
	return rows, nil
}

var categoryIDs = map[string]int64{}
var categoryNames = map[int64]string{}

func (g *generator) seedCategories(ctx context.Context, pool *pgxpool.Pool) error {
	rows, err := readCSV(filepath.Join(g.opt.DataDir, "categories.csv"))
	if err != nil {
		return err
	}
	var data [][]any
	for i, r := range rows {
		id := int64(i + 1)
		categoryIDs[r["slug"]] = id
		categoryNames[id] = r["name"]
		data = append(data, []any{id, r["name"], r["slug"], r["description"], time.Date(2024, 5, 20, 9, 0, 0, 0, time.UTC)})
	}
	_, err = pool.CopyFrom(ctx, pgx.Identifier{"categories"}, []string{"id", "name", "slug", "description", "created_at"}, pgx.CopyFromRows(data))
	return err
}

func normalizeLanguage(code string) string {
	code = strings.ToLower(strings.TrimSpace(code))
	switch {
	case code == "" || strings.HasPrefix(code, "en"):
		return "en"
	case len(code) > 3:
		return code[:3]
	}
	return code
}

func volumesIn(title string) int {
	lower := strings.ToLower(title)
	if m := volumeRange.FindStringSubmatch(lower); m != nil {
		from, _ := strconv.Atoi(m[1])
		to, _ := strconv.Atoi(m[2])
		if to > from && to-from < 15 {
			return to - from + 1
		}
	}
	for _, kw := range []string{"box set", "boxed set", "boxset", "collection", "trilogy", "complete", "omnibus"} {
		if strings.Contains(lower, kw) {
			return 3
		}
	}
	return 1
}

var volumeRange = regexp.MustCompile(`#(\d+)\s*-\s*(\d+)`)

func (g *generator) price(title string, genres []string) int {
	base := 89000 + g.rng.IntN(32)*9000
	for _, s := range genres {
		switch s {
		case "thieu-nhi":
			base = 49000 + g.rng.IntN(18)*7000
		case "truyen-tranh":
			base = 65000 + g.rng.IntN(20)*8000
		case "kinh-doanh", "khoa-hoc", "lich-su":
			base += 40000
		}
	}
	if n := volumesIn(title); n > 1 {
		base = base * min(n, 7) * 85 / 100
	}
	return base / 1000 * 1000
}

func description(title, authors string, year string, genres []string, avg string, ratings int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "“%s” là tác phẩm của %s", title, strings.ReplaceAll(authors, "|", ", "))
	if year != "" {
		if y, err := strconv.Atoi(year); err == nil && y < 0 {
			fmt.Fprintf(&b, ", ra đời khoảng năm %d trước Công nguyên", -y)
		} else {
			fmt.Fprintf(&b, ", xuất bản lần đầu năm %s", year)
		}
	}
	b.WriteString(". ")
	if len(genres) > 0 {
		fmt.Fprintf(&b, "Sách thuộc thể loại %s. ", strings.ToLower(strings.Join(genres, ", ")))
	}
	fmt.Fprintf(&b, "Trên Goodreads, cuốn sách nhận được %s lượt đánh giá với điểm trung bình %s/5.", formatThousands(ratings), avg)
	return b.String()
}

func formatThousands(n int) string {
	s := strconv.Itoa(n)
	var parts []string
	for len(s) > 3 {
		parts = append([]string{s[len(s)-3:]}, parts...)
		s = s[:len(s)-3]
	}
	parts = append([]string{s}, parts...)
	return strings.Join(parts, ".")
}

func (g *generator) seedBooks(ctx context.Context, pool *pgxpool.Pool) error {
	rows, err := readCSV(filepath.Join(g.opt.DataDir, "books.csv"))
	if err != nil {
		return err
	}
	authorID := map[string]int64{}
	var authors, books, bookAuthors, bookCats [][]any
	usedAuthorSlug := map[string]bool{}
	for _, r := range rows {
		id, _ := strconv.ParseInt(r["source_id"], 10, 64)
		genreSlugs := strings.Split(r["genres"], "|")
		var cats []int64
		var genreNames []string
		for _, s := range genreSlugs {
			if cid, ok := categoryIDs[s]; ok {
				cats = append(cats, cid)
				genreNames = append(genreNames, categoryNames[cid])
			}
		}
		avg, _ := strconv.ParseFloat(r["average_rating"], 64)
		ratings, _ := strconv.Atoi(r["ratings_count"])
		var year any
		if y, err := strconv.Atoi(r["year"]); err == nil {
			year = int16(y)
		}
		var isbn any
		if r["isbn13"] != "" {
			isbn = r["isbn13"]
		}
		stock := 5 + g.rng.IntN(240)
		if g.rng.IntN(100) < 3 {
			stock = 0
		}
		price := g.price(r["title"], genreSlugs)
		created := time.Date(2024, 6, 1, 8, 0, 0, 0, time.UTC).Add(time.Duration(g.rng.IntN(540*24)) * time.Hour)
		slug := textutil.Slugify(r["title"])
		if slug == "" {
			slug = "sach"
		}
		slug = fmt.Sprintf("%s-%d", slug, id)
		books = append(books, []any{id, r["title"], r["original_title"], slug, isbn,
			description(r["title"], r["authors"], r["year"], genreNames, r["average_rating"], ratings),
			r["cover_url"], price, stock, year, normalizeLanguage(r["language"]), avg, ratings, created, created})
		g.books = append(g.books, bookRow{id: id, title: r["title"], price: price, stock: stock, avgRating: avg, ratings: ratings, categories: cats})
		for pos, name := range strings.Split(r["authors"], "|") {
			name = strings.TrimSpace(name)
			if name == "" {
				continue
			}
			aid, ok := authorID[name]
			if !ok {
				aid = int64(len(authorID) + 1)
				authorID[name] = aid
				aslug := textutil.Slugify(name)
				if aslug == "" || usedAuthorSlug[aslug] {
					aslug = fmt.Sprintf("%s-%d", aslug, aid)
				}
				usedAuthorSlug[aslug] = true
				authors = append(authors, []any{aid, name, aslug, created})
			}
			bookAuthors = append(bookAuthors, []any{id, aid, int16(pos + 1)})
		}
		for _, cid := range cats {
			bookCats = append(bookCats, []any{id, cid})
		}
	}
	bookAuthors = dedupePairs(bookAuthors)
	if _, err := pool.CopyFrom(ctx, pgx.Identifier{"authors"}, []string{"id", "name", "slug", "created_at"}, pgx.CopyFromRows(authors)); err != nil {
		return err
	}
	if _, err := pool.CopyFrom(ctx, pgx.Identifier{"books"}, []string{"id", "title", "original_title", "slug", "isbn13", "description", "cover_url", "price", "stock", "publication_year", "language", "average_rating", "ratings_count", "created_at", "updated_at"}, pgx.CopyFromRows(books)); err != nil {
		return err
	}
	if _, err := pool.CopyFrom(ctx, pgx.Identifier{"book_authors"}, []string{"book_id", "author_id", "position"}, pgx.CopyFromRows(bookAuthors)); err != nil {
		return err
	}
	_, err = pool.CopyFrom(ctx, pgx.Identifier{"book_categories"}, []string{"book_id", "category_id"}, pgx.CopyFromRows(bookCats))
	if err != nil {
		return err
	}
	g.bookWeight = make([]float64, len(g.books))
	total := 0.0
	for i, b := range g.books {
		total += math.Sqrt(float64(b.ratings) + 1)
		g.bookWeight[i] = total
	}
	return nil
}

func dedupePairs(rows [][]any) [][]any {
	seen := map[string]bool{}
	var out [][]any
	for _, r := range rows {
		key := fmt.Sprint(r[0], "-", r[1])
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, r)
	}
	return out
}

func (g *generator) pickWeighted(weights []int) int {
	total := 0
	for _, w := range weights {
		total += w
	}
	n := g.rng.IntN(total)
	for i, w := range weights {
		if n < w {
			return i
		}
		n -= w
	}
	return len(weights) - 1
}

func (g *generator) pick(list []string) string {
	return list[g.rng.IntN(len(list))]
}

func (g *generator) pickBook() bookRow {
	x := g.rng.Float64() * g.bookWeight[len(g.bookWeight)-1]
	i := sort.SearchFloat64s(g.bookWeight, x)
	if i >= len(g.books) {
		i = len(g.books) - 1
	}
	return g.books[i]
}

func (g *generator) fullName() (string, string, string) {
	family := familyNames[g.pickWeighted(familyWeights)]
	if g.rng.IntN(2) == 0 {
		given := g.pick(maleGiven)
		return family + " " + g.pick(maleMiddle) + " " + given, family, given
	}
	given := g.pick(femaleGiven)
	return family + " " + g.pick(femaleMiddle) + " " + given, family, given
}

func (g *generator) address() string {
	p := provinces[g.pickWeighted(provinceWeights)]
	return fmt.Sprintf("%d %s, %s, %s", 1+g.rng.IntN(480), g.pick(p.streets), g.pick(p.districts), p.name)
}

func (g *generator) phone() string {
	return fmt.Sprintf("%s%07d", g.pick(phonePrefixes), g.rng.IntN(10000000))
}

func (g *generator) seedUsers(ctx context.Context, pool *pgxpool.Pool) error {
	adminHash, err := bcrypt.GenerateFromPassword([]byte(g.opt.AdminPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	customerHash, err := bcrypt.GenerateFromPassword([]byte(g.opt.CustomerPasswd), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	start := time.Date(2024, 9, 1, 0, 0, 0, 0, time.UTC)
	data := [][]any{
		{int64(1), "Quản trị Sách Việt", "admin@sachviet.vn", string(adminHash), "0901234567", "12 Nguyễn Thị Minh Khai, Quận 1, TP. Hồ Chí Minh", "admin", nil, start, start},
		{int64(2), "Trần Minh Khoa", "khachhang@sachviet.vn", string(customerHash), "0912345678", "45 Xuân Thủy, Quận Cầu Giấy, Hà Nội", "customer", nil, start, start},
	}
	g.users = append(g.users, userRow{id: 2, name: "Trần Minh Khoa", phone: "0912345678", address: "45 Xuân Thủy, Quận Cầu Giấy, Hà Nội", createdAt: start})
	usedEmail := map[string]bool{"admin@sachviet.vn": true, "khachhang@sachviet.vn": true}
	domains := []string{"gmail.com", "gmail.com", "gmail.com", "yahoo.com", "outlook.com", "hotmail.com"}
	span := int(g.opt.Now.Sub(start).Hours())
	for i := 0; i < g.opt.Customers; i++ {
		id := int64(len(data) + 1)
		name, family, given := g.fullName()
		local := textutil.Slugify(given) + "." + textutil.Slugify(family)
		email := ""
		for {
			email = strings.ReplaceAll(local, "-", "") + strconv.Itoa(70+g.rng.IntN(9930)) + "@" + g.pick(domains)
			if !usedEmail[email] {
				break
			}
		}
		usedEmail[email] = true
		created := start.Add(time.Duration(g.rng.IntN(span-24*30)) * time.Hour)
		u := userRow{id: id, name: name, phone: g.phone(), address: g.address(), createdAt: created}
		g.users = append(g.users, u)
		data = append(data, []any{id, name, email, string(customerHash), u.phone, u.address, "customer", nil, created, created})
	}
	_, err = pool.CopyFrom(ctx, pgx.Identifier{"users"}, []string{"id", "full_name", "email", "password_hash", "phone", "address", "role", "avatar_url", "created_at", "updated_at"}, pgx.CopyFromRows(data))
	return err
}

func (g *generator) randomTimeAfter(after time.Time) time.Time {
	span := g.opt.Now.Sub(after)
	if span <= time.Hour {
		return after
	}
	return after.Add(time.Duration(g.rng.Int64N(int64(span))))
}

func (g *generator) seedReviews(ctx context.Context, pool *pgxpool.Pool) error {
	seen := map[[2]int64]bool{}
	var data [][]any
	for len(data) < g.opt.Reviews {
		b := g.pickBook()
		u := g.users[g.rng.IntN(len(g.users))]
		key := [2]int64{b.id, u.id}
		if seen[key] {
			continue
		}
		seen[key] = true
		rating := int(math.Round(b.avgRating + g.rng.NormFloat64()*0.85))
		rating = max(1, min(5, rating))
		texts := reviewTexts[rating]
		data = append(data, []any{int64(len(data) + 1), b.id, u.id, int16(rating), texts[g.rng.IntN(len(texts))], g.randomTimeAfter(u.createdAt)})
	}
	_, err := pool.CopyFrom(ctx, pgx.Identifier{"reviews"}, []string{"id", "book_id", "user_id", "rating", "comment", "created_at"}, pgx.CopyFromRows(data))
	return err
}

func (g *generator) orderTime() time.Time {
	start := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	span := g.opt.Now.Sub(start)
	frac := math.Sqrt(g.rng.Float64())
	t := start.Add(time.Duration(frac * float64(span)))
	hour := []int{8, 9, 10, 11, 12, 13, 14, 15, 16, 19, 20, 21, 22}[g.rng.IntN(13)]
	result := time.Date(t.Year(), t.Month(), t.Day(), hour, g.rng.IntN(60), g.rng.IntN(60), 0, time.UTC).Add(-7 * time.Hour)
	for result.After(g.opt.Now) {
		result = result.Add(-24 * time.Hour)
	}
	return result
}

func (g *generator) seedOrders(ctx context.Context, pool *pgxpool.Pool) error {
	times := make([]time.Time, g.opt.Orders)
	for i := range times {
		times[i] = g.orderTime()
	}
	sort.Slice(times, func(i, j int) bool { return times[i].Before(times[j]) })
	loc := time.FixedZone("ICT", 7*3600)
	dayCount := map[string]int{}
	var orders, items [][]any
	itemID := int64(0)
	for i, created := range times {
		id := int64(i + 1)
		var u userRow
		for {
			u = g.users[g.rng.IntN(len(g.users))]
			if u.createdAt.Before(created) {
				break
			}
		}
		lines := 1 + g.pickWeighted([]int{50, 30, 15, 5})
		picked := map[int64]bool{}
		subtotal := 0
		for l := 0; l < lines; l++ {
			b := g.pickBook()
			if picked[b.id] {
				continue
			}
			picked[b.id] = true
			qty := 1 + g.pickWeighted([]int{82, 14, 4})
			itemID++
			items = append(items, []any{itemID, id, b.id, b.title, b.price, qty, b.price * qty})
			subtotal += b.price * qty
		}
		fee := 30000
		if subtotal >= 300000 {
			fee = 0
		}
		age := g.opt.Now.Sub(created)
		status := "delivered"
		switch {
		case age < 36*time.Hour:
			status = []string{"pending", "pending", "confirmed"}[g.rng.IntN(3)]
		case age < 4*24*time.Hour:
			status = []string{"confirmed", "shipping", "shipping", "delivered"}[g.rng.IntN(4)]
		case g.rng.IntN(100) < 7:
			status = "cancelled"
		}
		method := []string{"cod", "bank_transfer", "vnpay"}[g.pickWeighted([]int{55, 25, 20})]
		payment := "unpaid"
		switch {
		case status == "delivered":
			payment = "paid"
		case status == "cancelled" && method != "cod" && g.rng.IntN(2) == 0:
			payment = "refunded"
		case method != "cod" && status != "pending" && status != "cancelled":
			payment = "paid"
		}
		local := created.In(loc)
		day := local.Format("060102")
		dayCount[day]++
		code := fmt.Sprintf("SV%s%04d", day, dayCount[day])
		name, phone, addr := u.name, u.phone, u.address
		if g.rng.IntN(100) < 12 {
			name, _, _ = g.fullName()
			phone = g.phone()
			addr = g.address()
		}
		updated := created.Add(time.Duration(1+g.rng.IntN(72)) * time.Hour)
		if updated.After(g.opt.Now) {
			updated = g.opt.Now
		}
		if status == "pending" {
			updated = created
		}
		orders = append(orders, []any{id, code, u.id, status, method, payment, name, phone, addr, subtotal, fee, subtotal + fee, g.pick(orderNotes), created, updated})
	}
	if _, err := pool.CopyFrom(ctx, pgx.Identifier{"orders"}, []string{"id", "code", "user_id", "status", "payment_method", "payment_status", "shipping_name", "shipping_phone", "shipping_address", "subtotal", "shipping_fee", "total", "note", "created_at", "updated_at"}, pgx.CopyFromRows(orders)); err != nil {
		return err
	}
	_, err := pool.CopyFrom(ctx, pgx.Identifier{"order_items"}, []string{"id", "order_id", "book_id", "title", "unit_price", "quantity", "line_total"}, pgx.CopyFromRows(items))
	return err
}

func (g *generator) seedCarts(ctx context.Context, pool *pgxpool.Pool) error {
	var data [][]any
	seen := map[[2]int64]bool{}
	perm := g.rng.Perm(len(g.users))
	for _, idx := range perm[:min(g.opt.CartUsers, len(perm))] {
		u := g.users[idx]
		for n := 1 + g.rng.IntN(3); n > 0; n-- {
			b := g.pickBook()
			key := [2]int64{u.id, b.id}
			if seen[key] || b.stock == 0 {
				continue
			}
			seen[key] = true
			data = append(data, []any{u.id, b.id, 1 + g.pickWeighted([]int{85, 12, 3}), g.opt.Now.Add(-time.Duration(g.rng.IntN(20*24)) * time.Hour)})
		}
	}
	_, err := pool.CopyFrom(ctx, pgx.Identifier{"cart_items"}, []string{"user_id", "book_id", "quantity", "added_at"}, pgx.CopyFromRows(data))
	return err
}

func (g *generator) finalize(ctx context.Context, pool *pgxpool.Pool) error {
	stmts := []string{
		`UPDATE books b SET sold_count = s.qty FROM (
			SELECT oi.book_id, sum(oi.quantity) AS qty FROM order_items oi
			JOIN orders o ON o.id = oi.order_id WHERE o.status <> 'cancelled' GROUP BY oi.book_id
		) s WHERE s.book_id = b.id`,
		`SELECT setval('users_id_seq', (SELECT max(id) FROM users))`,
		`SELECT setval('authors_id_seq', (SELECT max(id) FROM authors))`,
		`SELECT setval('categories_id_seq', (SELECT max(id) FROM categories))`,
		`SELECT setval('books_id_seq', (SELECT max(id) FROM books))`,
		`SELECT setval('reviews_id_seq', (SELECT max(id) FROM reviews))`,
		`SELECT setval('orders_id_seq', (SELECT max(id) FROM orders))`,
		`SELECT setval('order_items_id_seq', (SELECT max(id) FROM order_items))`,
		`ANALYZE`,
	}
	for _, s := range stmts {
		if _, err := pool.Exec(ctx, s); err != nil {
			return err
		}
	}
	return nil
}
