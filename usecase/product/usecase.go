package product

import (
	"context"
	"lion-product-testing/domain/product"
)

type ProductUsecase interface {
	CreateProduct(ctx context.Context, p *product.Product) error
	GetProducts(ctx context.Context, filter product.ProductFilter) ([]product.Product, error)
}
