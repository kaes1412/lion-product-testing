package product

import (
	"context"
	"lion-product-testing/domain/product"
)

type ProductRepository interface {
	Create(ctx context.Context, p *product.Product) error
	GetAll(ctx context.Context, filter product.ProductFilter) ([]product.Product, error)
}
