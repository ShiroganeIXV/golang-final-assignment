package main

import (
	"context"
	"flag"
	"log"
	"sort"
	"time"

	"sachviet/internal/config"
	"sachviet/internal/database"
	"sachviet/internal/seed"
	"sachviet/migrations"
)

func main() {
	dataDir := flag.String("data", "seed/data", "thư mục chứa books.csv và categories.csv")
	customers := flag.Int("customers", 1500, "số khách hàng tạo thêm")
	orders := flag.Int("orders", 12000, "số đơn hàng")
	reviews := flag.Int("reviews", 30000, "số đánh giá")
	carts := flag.Int("cart-users", 400, "số khách có sẵn sách trong giỏ")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if _, err := database.Migrate(ctx, pool, migrations.Files); err != nil {
		log.Fatal(err)
	}
	summary, err := seed.Run(ctx, pool, seed.Options{
		DataDir:        *dataDir,
		Customers:      *customers,
		Orders:         *orders,
		Reviews:        *reviews,
		CartUsers:      *carts,
		AdminPassword:  "Admin@123",
		CustomerPasswd: "Khach@123",
		Now:            time.Date(2026, 12, 4, 3, 0, 0, 0, time.UTC),
		Log:            log.Printf,
	})
	if err != nil {
		log.Fatal(err)
	}
	tables := make([]string, 0, len(summary))
	for t := range summary {
		tables = append(tables, t)
	}
	sort.Strings(tables)
	for _, t := range tables {
		log.Printf("%-16s %8d bản ghi", t, summary[t])
	}
}
