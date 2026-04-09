package product

import "time"

type Product struct {
	ID        int64       `json:"id"`
	Name      string      `json:"name"`
	Type      ProductType `json:"type"`
	Price     float64     `json:"price"`
	CreatedAt time.Time   `json:"created_at"`
}

// Struct untuk menampung Query Params secara lengkap
type ProductFilter struct {
	ID        int64
	Name      string
	Type      string
	MinPrice  float64 // Filter minimum harga
	MaxPrice  float64 // Filter maksimum harga
	StartDate string  // Filter tanggal awal (format: YYYY-MM-DD)
	EndDate   string  // Filter tanggal akhir (format: YYYY-MM-DD)
	SortBy    string  // date, price, name
	SortDir   string  // asc, desc
}
