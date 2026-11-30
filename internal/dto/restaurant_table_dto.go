package dto

// CreateRestaurantTableRequest is the request body for creating a table
type CreateRestaurantTableRequest struct {
	Number   int `json:"number" binding:"required"`
	Capacity int `json:"capacity" binding:"required"`
}

// UpdateRestaurantTableRequest is the request body for updating a table
type UpdateRestaurantTableRequest struct {
	Number   int `json:"number" binding:"required"`
	Capacity int `json:"capacity" binding:"required"`
}

// UpdateTableFlagsRequest sets the reserved and/or disabled flag.
// A missing field leaves that flag unchanged.
type UpdateTableFlagsRequest struct {
	Reserved *bool `json:"reserved"`
	Disabled *bool `json:"disabled"`
}

// RestaurantTableResponse is the API response for a table.
// Status is derived from the table's orders and flags.
type RestaurantTableResponse struct {
	ID         string `json:"id"`
	Number     int    `json:"number"`
	Capacity   int    `json:"capacity"`
	Status     string `json:"status"`
	IsReserved bool   `json:"is_reserved"`
	IsDisabled bool   `json:"is_disabled"`
	CreatedAt  string `json:"created_at"`
}
