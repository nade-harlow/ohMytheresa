package catalog

import (
	"net/http"

	"github.com/mytheresa/go-hiring-challenge/app/api"
)

// VariantResponse represents a product variant in the response.
type VariantResponse struct {
	Name  string  `json:"name"`
	SKU   string  `json:"sku"`
	Price float64 `json:"price"`
}

// ProductDetailsResponse represents detailed product information.
type ProductDetailsResponse struct {
	Code     string            `json:"code"`
	Price    float64           `json:"price"`
	Category string            `json:"category"`
	Variants []VariantResponse `json:"variants"`
}

// HandleGetProductDetails retrieves a product by code with its variants and category.
func (h *CatalogHandler) HandleGetProductDetails(w http.ResponseWriter, r *http.Request) {
	// Extract product code from URL path
	code := r.PathValue("code")
	if code == "" {
		api.ErrorResponse(w, http.StatusBadRequest, "Product code is required")
		return
	}

	// Fetch product from repository
	product, err := h.repo.GetProductByCode(code)
	if err != nil {
		api.ErrorResponse(w, http.StatusNotFound, "Product not found")
		return
	}

	// Build variants response
	variants := make([]VariantResponse, 0, len(product.Variants))
	for _, v := range product.Variants {
		// Use product price if variant price is nil
		variantPrice := product.Price.InexactFloat64()
		if !v.Price.IsZero() {
			variantPrice = v.Price.InexactFloat64()
		}

		variants = append(variants, VariantResponse{
			Name:  v.Name,
			SKU:   v.SKU,
			Price: variantPrice,
		})
	}

	// Build category name
	categoryName := ""
	if product.Category != nil {
		categoryName = product.Category.Name
	}

	response := ProductDetailsResponse{
		Code:     product.Code,
		Price:    product.Price.InexactFloat64(),
		Category: categoryName,
		Variants: variants,
	}

	api.OKResponse(w, response)
}
