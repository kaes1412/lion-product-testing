package product

import (
	"context"
	"encoding/json"
	"fmt"
	"lion-product-testing/domain/product"
	rep "lion-product-testing/repository/product"
	"time"

	"github.com/redis/go-redis/v9"
)

type productUsecaseImpl struct {
	repo  rep.ProductRepository
	redis *redis.Client
}

func NewProductUsecase(repo rep.ProductRepository, redisClient *redis.Client) ProductUsecase {
	return &productUsecaseImpl{repo: repo, redis: redisClient}
}

func (u *productUsecaseImpl) CreateProduct(ctx context.Context, p *product.Product) error {
	if err := p.Validate(); err != nil {
		return err
	}
	err := u.repo.Create(ctx, p)
	if err == nil {
		// Invalidate cache setiap ada data baru (opsional namun best practice)
		u.redis.FlushDB(ctx)
	}
	return err
}

func (u *productUsecaseImpl) GetProducts(ctx context.Context, filter product.ProductFilter) ([]product.Product, error) {
	// Buat cache key yang unik berdasarkan SEMUA parameter pencarian
	cacheKey := fmt.Sprintf("products:id:%d:name:%s:type:%s:minP:%.2f:maxP:%.2f:startD:%s:endD:%s:sort:%s:dir:%s",
		filter.ID, filter.Name, filter.Type, filter.MinPrice, filter.MaxPrice, filter.StartDate, filter.EndDate, filter.SortBy, filter.SortDir)

	// 1. Coba ambil dari Redis
	cachedData, err := u.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var products []product.Product
		if json.Unmarshal([]byte(cachedData), &products) == nil {
			return products, nil
		}
	}

	// 2. Jika tidak ada di cache, ambil dari DB
	products, err := u.repo.GetAll(ctx, filter)
	if err != nil {
		return nil, err
	}

	// 3. Simpan hasil DB ke Redis (Cache selama 1 menit)
	if data, err := json.Marshal(products); err == nil {
		u.redis.Set(ctx, cacheKey, data, 1*time.Minute)
	}

	return products, nil
}
