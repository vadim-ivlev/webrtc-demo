package main

import (
	"log"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// ---------------------------------------------------------------------------
// Hub — tracks connected WebSocket clients and broadcasts signalling messages
// ---------------------------------------------------------------------------

type Hub struct {
	mu    sync.Mutex
	conns map[*websocket.Conn]bool
}

func NewHub() *Hub {
	return &Hub{conns: make(map[*websocket.Conn]bool)}
}

func (h *Hub) Add(c *websocket.Conn) {
	h.mu.Lock()
	h.conns[c] = true
	h.mu.Unlock()
}

func (h *Hub) Remove(c *websocket.Conn) {
	h.mu.Lock()
	delete(h.conns, c)
	h.mu.Unlock()
	c.Close()
}

// Broadcast sends a message to every connection except the sender.
func (h *Hub) Broadcast(sender *websocket.Conn, msg []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for c := range h.conns {
		if c != sender {
			_ = c.WriteMessage(websocket.TextMessage, msg)
		}
	}
}

// ---------------------------------------------------------------------------
// WebSocket handler
// ---------------------------------------------------------------------------

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true }, // dev only
}

func handleWebSocket(hub *Hub) gin.HandlerFunc {
	return func(c *gin.Context) {
		ws, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			log.Println("upgrade:", err)
			return
		}
		hub.Add(ws)
		log.Println("client connected")

		defer func() {
			hub.Remove(ws)
			log.Println("client disconnected")
		}()

		for {
			_, msg, err := ws.ReadMessage()
			if err != nil {
				log.Println("read:", err)
				return
			}
			hub.Broadcast(ws, msg)
		}
	}
}

// ---------------------------------------------------------------------------
// Routes & startup
// ---------------------------------------------------------------------------

func setupRoutes(r *gin.Engine, hub *Hub) {
	r.GET("/ws", handleWebSocket(hub))
	r.StaticFile("/", "./public/index.html")
	r.GET("/favicon.ico", func(c *gin.Context) { c.Status(http.StatusNoContent) })
}

func main() {
	hub := NewHub()
	r := gin.Default()
	setupRoutes(r, hub)

	log.Println("Open http://localhost:3000")
	if err := r.Run(":3000"); err != nil {
		log.Fatal(err)
	}
}
