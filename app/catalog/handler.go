package catalog

import (
	"net/http"
	"strconv"

	"github.com/mytheresa/go-hiring-challenge/app/api"
	"github.com/mytheresa/go-hiring-challenge/models"
)

// ProductsRepository defines the interface for product database operations
type ProductsRepository interface {
	ListProducts(offset, limit int, categoryCode *string, priceLessThan *float64) ([]models.Product, int64, error)
	GetProductByCode(code string) (*models.Product, error)
}

// ProductResponse represents a product in the catalog response.
type ProductResponse struct {
	Code     string  `json:"code"`
	Price    float64 `json:"price"`
	Category string  `json:"category"`
}

// CatalogResponse represents the catalog response with pagination info.
type CatalogResponse struct {
	Products []ProductResponse `json:"products"`
	Total    int64             `json:"total"`
	Offset   int               `json:"offset"`
	Limit    int               `json:"limit"`
}

// CatalogHandler handles catalog-related HTTP requests.
type CatalogHandler struct {
	repo ProductsRepository
}

// NewCatalogHandler creates a new CatalogHandler instance.
func NewCatalogHandler(r ProductsRepository) *CatalogHandler {
	return &CatalogHandler{
		repo: r,
	}
}

// HandleGet retrieves products with optional pagination and filtering.
// Query parameters:
//   - offset: starting position (default 0)
//   - limit: number of records to return (default 10, max 100, min 1)
//   - category: filter by category code (optional)
//   - priceLessThan: filter by price less than this value (optional)
func (h *CatalogHandler) HandleGet(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	offset := 0
	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if val, err := strconv.Atoi(offsetStr); err == nil && val >= 0 {
			offset = val
		}
	}

	limit := 10
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if val, err := strconv.Atoi(limitStr); err == nil && val > 0 {
			limit = val
			if limit > 100 {
				limit = 100
			}
		}
	}

	var categoryCode *string
	if cat := r.URL.Query().Get("category"); cat != "" {
		categoryCode = &cat
	}

	var priceLessThan *float64
	if priceStr := r.URL.Query().Get("priceLessThan"); priceStr != "" {
		if price, err := strconv.ParseFloat(priceStr, 64); err == nil && price > 0 {
			priceLessThan = &price
		}
	}

	// Fetch products from repository
	products, total, err := h.repo.ListProducts(offset, limit, categoryCode, priceLessThan)
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Map response
	productResponses := make([]ProductResponse, len(products))
	for i, p := range products {
		categoryName := ""
		if p.Category != nil {
			categoryName = p.Category.Name
		}
		productResponses[i] = ProductResponse{
			Code:     p.Code,
			Price:    p.Price.InexactFloat64(),
			Category: categoryName,
		}
	}

	response := CatalogResponse{
		Products: productResponses,
		Total:    total,
		Offset:   offset,
		Limit:    limit,
	}

	api.OKResponse(w, response)
}
