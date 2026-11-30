package domain

import "time"

// RestaurantTable represents a physical table in the restaurant.
// Status is derived from the table's orders and flags, it is never stored.
type RestaurantTable struct {
	ID         string    `json:"id"`
	Number     int       `json:"number"`
	Capacity   int       `json:"capacity"`
	Status     string    `json:"status"` // available | occupied | billing | reserved | disabled
	IsReserved bool      `json:"is_reserved"`
	IsDisabled bool      `json:"is_disabled"`
	CreatedAt  time.Time `json:"created_at"`
}
