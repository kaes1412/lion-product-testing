package product

import (
	"context"
	"database/sql"
	"fmt"
	"lion-product-testing/domain/product"
)

type productRepoImpl struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) ProductRepository {
	return &productRepoImpl{db: db}
}

func (r *productRepoImpl) Create(ctx context.Context, p *product.Product) error {
	query := "INSERT INTO products (name, type, price) VALUES (?, ?, ?)"
	res, err := r.db.ExecContext(ctx, query, p.Name, p.Type, p.Price)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err == nil {
		p.ID = id
	}
	return err
}

func (r *productRepoImpl) GetAll(ctx context.Context, f product.ProductFilter) ([]product.Product, error) {
	query := "SELECT id, name, type, price, created_at FROM products WHERE 1=1"
	var args []interface{}

	// Logika Pencarian & Filter [cite: 5, 6]
	if f.ID > 0 {
		query += " AND id = ?"
		args = append(args, f.ID)
	}
	if f.Name != "" {
		query += " AND name LIKE ?"
		args = append(args, "%"+f.Name+"%")
	}
	if f.Type != "" {
		query += " AND type = ?"
		args = append(args, f.Type)
	}

	// Tambahan Filter Harga & Tanggal
	if f.MinPrice > 0 {
		query += " AND price >= ?"
		args = append(args, f.MinPrice)
	}
	if f.MaxPrice > 0 {
		query += " AND price <= ?"
		args = append(args, f.MaxPrice)
	}
	if f.StartDate != "" {
		query += " AND DATE(created_at) >= ?"
		args = append(args, f.StartDate)
	}
	if f.EndDate != "" {
		query += " AND DATE(created_at) <= ?"
		args = append(args, f.EndDate)
	}

	// Logika Sorting
	sortCol := "created_at" // Default: tanggal
	switch f.SortBy {
	case "harga":
		sortCol = "price"
	case "nama":
		sortCol = "name"
	case "tanggal":
		sortCol = "created_at"
	}

	sortDir := "DESC"
	if f.SortDir == "asc" {
		sortDir = "ASC"
	}

	query += fmt.Sprintf(" ORDER BY %s %s", sortCol, sortDir)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []product.Product
	for rows.Next() {
		var p product.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Type, &p.Price, &p.CreatedAt); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}
