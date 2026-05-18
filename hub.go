// package main
//
// import (
// 	"log"
// 	"math"
// 	"sync"
// 	"time"
// )
//
// // NewHub creates a new Hub instance
// func NewHub(defaultRadius float64) *Hub {
// 	return &Hub{
// 		clients:       make(map[string]*Client),
// 		broadcast:     make(chan LocationUpdate, 256),
// 		register:      make(chan *Client, 256),
// 		unregister:    make(chan *Client, 256),
// 		DefaultRadius: defaultRadius,
// 	}
// }
//
// // Run starts the hub's main event loop
// func (h *Hub) Run() {
// 	for {
// 		select {
// 		case client := <-h.register:
// 			h.registerClient(client)
// 		case client := <-h.unregister:
// 			h.unregisterClient(client)
// 		case update := <-h.broadcast:
// 			h.broadcastLocation(update)
// 		}
// 	}
// }
//
// // registerClient adds a client to the hub
// func (h *Hub) registerClient(client *Client) {
// 	h.mu.Lock()
// 	defer h.mu.Unlock()
//
// 	// Set default radius if not specified
// 	if client.Radius == 0 {
// 		client.Radius = h.DefaultRadius
// 	}
//
// 	h.clients[client.ID] = client
// 	log.Printf("Client registered: %s (UserID: %s, Radius: %.2f km)", client.ID, client.UserID, client.Radius)
// }
//
// // unregisterClient removes a client from the hub
// func (h *Hub) unregisterClient(client *Client) {
// 	h.mu.Lock()
// 	_, ok := h.clients[client.ID]
// 	if !ok {
// 		h.mu.Unlock()
// 		return
// 	}
// 	delete(h.clients, client.ID)
// 	h.mu.Unlock()
//
// 	close(client.Updates)
// 	log.Printf("Client unregistered: %s", client.ID)
// }
//
// // UpdateLocation updates a client's location and broadcasts to nearby clients
// func (h *Hub) UpdateLocation(deviceID, userID string, lat, lon float64) {
// 	h.mu.Lock()
// 	client, ok := h.clients[deviceID]
// 	h.mu.Unlock()
//
// 	if !ok {
// 		// Create temporary update for broadcasting even if client not registered
// 		update := LocationUpdate{
// 			DeviceID:  deviceID,
// 			UserID:    userID,
// 			Latitude:  lat,
// 			Longitude: lon,
// 			Timestamp: time.Now(),
// 		}
// 		select {
// 		case h.broadcast <- update:
// 		default:
// 			log.Println("Broadcast channel full, dropping update")
// 		}
// 		return
// 	}
//
// 	client.Latitude = lat
// 	client.Longitude = lon
//
// 	update := LocationUpdate{
// 		DeviceID:  deviceID,
// 		UserID:    userID,
// 		Latitude:  lat,
// 		Longitude: lon,
// 		Timestamp: time.Now(),
// 	}
//
// 	select {
// 	case h.broadcast <- update:
// 	default:
// 		log.Println("Broadcast channel full, dropping update")
// 	}
// }
//
// // broadcastLocation sends location updates to clients within radius
// func (h *Hub) broadcastLocation(update LocationUpdate) {
// 	h.mu.RLock()
// 	defer h.mu.RUnlock()
//
// 	for _, client := range h.clients {
// 		// Check if update is within client's radius
// 		distance := haversine(client.Latitude, client.Longitude, update.Latitude, update.Longitude)
// 		if distance <= client.Radius {
// 			select {
// 			case client.Updates <- update:
// 			default:
// 				log.Printf("Client %s updates channel full", client.ID)
// 			}
// 		}
// 	}
// }
//
// // GetNearbyClients returns all clients within a given radius from a location
// func (h *Hub) GetNearbyClients(lat, lon, radius float64) []NearbyClient {
// 	h.mu.RLock()
// 	defer h.mu.RUnlock()
//
// 	var nearby []NearbyClient
// 	for _, client := range h.clients {
// 		distance := haversine(lat, lon, client.Latitude, client.Longitude)
// 		if distance <= radius {
// 			nearby = append(nearby, NearbyClient{
// 				ID:        client.ID,
// 				UserID:    client.UserID,
// 				Latitude:  client.Latitude,
// 				Longitude: client.Longitude,
// 				Distance:  distance,
// 			})
// 		}
// 	}
// 	return nearby
// }
//
// // GetAllClients returns all registered clients
// func (h *Hub) GetAllClients() []NearbyClient {
// 	h.mu.RLock()
// 	defer h.mu.RUnlock()
//
// 	var clients []NearbyClient
// 	for _, client := range h.clients {
// 		clients = append(clients, NearbyClient{
// 			ID:        client.ID,
// 			UserID:    client.UserID,
// 			Latitude:  client.Latitude,
// 			Longitude: client.Longitude,
// 			Distance:  0,
// 		})
// 	}
// 	return clients
// }
//
// // haversine calculates the great circle distance between two points on Earth
// // Returns distance in kilometers
// func haversine(lat1, lon1, lat2, lon2 float64) float64 {
// 	const R = 6371 // Earth's radius in kilometers
//
// 	dLat := toRad(lat2 - lat1)
// 	dLon := toRad(lon2 - lon1)
//
// 	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
// 		math.Cos(toRad(lat1))*math.Cos(toRad(lat2))*
// 			math.Sin(dLon/2)*math.Sin(dLon/2)
//
// 	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
// 	return R * c
// }
//
// func toRad(deg float64) float64 {
// 	return deg * math.Pi / 180
// }

// second version /// ///
package main

import (
	"log"
	"math"
	"time"
)

// NewHub creates a new Hub instance
func NewHub(defaultRadius float64) *Hub {
	return &Hub{
		clients:       make(map[string]*Client),
		broadcast:     make(chan LocationUpdate, 256),
		register:      make(chan *Client, 256),
		unregister:    make(chan *Client, 256),
		DefaultRadius: defaultRadius,
	}
}

// Run starts the hub's main event loop
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.registerClient(client)
		case client := <-h.unregister:
			h.unregisterClient(client)
		case update := <-h.broadcast:
			h.broadcastLocation(update)
		}
	}
}

// registerClient adds a client to the hub
func (h *Hub) registerClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	// Set default radius if not specified
	if client.Radius == 0 {
		client.Radius = h.DefaultRadius
	}

	h.clients[client.ID] = client
	log.Printf("Client registered: %s (UserID: %s, Radius: %.2f km)", client.ID, client.UserID, client.Radius)
}

// unregisterClient removes a client from the hub
func (h *Hub) unregisterClient(client *Client) {
	h.mu.Lock()
	_, ok := h.clients[client.ID]
	if !ok {
		h.mu.Unlock()
		return
	}
	delete(h.clients, client.ID)
	h.mu.Unlock()

	close(client.Updates)
	log.Printf("Client unregistered: %s", client.ID)
}

// UpdateLocation updates a client's location and broadcasts to nearby clients
func (h *Hub) UpdateLocation(deviceID, userID string, lat, lon float64) {
	h.mu.Lock()
	client, ok := h.clients[deviceID]
	h.mu.Unlock()

	if !ok {
		// Create temporary update for broadcasting even if client not registered
		update := LocationUpdate{
			DeviceID:  deviceID,
			UserID:    userID,
			Latitude:  lat,
			Longitude: lon,
			Timestamp: time.Now(),
		}
		select {
		case h.broadcast <- update:
		default:
			log.Println("Broadcast channel full, dropping update")
		}
		return
	}

	client.Latitude = lat
	client.Longitude = lon

	update := LocationUpdate{
		DeviceID:  deviceID,
		UserID:    userID,
		Latitude:  lat,
		Longitude: lon,
		Timestamp: time.Now(),
	}

	select {
	case h.broadcast <- update:
	default:
		log.Println("Broadcast channel full, dropping update")
	}
}

// broadcastLocation sends location updates to clients within radius
func (h *Hub) broadcastLocation(update LocationUpdate) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, client := range h.clients {
		// Check if update is within client's radius
		distance := haversine(client.Latitude, client.Longitude, update.Latitude, update.Longitude)
		if distance <= client.Radius {
			select {
			case client.Updates <- update:
			default:
				log.Printf("Client %s updates channel full", client.ID)
			}
		}
	}
}

// GetNearbyClients returns all clients within a given radius from a location
func (h *Hub) GetNearbyClients(lat, lon, radius float64) []NearbyClient {
	h.mu.RLock()
	defer h.mu.RUnlock()

	var nearby []NearbyClient
	for _, client := range h.clients {
		distance := haversine(lat, lon, client.Latitude, client.Longitude)
		if distance <= radius {
			nearby = append(nearby, NearbyClient{
				ID:        client.ID,
				UserID:    client.UserID,
				Latitude:  client.Latitude,
				Longitude: client.Longitude,
				Distance:  distance,
			})
		}
	}
	return nearby
}

// GetAllClients returns all registered clients
func (h *Hub) GetAllClients() []NearbyClient {
	h.mu.RLock()
	defer h.mu.RUnlock()

	var clients []NearbyClient
	for _, client := range h.clients {
		clients = append(clients, NearbyClient{
			ID:        client.ID,
			UserID:    client.UserID,
			Latitude:  client.Latitude,
			Longitude: client.Longitude,
			Distance:  0,
		})
	}
	return clients
}

// haversine calculates the great circle distance between two points on Earth
// Returns distance in kilometers
func haversine(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371 // Earth's radius in kilometers

	dLat := toRad(lat2 - lat1)
	dLon := toRad(lon2 - lon1)

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(toRad(lat1))*math.Cos(toRad(lat2))*
			math.Sin(dLon/2)*math.Sin(dLon/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return R * c
}

func toRad(deg float64) float64 {
	return deg * math.Pi / 180
}
