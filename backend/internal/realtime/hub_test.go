package realtime

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"sachviet/internal/model"
	"sachviet/internal/service"
)

func TestShouldDeliver(t *testing.T) {
	order := service.Event{Type: service.EventOrderCreated, UserID: 7}
	stock := service.Event{Type: service.EventStockChanged}
	cases := []struct {
		name   string
		e      service.Event
		userID int64
		admin  bool
		want   bool
	}{
		{"chủ đơn nhận sự kiện đơn", order, 7, false, true},
		{"khách khác không nhận", order, 8, false, false},
		{"khách vãng lai không nhận", order, 0, false, false},
		{"admin nhận mọi đơn", order, 1, true, true},
		{"tồn kho gửi cho tất cả", stock, 0, false, true},
		{"sự kiện lạ chỉ admin", service.Event{Type: "khac"}, 7, false, false},
	}
	for _, c := range cases {
		if got := ShouldDeliver(c.e, c.userID, c.admin); got != c.want {
			t.Errorf("%s: nhận %v, muốn %v", c.name, got, c.want)
		}
	}
}

func fakeAuth(token string) (service.Identity, error) {
	switch token {
	case "khach-7":
		return service.Identity{UserID: 7, Role: model.RoleCustomer}, nil
	case "admin":
		return service.Identity{UserID: 1, Role: model.RoleAdmin}, nil
	}
	return service.Identity{}, model.ErrUnauthorized
}

func dial(t *testing.T, srv *httptest.Server, token string) *websocket.Conn {
	t.Helper()
	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws"
	if token != "" {
		url += "?token=" + token
	}
	conn, resp, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		code := 0
		if resp != nil {
			code = resp.StatusCode
		}
		t.Fatalf("không kết nối được (%d): %v", code, err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func read(t *testing.T, conn *websocket.Conn) map[string]any {
	t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, data, err := conn.ReadMessage()
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func waitClients(t *testing.T, h *Hub, n int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for h.Count() != n {
		if time.Now().After(deadline) {
			t.Fatalf("chờ %d kết nối, đang có %d", n, h.Count())
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestHubRoutesEventsToTheRightClients(t *testing.T) {
	hub := NewHub(nil)
	hub.SetAuth(fakeAuth)
	mux := http.NewServeMux()
	mux.Handle("/ws", hub)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	owner := dial(t, srv, "khach-7")
	admin := dial(t, srv, "admin")
	guest := dial(t, srv, "")
	if read(t, owner)["role"] != "customer" || read(t, admin)["role"] != "admin" || read(t, guest)["role"] != "guest" {
		t.Fatal("tin chào phải ghi đúng vai trò")
	}
	waitClients(t, hub, 3)

	hub.Publish(service.Event{Type: service.EventOrderStatusChanged, UserID: 7, Data: map[string]string{"code": "SV2612050001"}})
	for _, c := range []*websocket.Conn{owner, admin} {
		m := read(t, c)
		if m["type"] != service.EventOrderStatusChanged || m["data"].(map[string]any)["code"] != "SV2612050001" {
			t.Fatalf("sự kiện sai: %v", m)
		}
	}

	hub.Publish(service.Event{Type: service.EventStockChanged, Data: map[string]int{"bookId": 1}})
	for _, c := range []*websocket.Conn{owner, admin, guest} {
		if m := read(t, c); m["type"] != service.EventStockChanged {
			t.Fatalf("tin kế tiếp phải là sự kiện tồn kho (khách vãng lai không được nhận sự kiện đơn), nhận %v", m)
		}
	}

	_ = guest.Close()
	waitClients(t, hub, 2)
}

func TestHubRejectsInvalidToken(t *testing.T) {
	hub := NewHub(nil)
	hub.SetAuth(fakeAuth)
	srv := httptest.NewServer(hub)
	defer srv.Close()
	_, resp, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http")+"?token=sai", nil)
	if err == nil || resp == nil || resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("token sai phải bị 401, err=%v", err)
	}
	if !errors.Is(err, websocket.ErrBadHandshake) {
		t.Fatalf("phải là lỗi bắt tay: %v", err)
	}
}

func TestSubscribeReceivesEventsUntilCancelled(t *testing.T) {
	hub := NewHub(nil)
	events, cancel := hub.Subscribe(4)
	hub.Publish(service.Event{Type: service.EventOrderCreated, UserID: 3})
	select {
	case e := <-events:
		if e.Type != service.EventOrderCreated || e.UserID != 3 {
			t.Fatalf("sự kiện sai: %+v", e)
		}
	case <-time.After(time.Second):
		t.Fatal("không nhận được sự kiện")
	}
	cancel()
	cancel()
	if _, ok := <-events; ok {
		t.Fatal("kênh phải đóng sau khi hủy đăng ký")
	}
	hub.Publish(service.Event{Type: service.EventOrderCreated})
}

func TestWebSocketOrigins(t *testing.T) {
	for _, tc := range []struct {
		name, origin string
		allowed      []string
		want         bool
	}{
		{"frontend allowlist", "https://sachviet.vercel.app", []string{"https://sachviet.vercel.app"}, true},
		{"HTTPS at TLS terminating proxy", "https://api.sachviet.example", nil, true},
		{"HTTP local server", "http://api.sachviet.example", nil, true},
		{"CLI without Origin", "", nil, true},
		{"empty allowlist rejects other host", "https://untrusted.example", nil, false},
		{"unapproved frontend", "https://preview.vercel.app", []string{"https://sachviet.vercel.app"}, false},
		{"different port", "https://api.sachviet.example:8443", nil, false},
		{"invalid origin", "not-an-origin", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hub := NewHub(tc.allowed)
			req := httptest.NewRequest(http.MethodGet, "http://api.sachviet.example/ws", nil)
			req.Header.Set("Origin", tc.origin)
			if got := hub.upgrader.CheckOrigin(req); got != tc.want {
				t.Fatalf("CheckOrigin = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestWebSocketCrossOriginHandshake(t *testing.T) {
	hub := NewHub([]string{"https://sachviet.vercel.app"})
	srv := httptest.NewServer(hub)
	defer srv.Close()
	endpoint := "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws"
	conn, _, err := websocket.DefaultDialer.Dial(endpoint, http.Header{"Origin": {"https://sachviet.vercel.app"}})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if read(t, conn)["type"] != "welcome" {
		t.Fatal("allowed frontend must receive the welcome event")
	}
	_, resp, err := websocket.DefaultDialer.Dial(endpoint, http.Header{"Origin": {"https://untrusted.example"}})
	if resp != nil {
		defer resp.Body.Close()
	}
	if err == nil || resp == nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("unapproved frontend must receive 403, got response %v, error %v", resp, err)
	}
}
