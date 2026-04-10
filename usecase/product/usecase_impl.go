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
		keys, _ := u.redis.Keys(ctx, "products:*").Result()
		if len(keys) > 0 {
			u.redis.Del(ctx, keys...)
		}
	}
	return err
}

func (u *productUsecaseImpl) GetProducts(ctx context.Context, filter product.ProductFilter) ([]product.Product, error) {

	cacheKey := fmt.Sprintf(
		"v1:products:id:%d:name:%s:type:%s:minP:%.2f:maxP:%.2f:startD:%s:endD:%s:sort:%s:dir:%s",
		filter.ID,
		filter.Name,
		filter.Type,
		filter.MinPrice,
		filter.MaxPrice,
		filter.StartDate,
		filter.EndDate,
		filter.SortBy,
		filter.SortDir,
	)

	cachedData, err := u.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var products []product.Product
		if json.Unmarshal([]byte(cachedData), &products) == nil {
			return products, nil
		}
	} else if err != redis.Nil {
		fmt.Println("redis error:", err)
	}

	products, err := u.repo.GetAll(ctx, filter)
	if err != nil {
		return nil, err
	}

	if data, err := json.Marshal(products); err == nil {
		if err := u.redis.Set(ctx, cacheKey, data, 1*time.Minute).Err(); err != nil {
			fmt.Println("failed to set cache:", err)
		}
	}

	return products, nil
}
