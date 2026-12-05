package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"sachviet/internal/config"
	"sachviet/internal/database"
	"sachviet/internal/gql"
	"sachviet/internal/grpcapi"
	"sachviet/internal/httpapi"
	"sachviet/internal/realtime"
	"sachviet/internal/repository"
	"sachviet/internal/service"
	"sachviet/migrations"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if applied, err := database.Migrate(ctx, pool, migrations.Files); err != nil {
		log.Fatal(err)
	} else if len(applied) > 0 {
		log.Printf("Đã áp dụng migration: %v", applied)
	}

	store := repository.New(pool)
	hub := realtime.NewHub(cfg.CORSOrigins)
	services := service.New(store, hub, cfg.JWTSecret, cfg.JWTTTL)
	hub.SetAuth(services.Auth.Verify)

	schema, err := gql.NewSchema(services)
	if err != nil {
		log.Fatal(err)
	}

	gin.SetMode(gin.ReleaseMode)
	router, _ := httpapi.NewRouter(httpapi.Options{
		Services:    services,
		Ping:        store.Ping,
		CORSOrigins: cfg.CORSOrigins,
		Extra: []func(r *gin.Engine){
			func(r *gin.Engine) {
				r.Any("/graphql", gin.WrapH(gql.Handler(schema, services.Auth)))
				r.GET("/ws", gin.WrapH(hub))
			},
		},
	})
	srv := &http.Server{Addr: cfg.HTTPAddr, Handler: router, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		log.Printf("REST API chạy tại http://localhost%s", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()
	grpcServer := grpcapi.NewServer(services, hub)
	lis, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		log.Fatal(err)
	}
	go func() {
		log.Printf("gRPC chạy tại localhost%s", cfg.GRPCAddr)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatal(err)
		}
	}()
	<-ctx.Done()
	grpcServer.GracefulStop()
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdown)
	log.Print("Đã dừng máy chủ")
}
