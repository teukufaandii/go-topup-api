package websocket

import (
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Message Structure sesuai request frontend
type WebSocketMessage struct {
	Type      string      `json:"type"`
	Data      interface{} `json:"data"`
	Timestamp string      `json:"timestamp"`
}

type Client struct {
	Hub      *Hub
	Conn     *websocket.Conn
	Send     chan []byte
	UserID   string
	Channels map[string]bool
}

type Hub struct {
	channels   map[string]map[*Client]bool
	clients    map[*Client]bool
	register   chan *Client
	unregister chan *Client
	mutex      sync.RWMutex
}

func NewHub() *Hub {
	return &Hub{
		channels:   make(map[string]map[*Client]bool),
		clients:    make(map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mutex.Lock()
			h.clients[client] = true
			h.mutex.Unlock()

		case client := <-h.unregister:
			h.mutex.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.Send)
				for channel := range client.Channels {
					if _, ok := h.channels[channel]; ok {
						delete(h.channels[channel], client)
						if len(h.channels[channel]) == 0 {
							delete(h.channels, channel)
						}
					}
				}
			}
			h.mutex.Unlock()
		}
	}
}

// Subscribe mendaftarkan client ke topik tertentu
func (h *Hub) Subscribe(client *Client, channel string) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	if _, ok := h.channels[channel]; !ok {
		h.channels[channel] = make(map[*Client]bool)
	}
	h.channels[channel][client] = true
	client.Channels[channel] = true
}

func (h *Hub) BroadcastToUser(userID string, msgType string, data interface{}) {
	channelID := "user:" + userID

	payload := WebSocketMessage{
		Type:      msgType,
		Data:      data,
		Timestamp: time.Now().Format(time.RFC3339),
	}

	msgBytes, err := json.Marshal(payload)
	if err != nil {
		log.Println("WS Marshal Error:", err)
		return
	}

	h.mutex.RLock()
	defer h.mutex.RUnlock()

	if clients, ok := h.channels[channelID]; ok {
		for client := range clients {
			select {
			case client.Send <- msgBytes:
			default:
				close(client.Send)
				delete(h.clients, client)
			}
		}
	}
}
