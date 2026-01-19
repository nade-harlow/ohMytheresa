package catalog

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

// MockProductsRepository is a mock implementation of ProductsRepository for testing
type MockProductsRepository struct {
	products []mockProduct
}

type mockProduct struct {
	id         uint
	code       string
	price      decimal.Decimal
	categoryID uint
	category   *mockCategory
	variants   []mockVariant
}

type mockCategory struct {
	id   uint
	code string
	name string
}

type mockVariant struct {
	id        uint
	productID uint
	name      string
	sku       string
	price     decimal.Decimal
}

func NewMockProductsRepository() *MockProductsRepository {
	return &MockProductsRepository{
		products: []mockProduct{
			{
				id:         1,
				code:       "PROD001",
				price:      decimal.NewFromFloat(10.99),
				categoryID: 1,
				category:   &mockCategory{id: 1, code: "CLOTHING", name: "Clothing"},
				variants: []mockVariant{
					{id: 1, productID: 1, name: "Variant A", sku: "SKU001A", price: decimal.NewFromFloat(11.99)},
					{id: 2, productID: 1, name: "Variant B", sku: "SKU001B", price: decimal.Zero},
				},
			},
			{
				id:         2,
				code:       "PROD002",
				price:      decimal.NewFromFloat(12.49),
				categoryID: 2,
				category:   &mockCategory{id: 2, code: "SHOES", name: "Shoes"},
				variants: []mockVariant{
					{id: 3, productID: 2, name: "Variant A", sku: "SKU002A", price: decimal.Zero},
				},
			},
			{
				id:         3,
				code:       "PROD003",
				price:      decimal.NewFromFloat(8.75),
				categoryID: 3,
				category:   &mockCategory{id: 3, code: "ACCESSORIES", name: "Accessories"},
				variants: []mockVariant{
					{id: 4, productID: 3, name: "Variant A", sku: "SKU003A", price: decimal.NewFromFloat(8.99)},
				},
			},
		},
	}
}

func (m *MockProductsRepository) GetAllProducts() ([]models.Product, error) {
	// Not used in current tests
	return nil, nil
}

func (m *MockProductsRepository) ListProducts(offset, limit int, categoryCode *string, priceLessThan *float64) ([]models.Product, int64, error) {
	// Validate pagination
	if offset < 0 {
		offset = 0
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	// Filter products
	var filtered []mockProduct
	for _, p := range m.products {
		if categoryCode != nil && *categoryCode != "" {
			if p.category == nil || p.category.code != *categoryCode {
				continue
			}
		}

		if priceLessThan != nil {
			if p.price.InexactFloat64() >= *priceLessThan {
				continue
			}
		}

		filtered = append(filtered, p)
	}

	total := int64(len(filtered))

	// Apply pagination
	if offset >= len(filtered) {
		return []models.Product{}, total, nil
	}

	end := offset + limit
	if end > len(filtered) {
		end = len(filtered)
	}

	result := make([]models.Product, 0)
	for _, p := range filtered[offset:end] {
		variants := make([]models.Variant, len(p.variants))
		for i, v := range p.variants {
			variants[i] = models.Variant{
				ID:        v.id,
				ProductID: v.productID,
				Name:      v.name,
				SKU:       v.sku,
				Price:     v.price,
			}
		}

		product := models.Product{
			ID:         p.id,
			Code:       p.code,
			Price:      p.price,
			CategoryID: p.categoryID,
			Category: &models.Category{
				ID:   p.category.id,
				Code: p.category.code,
				Name: p.category.name,
			},
			Variants: variants,
		}
		result = append(result, product)
	}

	return result, total, nil
}

func (m *MockProductsRepository) GetProductByCode(code string) (*models.Product, error) {
	for _, p := range m.products {
		if p.code == code {
			variants := make([]models.Variant, len(p.variants))
			for i, v := range p.variants {
				variants[i] = models.Variant{
					ID:        v.id,
					ProductID: v.productID,
					Name:      v.name,
					SKU:       v.sku,
					Price:     v.price,
				}
			}

			product := &models.Product{
				ID:         p.id,
				Code:       p.code,
				Price:      p.price,
				CategoryID: p.categoryID,
				Category: &models.Category{
					ID:   p.category.id,
					Code: p.category.code,
					Name: p.category.name,
				},
				Variants: variants,
			}
			return product, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func TestHandleGet(t *testing.T) {
	mockRepo := NewMockProductsRepository()
	handler := NewCatalogHandler(mockRepo)

	t.Run("retrieve all products without filters", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/catalog", nil)
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))

		var response CatalogResponse
		err := json.Unmarshal(rec.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, int64(3), response.Total)
		assert.Equal(t, 3, len(response.Products))
		assert.Equal(t, 0, response.Offset)
		assert.Equal(t, 10, response.Limit)
	})

	t.Run("pagination with offset", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/catalog?offset=1&limit=2", nil)
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)

		var response CatalogResponse
		err := json.Unmarshal(rec.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, int64(3), response.Total)
		assert.Equal(t, 2, len(response.Products))
		assert.Equal(t, 1, response.Offset)
		assert.Equal(t, 2, response.Limit)
	})

	t.Run("pagination with default limit", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/catalog?offset=0", nil)
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		var response CatalogResponse
		err := json.Unmarshal(rec.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, 10, response.Limit)
	})

	t.Run("pagination limit exceeds maximum", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/catalog?limit=150", nil)
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		var response CatalogResponse
		err := json.Unmarshal(rec.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, 100, response.Limit)
	})

	t.Run("filter by category", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/catalog?category=CLOTHING", nil)
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)

		var response CatalogResponse
		err := json.Unmarshal(rec.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, int64(1), response.Total)
		assert.Equal(t, 1, len(response.Products))
		assert.Equal(t, "PROD001", response.Products[0].Code)
		assert.Equal(t, "Clothing", response.Products[0].Category)
	})

	t.Run("filter by price less than", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/catalog?priceLessThan=10", nil)
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)

		var response CatalogResponse
		err := json.Unmarshal(rec.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, int64(1), response.Total)
		assert.Equal(t, 1, len(response.Products))
		assert.Equal(t, "PROD003", response.Products[0].Code)
	})

	t.Run("filter by category and price", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/catalog?category=SHOES&priceLessThan=13", nil)
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)

		var response CatalogResponse
		err := json.Unmarshal(rec.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, int64(1), response.Total)
		assert.Equal(t, 1, len(response.Products))
		assert.Equal(t, "PROD002", response.Products[0].Code)
	})

	t.Run("invalid offset defaults to 0", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/catalog?offset=invalid", nil)
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		var response CatalogResponse
		err := json.Unmarshal(rec.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, 0, response.Offset)
	})

	t.Run("invalid limit defaults to 10", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/catalog?limit=invalid", nil)
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		var response CatalogResponse
		err := json.Unmarshal(rec.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, 10, response.Limit)
	})

	t.Run("negative limit defaults to 10", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/catalog?limit=-5", nil)
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		var response CatalogResponse
		err := json.Unmarshal(rec.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, 10, response.Limit)
	})

	t.Run("include category in response", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/catalog", nil)
		rec := httptest.NewRecorder()

		handler.HandleGet(rec, req)

		var response CatalogResponse
		err := json.Unmarshal(rec.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.NotEmpty(t, response.Products[0].Category)
	})
}

func TestHandleGetProductDetails(t *testing.T) {
	mockRepo := NewMockProductsRepository()
	handler := NewCatalogHandler(mockRepo)

	t.Run("retrieve product details by code", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/catalog/PROD001", nil)
		req.SetPathValue("code", "PROD001")
		rec := httptest.NewRecorder()

		handler.HandleGetProductDetails(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)

		var response ProductDetailsResponse
		err := json.Unmarshal(rec.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, "PROD001", response.Code)
		assert.Equal(t, 10.99, response.Price)
		assert.Equal(t, "Clothing", response.Category)
		assert.Equal(t, 2, len(response.Variants))
	})

	t.Run("variant inherits product price when not specified", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/catalog/PROD001", nil)
		req.SetPathValue("code", "PROD001")
		rec := httptest.NewRecorder()

		handler.HandleGetProductDetails(rec, req)

		var response ProductDetailsResponse
		err := json.Unmarshal(rec.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, 10.99, response.Variants[1].Price)
	})

	t.Run("variant uses own price when specified", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/catalog/PROD001", nil)
		req.SetPathValue("code", "PROD001")
		rec := httptest.NewRecorder()

		handler.HandleGetProductDetails(rec, req)

		var response ProductDetailsResponse
		err := json.Unmarshal(rec.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, 11.99, response.Variants[0].Price)
	})

	t.Run("product not found", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/catalog/NONEXISTENT", nil)
		req.SetPathValue("code", "NONEXISTENT")
		rec := httptest.NewRecorder()

		handler.HandleGetProductDetails(rec, req)

		assert.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("empty code returns bad request", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/catalog/", nil)
		req.SetPathValue("code", "")
		rec := httptest.NewRecorder()

		handler.HandleGetProductDetails(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}
