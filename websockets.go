// package main
//
// import (
// 	"encoding/json"
// 	"github.com/gorilla/websocket"
// 	"log"
// 	"net/http"
// 	"time"
// )
//
// var upgrader = websocket.Upgrader{
// 	ReadBufferSize:  1024,
// 	WriteBufferSize: 1024,
// 	CheckOrigin: func(r *http.Request) bool {
// 		return true // Configure for production
// 	},
// }
//
// // HandleWebSocket handles WebSocket connections
// func HandleWebSocket(hub *Hub, w http.ResponseWriter, r *http.Request) {
// 	conn, err := upgrader.Upgrade(w, r, nil)
// 	if err != nil {
// 		log.Println("WebSocket upgrade error:", err)
// 		return
// 	}
//
// 	// Get query parameters
// 	query := r.URL.Query()
// 	deviceID := query.Get("device_id")
// 	userID := query.Get("user_id")
//
// 	// Optional: get initial radius from query
// 	radius := hub.DefaultRadius // Default radius
// 	if radiusStr := query.Get("radius"); radiusStr != "" {
// 		var r float64
// 		if _, err := json.Unmarshal([]byte(radiusStr), &r); err == nil {
// 			radius = r
// 		}
// 	}
//
// 	if deviceID == "" || userID == "" {
// 		conn.WriteMessage(websocket.TextMessage, []byte("Error: Missing device_id or user_id"))
// 		conn.Close()
// 		return
// 	}
//
// 	// Create client
// 	client := &Client{
// 		ID:      deviceID,
// 		UserID:  userID,
// 		Radius:  radius,
// 		Updates: make(chan LocationUpdate, 256),
// 		Done:    make(chan struct{}),
// 	}
//
// 	hub.register <- client
//
// 	// Start pumps
// 	go client.writePump(conn)
// 	go client.readPump(hub, conn)
// }
//
// // writePump handles sending messages to the client
// func (c *Client) writePump(conn *websocket.Conn) {
// 	ticker := time.NewTicker(30 * time.Second)
// 	defer ticker.Stop()
// 	defer conn.Close()
//
// 	for {
// 		select {
// 		case update, ok := <-c.Updates:
// 			conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
// 			if !ok {
// 				conn.WriteMessage(websocket.CloseMessage, []byte{})
// 				return
// 			}
//
// 			data, _ := json.Marshal(update)
// 			if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
// 				return
// 			}
//
// 		case <-ticker.C:
// 			conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
// 			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
// 				return
// 			}
//
// 		case <-c.Done:
// 			return
// 		}
// 	}
// }
//
// // readPump handles receiving messages from the client
// func (c *Client) readPump(hub *Hub, conn *websocket.Conn) {
// 	defer func() {
// 		close(c.Done)
// 		hub.unregister <- c
// 		conn.Close()
// 	}()
//
// 	conn.SetReadDeadline(time.Now().Add(60 * time.Second))
// 	conn.SetPongHandler(func(string) error {
// 		conn.SetReadDeadline(time.Now().Add(60 * time.Second))
// 		return nil
// 	})
//
// 	for {
// 		var req LocationUpdateRequest
// 		err := conn.ReadJSON(&req)
// 		if err != nil {
// 			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
// 				log.Printf("WebSocket error for client %s: %v", c.ID, err)
// 			}
// 			break
// 		}
//
// 		// Update radius if provided
// 		if req.Radius > 0 {
// 			c.Radius = req.Radius
// 		}
//
// 		// Update location and broadcast
// 		hub.UpdateLocation(req.DeviceID, req.UserID, req.Latitude, req.Longitude)
// 	}
// }
// // second version //
// // // // ////

package main

import (
	"encoding/json"
	"github.com/gorilla/websocket"
	"log"
	"net/http"
	"strconv"
	"time"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Configure for production
	},
}

// HandleWebSocket handles WebSocket connections
func HandleWebSocket(hub *Hub, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket upgrade error:", err)
		return
	}

	// Get query parameters
	query := r.URL.Query()
	deviceID := query.Get("device_id")
	userID := query.Get("user_id")

	// Optional: get initial radius from query
	radius := hub.DefaultRadius // Default radius
	if radiusStr := query.Get("radius"); radiusStr != "" {
		if r, err := strconv.ParseFloat(radiusStr, 64); err == nil && r > 0 {
			radius = r
		}
	}

	if deviceID == "" || userID == "" {
		conn.WriteMessage(websocket.TextMessage, []byte("Error: Missing device_id or user_id"))
		conn.Close()
		return
	}

	// Create client
	client := &Client{
		ID:      deviceID,
		UserID:  userID,
		Radius:  radius,
		Updates: make(chan LocationUpdate, 256),
		Done:    make(chan struct{}),
	}

	hub.register <- client

	// Start pumps
	go client.writePump(conn)
	go client.readPump(hub, conn)
}

// writePump handles sending messages to the client
func (c *Client) writePump(conn *websocket.Conn) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	defer conn.Close()

	for {
		select {
		case update, ok := <-c.Updates:
			conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			data, _ := json.Marshal(update)
			if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
				return
			}

		case <-ticker.C:
			conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}

		case <-c.Done:
			return
		}
	}
}

// readPump handles receiving messages from the client
func (c *Client) readPump(hub *Hub, conn *websocket.Conn) {
	defer func() {
		close(c.Done)
		hub.unregister <- c
		conn.Close()
	}()

	conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		var req LocationUpdateRequest
		err := conn.ReadJSON(&req)
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error for client %s: %v", c.ID, err)
			}
			break
		}

		// Update radius if provided
		if req.Radius > 0 {
			c.Radius = req.Radius
		}

		// Update location and broadcast
		hub.UpdateLocation(req.DeviceID, req.UserID, req.Latitude, req.Longitude)
	}
}
