package realtime

import (
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"sachviet/internal/model"
	"sachviet/internal/service"
)

const (
	writeWait  = 10 * time.Second
	pongWait   = 60 * time.Second
	pingPeriod = 50 * time.Second
	sendBuffer = 32
)

type Client struct {
	hub    *Hub
	conn   *websocket.Conn
	send   chan []byte
	userID int64
	admin  bool
}

type Hub struct {
	mu       sync.RWMutex
	clients  map[*Client]struct{}
	subs     map[chan service.Event]struct{}
	upgrader websocket.Upgrader
	auth     func(token string) (service.Identity, error)
}

func NewHub(allowedOrigins []string) *Hub {
	h := &Hub{clients: map[*Client]struct{}{}, subs: map[chan service.Event]struct{}{}}
	h.upgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 4096,
		CheckOrigin: func(r *http.Request) bool {
			origin := r.Header.Get("Origin")
			if origin == "" {
				return true
			}
			if slices.Contains(allowedOrigins, origin) {
				return true
			}
			// TLS can terminate at Render's proxy while this server receives HTTP.
			// Compare the Origin host, without trusting forwarded host headers.
			u, err := url.Parse(origin)
			return err == nil && (u.Scheme == "http" || u.Scheme == "https") &&
				u.User == nil && u.Path == "" && u.RawQuery == "" && u.Fragment == "" &&
				strings.EqualFold(u.Host, r.Host)
		},
	}
	return h
}

func (h *Hub) SetAuth(auth func(token string) (service.Identity, error)) {
	h.auth = auth
}

func (h *Hub) Count() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

func ShouldDeliver(e service.Event, userID int64, admin bool) bool {
	switch e.Type {
	case service.EventStockChanged:
		return true
	case service.EventOrderCreated, service.EventOrderStatusChanged:
		return admin || (userID != 0 && userID == e.UserID)
	}
	return admin
}

func (h *Hub) Publish(e service.Event) {
	payload, err := json.Marshal(e)
	if err != nil {
		log.Printf("không mã hóa được sự kiện %s: %v", e.Type, err)
		return
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	for ch := range h.subs {
		select {
		case ch <- e:
		default:
		}
	}
	for c := range h.clients {
		if !ShouldDeliver(e, c.userID, c.admin) {
			continue
		}
		select {
		case c.send <- payload:
		default:
			go h.unregister(c)
		}
	}
}

func (h *Hub) Subscribers() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.subs)
}

func (h *Hub) Subscribe(buffer int) (<-chan service.Event, func()) {
	ch := make(chan service.Event, buffer)
	h.mu.Lock()
	h.subs[ch] = struct{}{}
	h.mu.Unlock()
	var once sync.Once
	return ch, func() {
		once.Do(func() {
			h.mu.Lock()
			delete(h.subs, ch)
			close(ch)
			h.mu.Unlock()
		})
	}
}

func (h *Hub) register(c *Client) {
	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()
}

func (h *Hub) unregister(c *Client) {
	h.mu.Lock()
	if _, ok := h.clients[c]; ok {
		delete(h.clients, c)
		close(c.send)
	}
	h.mu.Unlock()
}

type welcome struct {
	Type      string    `json:"type"`
	UserID    int64     `json:"userId"`
	Role      string    `json:"role"`
	Online    int       `json:"online"`
	CreatedAt time.Time `json:"createdAt"`
}

func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var who service.Identity
	if token := r.URL.Query().Get("token"); token != "" && h.auth != nil {
		id, err := h.auth(token)
		if err != nil {
			http.Error(w, model.ErrUnauthorized.Error(), http.StatusUnauthorized)
			return
		}
		who = id
	}
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	c := &Client{hub: h, conn: conn, send: make(chan []byte, sendBuffer), userID: who.UserID, admin: who.IsAdmin()}
	h.register(c)
	role := who.Role
	if role == "" {
		role = "guest"
	}
	hello, _ := json.Marshal(welcome{Type: "welcome", UserID: who.UserID, Role: role, Online: h.Count(), CreatedAt: time.Now()})
	c.send <- hello
	go c.writeLoop()
	c.readLoop()
}

func (c *Client) readLoop() {
	defer func() {
		c.hub.unregister(c)
		_ = c.conn.Close()
	}()
	c.conn.SetReadLimit(1024)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})
	for {
		if _, _, err := c.conn.ReadMessage(); err != nil {
			return
		}
	}
}

func (c *Client) writeLoop() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()
	for {
		select {
		case msg, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, nil)
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
