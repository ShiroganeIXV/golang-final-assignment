package main

import (
	"context"
	"log"

	"sachviet/internal/config"
	"sachviet/internal/database"
	"sachviet/migrations"
)

func main() {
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
	applied, err := database.Migrate(ctx, pool, migrations.Files)
	if err != nil {
		log.Fatal(err)
	}
	if len(applied) == 0 {
		log.Println("Cơ sở dữ liệu đã ở phiên bản mới nhất")
		return
	}
	for _, name := range applied {
		log.Printf("Đã áp dụng migration %s", name)
	}
}
