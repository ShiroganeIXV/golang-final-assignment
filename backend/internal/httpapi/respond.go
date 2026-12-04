package httpapi

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"sachviet/internal/model"
	"sachviet/internal/service"
)

type ErrorResponse struct {
	Error  string            `json:"error"`
	Fields map[string]string `json:"fields,omitempty"`
}

type MessageResponse struct {
	Message string `json:"message"`
}

func fail(c *gin.Context, err error) {
	var verr *model.ValidationError
	switch {
	case errors.As(err, &verr):
		c.AbortWithStatusJSON(http.StatusUnprocessableEntity, ErrorResponse{Error: verr.Error(), Fields: verr.Fields})
	case errors.Is(err, model.ErrNotFound):
		c.AbortWithStatusJSON(http.StatusNotFound, ErrorResponse{Error: err.Error()})
	case errors.Is(err, model.ErrUnauthorized), errors.Is(err, model.ErrInvalidLogin):
		c.AbortWithStatusJSON(http.StatusUnauthorized, ErrorResponse{Error: err.Error()})
	case errors.Is(err, model.ErrForbidden):
		c.AbortWithStatusJSON(http.StatusForbidden, ErrorResponse{Error: err.Error()})
	case errors.Is(err, model.ErrConflict), errors.Is(err, model.ErrInvalidStatus), errors.Is(err, model.ErrOutOfStock):
		c.AbortWithStatusJSON(http.StatusConflict, ErrorResponse{Error: err.Error()})
	default:
		log.Printf("lỗi máy chủ %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.AbortWithStatusJSON(http.StatusInternalServerError, ErrorResponse{Error: "lỗi máy chủ, vui lòng thử lại sau"})
	}
}

func badRequest(c *gin.Context, msg string) {
	c.AbortWithStatusJSON(http.StatusBadRequest, ErrorResponse{Error: msg})
}

func bindJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		badRequest(c, "dữ liệu JSON không hợp lệ")
		return false
	}
	return true
}

func pathID(c *gin.Context, name string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil || id <= 0 {
		badRequest(c, "tham số "+name+" phải là số nguyên dương")
		return 0, false
	}
	return id, true
}

func queryInt(c *gin.Context, name string) int {
	n, _ := strconv.Atoi(c.Query(name))
	return n
}

func queryInt64(c *gin.Context, name string) int64 {
	n, _ := strconv.ParseInt(c.Query(name), 10, 64)
	return n
}

func queryFloat(c *gin.Context, name string) float64 {
	n, _ := strconv.ParseFloat(c.Query(name), 64)
	return n
}

func queryBool(c *gin.Context, name string) bool {
	v := strings.ToLower(c.Query(name))
	return v == "1" || v == "true" || v == "yes"
}

const identityKey = "identity"

func identity(c *gin.Context) service.Identity {
	if v, ok := c.Get(identityKey); ok {
		return v.(service.Identity)
	}
	return service.Identity{}
}

func bearerToken(c *gin.Context) string {
	h := c.GetHeader("Authorization")
	if len(h) > 7 && strings.EqualFold(h[:7], "bearer ") {
		return strings.TrimSpace(h[7:])
	}
	return ""
}

func requireAuth(auth *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := bearerToken(c)
		if token == "" {
			fail(c, model.ErrUnauthorized)
			return
		}
		who, err := auth.Verify(token)
		if err != nil {
			fail(c, err)
			return
		}
		c.Set(identityKey, who)
		c.Next()
	}
}

func requireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !identity(c).IsAdmin() {
			fail(c, model.ErrForbidden)
			return
		}
		c.Next()
	}
}
