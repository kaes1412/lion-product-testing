package server

import (
	"lion-product-testing/domain/product"
	usecase "lion-product-testing/usecase/product"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	usecase usecase.ProductUsecase
}

func NewProductHandler(u usecase.ProductUsecase) *ProductHandler {
	return &ProductHandler{usecase: u}
}

func (h *ProductHandler) Create(c *gin.Context) {
	var p product.Product
	if err := c.ShouldBindJSON(&p); err != nil {
		JSONResponse(c, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if err := h.usecase.CreateProduct(c.Request.Context(), &p); err != nil {
		JSONResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	JSONResponse(c, http.StatusCreated, "Product created successfully", p)
}

func (h *ProductHandler) GetAll(c *gin.Context) {
	// Tangkap String Parameters
	filter := product.ProductFilter{
		Name:      c.Query("name"),
		Type:      c.Query("type"),
		StartDate: c.Query("start_date"),
		EndDate:   c.Query("end_date"),
		SortBy:    c.Query("sort_by"),
		SortDir:   c.Query("sort_dir"),
	}

	// Tangkap ID
	if idStr := c.Query("id"); idStr != "" {
		if id, err := strconv.ParseInt(idStr, 10, 64); err == nil {
			filter.ID = id
		}
	}

	// Tangkap Minimum Price
	if minPStr := c.Query("min_price"); minPStr != "" {
		if minP, err := strconv.ParseFloat(minPStr, 64); err == nil {
			filter.MinPrice = minP
		}
	}

	// Tangkap Maximum Price
	if maxPStr := c.Query("max_price"); maxPStr != "" {
		if maxP, err := strconv.ParseFloat(maxPStr, 64); err == nil {
			filter.MaxPrice = maxP
		}
	}

	products, err := h.usecase.GetProducts(c.Request.Context(), filter)
	if err != nil {
		JSONResponse(c, http.StatusInternalServerError, "Failed to fetch products", nil)
		return
	}

	if products == nil {
		products = []product.Product{}
	}

	JSONResponse(c, http.StatusOK, "Success", products)
}
