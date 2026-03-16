package main

import (
	"log"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// ---------------------------------------------------------------------------
// Hub — хранит подключённых WebSocket-клиентов и рассылает сигнальные сообщения
// ---------------------------------------------------------------------------

// Hub содержит множество активных WebSocket-соединений и мьютекс для потокобезопасного доступа.
type Hub struct {
	mu    sync.Mutex
	conns map[*websocket.Conn]bool
}

// NewHub создаёт и возвращает новый пустой Hub.
func NewHub() *Hub {
	return &Hub{conns: make(map[*websocket.Conn]bool)}
}

// Add регистрирует новое соединение в хабе.
func (h *Hub) Add(c *websocket.Conn) {
	h.mu.Lock()
	h.conns[c] = true
	h.mu.Unlock()
}

// Remove удаляет соединение из хаба и закрывает его.
func (h *Hub) Remove(c *websocket.Conn) {
	h.mu.Lock()
	delete(h.conns, c)
	h.mu.Unlock()
	c.Close()
}

// Broadcast отправляет сообщение всем клиентам, кроме отправителя.
func (h *Hub) Broadcast(sender *websocket.Conn, msg []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for c := range h.conns {
		if c != sender {
			// Игнорируем ошибки записи — клиент будет удалён при следующем чтении
			_ = c.WriteMessage(websocket.TextMessage, msg)
		}
	}
}

// ---------------------------------------------------------------------------
// WebSocket-обработчик
// ---------------------------------------------------------------------------

// upgrader выполняет HTTP→WebSocket апгрейд.
// CheckOrigin возвращает true без проверки — только для разработки.
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// handleWebSocket возвращает gin-обработчик, который:
// 1. апгрейдит HTTP-соединение до WebSocket,
// 2. регистрирует клиента в хабе,
// 3. в цикле читает входящие сообщения и рассылает их остальным участникам.
func handleWebSocket(hub *Hub) gin.HandlerFunc {
	return func(c *gin.Context) {
		ws, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			log.Println("upgrade:", err)
			return
		}
		hub.Add(ws)
		log.Println("клиент подключился")

		// При выходе из функции удаляем клиента из хаба и закрываем соединение
		defer func() {
			hub.Remove(ws)
			log.Println("клиент отключился")
		}()

		// Основной цикл чтения сигнальных сообщений (SDP / ICE-кандидаты)
		for {
			_, msg, err := ws.ReadMessage()
			if err != nil {
				log.Println("read:", err)
				return
			}
			// Пересылаем сообщение всем остальным клиентам
			hub.Broadcast(ws, msg)
		}
	}
}

// ---------------------------------------------------------------------------
// Маршруты и запуск сервера
// ---------------------------------------------------------------------------

// setupRoutes регистрирует все маршруты приложения:
//   - GET /ws       — WebSocket-эндпоинт для сигнализации
//   - GET /         — статический HTML-файл клиента
//   - GET /favicon.ico — пустой ответ, чтобы не засорять логи
func setupRoutes(r *gin.Engine, hub *Hub) {
	r.GET("/ws", handleWebSocket(hub))
	r.StaticFile("/", "./public/index.html")
	r.GET("/favicon.ico", func(c *gin.Context) { c.Status(http.StatusNoContent) })
}

func main() {
	// Создаём хаб для отслеживания WebSocket-клиентов
	hub := NewHub()

	// Инициализируем Gin-роутер со стандартным логированием и recovery
	r := gin.Default()
	setupRoutes(r, hub)

	log.Println("Откройте http://localhost:3000")
	// Запускаем HTTP-сервер; при ошибке завершаем программу
	if err := r.Run(":3000"); err != nil {
		log.Fatal(err)
	}
}
