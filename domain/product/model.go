package product

import "time"

type Product struct {
	ID        int64       `json:"id"`
	Name      string      `json:"name"`
	Type      ProductType `json:"type"`
	Price     float64     `json:"price"`
	CreatedAt time.Time   `json:"created_at"`
}

type ProductFilter struct {
	ID        int64
	Name      string
	Type      string
	MinPrice  float64
	MaxPrice  float64
	StartDate string
	EndDate   string
	SortBy    string
	SortDir   string
}
