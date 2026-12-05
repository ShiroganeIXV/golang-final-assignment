package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"sachviet/internal/service"
)

type Options struct {
	Services    *service.Services
	Ping        func(ctx context.Context) error
	CORSOrigins []string
	Extra       []func(r *gin.Engine)
}

func NewRouter(opt Options) (*gin.Engine, []Route) {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	if len(opt.CORSOrigins) > 0 {
		r.Use(cors.New(cors.Config{
			AllowOrigins: opt.CORSOrigins,
			AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
			AllowHeaders: []string{"Authorization", "Content-Type"},
			// Authentication uses an explicit Bearer header, not cross-site cookies.
			AllowCredentials: false,
			MaxAge:           12 * time.Hour,
		}))
	}
	h := &Handler{svc: opt.Services, ping: opt.Ping}
	routes := h.Routes()
	auth := requireAuth(opt.Services.Auth)
	admin := requireAdmin()
	for _, rt := range routes {
		chain := []gin.HandlerFunc{}
		switch rt.Access {
		case Customer:
			chain = append(chain, auth)
		case Admin:
			chain = append(chain, auth, admin)
		}
		r.Handle(rt.Method, rt.Path, append(chain, rt.handler)...)
	}
	DocsRoutes(routes)(r)
	for _, extra := range opt.Extra {
		extra(r)
	}
	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "không tìm thấy đường dẫn " + c.Request.URL.Path})
	})
	return r, routes
}
