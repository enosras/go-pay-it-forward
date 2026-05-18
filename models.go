package main

import (
	"sync"
	"time"
)

// LocationUpdate represents a location update from a device
type LocationUpdate struct {
	DeviceID  string    `json:"device_id"`
	UserID    string    `json:"user_id"`
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	Timestamp time.Time `json:"timestamp"`
}

// Client represents a connected WebSocket client
type Client struct {
	ID        string
	UserID    string
	Latitude  float64
	Longitude float64
	Radius    float64 // Per-client radius in kilometers
	Updates   chan LocationUpdate
	Done      chan struct{}
}

// Hub manages all connected clients and broadcasts location updates
type Hub struct {
	clients       map[string]*Client
	broadcast     chan LocationUpdate
	register      chan *Client
	unregister    chan *Client
	mu            sync.RWMutex
	DefaultRadius float64 // Default radius in kilometers
}

// LocationUpdateRequest represents incoming location data
type LocationUpdateRequest struct {
	DeviceID  string  `json:"device_id"`
	UserID    string  `json:"user_id"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Radius    float64 `json:"radius,omitempty"` // Optional per-client radius
}

// NearbyClient represents a client in the nearby response
type NearbyClient struct {
	ID        string  `json:"id"`
	UserID    string  `json:"user_id"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Distance  float64 `json:"distance"` // Distance in kilometers
}

// ClientListResponse for dashboard
type ClientListResponse struct {
	Count   int            `json:"count"`
	Clients []NearbyClient `json:"clients"`
}
