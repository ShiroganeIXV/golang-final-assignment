package httpapi

import (
	"net/http"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type openAPIBuilder struct {
	schemas map[string]any
}

var timeType = reflect.TypeOf(time.Time{})
var genericName = regexp.MustCompile(`[^A-Za-z0-9]+`)

func schemaName(t reflect.Type) string {
	name := t.Name()
	if i := strings.Index(name, "["); i >= 0 {
		inner := name[i+1 : len(name)-1]
		if j := strings.LastIndex(inner, "."); j >= 0 {
			inner = inner[j+1:]
		}
		name = name[:i] + genericName.ReplaceAllString(inner, "")
	}
	return name
}

func (b *openAPIBuilder) schema(t reflect.Type) map[string]any {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == timeType {
		return map[string]any{"type": "string", "format": "date-time"}
	}
	switch t.Kind() {
	case reflect.Bool:
		return map[string]any{"type": "boolean"}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32:
		return map[string]any{"type": "integer", "format": "int32"}
	case reflect.Int64, reflect.Uint64:
		return map[string]any{"type": "integer", "format": "int64"}
	case reflect.Float32, reflect.Float64:
		return map[string]any{"type": "number"}
	case reflect.String:
		return map[string]any{"type": "string"}
	case reflect.Slice, reflect.Array:
		return map[string]any{"type": "array", "items": b.schema(t.Elem())}
	case reflect.Map:
		return map[string]any{"type": "object", "additionalProperties": b.schema(t.Elem())}
	case reflect.Interface:
		return map[string]any{}
	case reflect.Struct:
		name := schemaName(t)
		if _, ok := b.schemas[name]; !ok {
			b.schemas[name] = map[string]any{}
			b.schemas[name] = b.structSchema(t)
		}
		return map[string]any{"$ref": "#/components/schemas/" + name}
	}
	return map[string]any{}
}

func (b *openAPIBuilder) structSchema(t reflect.Type) map[string]any {
	props := map[string]any{}
	var allOf []any
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		tag := f.Tag.Get("json")
		if tag == "-" {
			continue
		}
		name := strings.Split(tag, ",")[0]
		if f.Anonymous && name == "" {
			allOf = append(allOf, b.schema(f.Type))
			continue
		}
		if name == "" {
			continue
		}
		s := b.schema(f.Type)
		if f.Type.Kind() == reflect.Pointer {
			if _, isRef := s["$ref"]; isRef {
				s = map[string]any{"allOf": []any{s}, "nullable": true}
			} else {
				s["nullable"] = true
			}
		}
		props[name] = s
	}
	obj := map[string]any{"type": "object", "properties": props}
	if len(allOf) > 0 {
		return map[string]any{"allOf": append(allOf, obj)}
	}
	return obj
}

var ginParam = regexp.MustCompile(`:([A-Za-z]+)`)

func (b *openAPIBuilder) operation(rt Route) map[string]any {
	op := map[string]any{
		"tags":        []string{rt.Tag},
		"summary":     rt.Summary,
		"operationId": operationID(rt),
	}
	if rt.Description != "" {
		op["description"] = rt.Description
	}
	var params []any
	for _, p := range rt.Params {
		s := map[string]any{"type": p.Type}
		if len(p.Enum) > 0 {
			s["enum"] = p.Enum
		}
		params = append(params, map[string]any{
			"name": p.Name, "in": p.In, "required": p.In == "path", "description": p.Description, "schema": s,
		})
	}
	if len(params) > 0 {
		op["parameters"] = params
	}
	if rt.Body != nil {
		op["requestBody"] = map[string]any{
			"required": true,
			"content":  map[string]any{"application/json": map[string]any{"schema": b.schema(reflect.TypeOf(rt.Body))}},
		}
	}
	status := rt.Status
	if status == 0 {
		status = http.StatusOK
	}
	errRef := map[string]any{"application/json": map[string]any{"schema": b.schema(reflect.TypeOf(ErrorResponse{}))}}
	responses := map[string]any{
		itoaStatus(status): map[string]any{
			"description": http.StatusText(status),
			"content":     map[string]any{"application/json": map[string]any{"schema": b.schema(reflect.TypeOf(rt.Response))}},
		},
	}
	if rt.Body != nil {
		responses["400"] = map[string]any{"description": "JSON không hợp lệ", "content": errRef}
		responses["422"] = map[string]any{"description": "Dữ liệu không hợp lệ, chi tiết trong fields", "content": errRef}
	}
	if len(rt.Params) > 0 && strings.Contains(rt.Path, ":") {
		responses["404"] = map[string]any{"description": "Không tìm thấy", "content": errRef}
	}
	if rt.Access != Public {
		op["security"] = []any{map[string]any{"bearerAuth": []string{}}}
		responses["401"] = map[string]any{"description": "Chưa đăng nhập hoặc token hết hạn", "content": errRef}
	}
	if rt.Access == Admin {
		responses["403"] = map[string]any{"description": "Chỉ quản trị viên", "content": errRef}
	}
	op["responses"] = responses
	return op
}

func operationID(rt Route) string {
	var b strings.Builder
	b.WriteString(strings.ToLower(rt.Method))
	for _, part := range genericName.Split(rt.Path, -1) {
		if part == "" || part == "api" {
			continue
		}
		b.WriteString(strings.ToUpper(part[:1]) + part[1:])
	}
	return b.String()
}

func itoaStatus(code int) string {
	return string([]byte{byte('0' + code/100), byte('0' + code/10%10), byte('0' + code%10)})
}

func BuildOpenAPI(routes []Route, serverURL string) map[string]any {
	b := &openAPIBuilder{schemas: map[string]any{}}
	paths := map[string]map[string]any{}
	for _, rt := range routes {
		path := ginParam.ReplaceAllString(rt.Path, "{$1}")
		if paths[path] == nil {
			paths[path] = map[string]any{}
		}
		paths[path][strings.ToLower(rt.Method)] = b.operation(rt)
	}
	var tags []any
	seen := map[string]bool{}
	for _, rt := range routes {
		if !seen[rt.Tag] {
			seen[rt.Tag] = true
			tags = append(tags, map[string]any{"name": rt.Tag})
		}
	}
	names := make([]string, 0, len(b.schemas))
	for n := range b.schemas {
		names = append(names, n)
	}
	sort.Strings(names)
	return map[string]any{
		"openapi": "3.0.3",
		"info": map[string]any{
			"title":       "Sách Việt API",
			"version":     "1.0.0",
			"description": "RESTful API của nhà sách trực tuyến Sách Việt. Backend Go (Gin) + Neon Postgres. Đăng nhập tại /api/auth/login rồi bấm Authorize và dán token. Tài khoản mẫu: admin@sachviet.vn / Admin@123, khachhang@sachviet.vn / Khach@123.",
		},
		"servers": []any{map[string]any{"url": serverURL}},
		"tags":    tags,
		"paths":   paths,
		"components": map[string]any{
			"schemas":         b.schemas,
			"securitySchemes": map[string]any{"bearerAuth": map[string]any{"type": "http", "scheme": "bearer", "bearerFormat": "JWT"}},
		},
	}
}

const swaggerPage = `<!DOCTYPE html>
<html lang="vi">
<head>
<meta charset="utf-8">
<title>Sách Việt API - Swagger</title>
<meta name="viewport" content="width=device-width, initial-scale=1">
<link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5.17.14/swagger-ui.css">
<style>body{margin:0;background:#FAF7F2}.swagger-ui .topbar{display:none}</style>
</head>
<body>
<div id="swagger"></div>
<script src="https://unpkg.com/swagger-ui-dist@5.17.14/swagger-ui-bundle.js"></script>
<script>
window.ui = SwaggerUIBundle({ url: "/swagger/openapi.json", dom_id: "#swagger", deepLinking: true, persistAuthorization: true, docExpansion: "list", defaultModelsExpandDepth: 0 });
</script>
</body>
</html>`

func DocsRoutes(routes []Route) func(r *gin.Engine) {
	return func(r *gin.Engine) {
		r.GET("/swagger/openapi.json", func(c *gin.Context) {
			scheme := "http"
			if c.Request.TLS != nil || c.GetHeader("X-Forwarded-Proto") == "https" {
				scheme = "https"
			}
			c.JSON(http.StatusOK, BuildOpenAPI(routes, scheme+"://"+c.Request.Host))
		})
		r.GET("/swagger", func(c *gin.Context) {
			c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(swaggerPage))
		})
		r.GET("/swagger/index.html", func(c *gin.Context) {
			c.Redirect(http.StatusMovedPermanently, "/swagger")
		})
	}
}
