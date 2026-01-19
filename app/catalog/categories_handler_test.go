package catalog

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

// MockCategoriesRepository is a mock implementation of CategoriesRepository for testing
type MockCategoriesRepository struct {
	categories []mockCategoryData
}

type mockCategoryData struct {
	id   uint
	code string
	name string
}

func NewMockCategoriesRepository() *MockCategoriesRepository {
	return &MockCategoriesRepository{
		categories: []mockCategoryData{
			{id: 1, code: "CLOTHING", name: "Clothing"},
			{id: 2, code: "SHOES", name: "Shoes"},
			{id: 3, code: "ACCESSORIES", name: "Accessories"},
		},
	}
}

func (m *MockCategoriesRepository) GetAllCategories() ([]models.Category, error) {
	result := make([]models.Category, len(m.categories))
	for i, c := range m.categories {
		result[i] = models.Category{
			ID:   c.id,
			Code: c.code,
			Name: c.name,
		}
	}
	return result, nil
}

func (m *MockCategoriesRepository) CreateCategory(category *models.Category) error {
	// Simulate auto-increment ID
	category.ID = uint(len(m.categories) + 1)
	m.categories = append(m.categories, mockCategoryData{
		id:   category.ID,
		code: category.Code,
		name: category.Name,
	})
	return nil
}

func (m *MockCategoriesRepository) GetCategoryByCode(code string) (*models.Category, error) {
	for _, c := range m.categories {
		if c.code == code {
			return &models.Category{
				ID:   c.id,
				Code: c.code,
				Name: c.name,
			}, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func TestHandleGetCategories(t *testing.T) {
	mockRepo := NewMockCategoriesRepository()
	handler := NewCategoriesHandler(mockRepo)

	t.Run("retrieve all categories", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/categories", nil)
		rec := httptest.NewRecorder()

		handler.HandleGetCategories(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))

		var response CategoriesResponse
		err := json.Unmarshal(rec.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, 3, len(response.Categories))
		assert.Equal(t, "CLOTHING", response.Categories[0].Code)
		assert.Equal(t, "Clothing", response.Categories[0].Name)
	})

	t.Run("categories have correct structure", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/categories", nil)
		rec := httptest.NewRecorder()

		handler.HandleGetCategories(rec, req)

		var response CategoriesResponse
		err := json.Unmarshal(rec.Body.Bytes(), &response)
		assert.NoError(t, err)

		for _, cat := range response.Categories {
			assert.NotZero(t, cat.ID)
			assert.NotEmpty(t, cat.Code)
			assert.NotEmpty(t, cat.Name)
		}
	})
}

func TestHandleCreateCategory(t *testing.T) {
	t.Run("create new category successfully", func(t *testing.T) {
		mockRepo := NewMockCategoriesRepository()
		handler := NewCategoriesHandler(mockRepo)

		body := CategoryResponse{
			Code: "ELECTRONICS",
			Name: "Electronics",
		}
		bodyBytes, _ := json.Marshal(body)

		req := httptest.NewRequest("POST", "/categories", bytes.NewReader(bodyBytes))
		rec := httptest.NewRecorder()

		handler.HandleCreateCategory(rec, req)

		assert.Equal(t, http.StatusCreated, rec.Code)
		assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))

		var response CategoryResponse
		err := json.Unmarshal(rec.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, "ELECTRONICS", response.Code)
		assert.Equal(t, "Electronics", response.Name)
		assert.NotZero(t, response.ID)
	})

	t.Run("missing code field returns bad request", func(t *testing.T) {
		mockRepo := NewMockCategoriesRepository()
		handler := NewCategoriesHandler(mockRepo)

		body := CategoryResponse{
			Name: "Missing Code",
		}
		bodyBytes, _ := json.Marshal(body)

		req := httptest.NewRequest("POST", "/categories", bytes.NewReader(bodyBytes))
		rec := httptest.NewRecorder()

		handler.HandleCreateCategory(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("missing name field returns bad request", func(t *testing.T) {
		mockRepo := NewMockCategoriesRepository()
		handler := NewCategoriesHandler(mockRepo)

		body := CategoryResponse{
			Code: "MISSING_NAME",
		}
		bodyBytes, _ := json.Marshal(body)

		req := httptest.NewRequest("POST", "/categories", bytes.NewReader(bodyBytes))
		rec := httptest.NewRecorder()

		handler.HandleCreateCategory(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("invalid json returns bad request", func(t *testing.T) {
		mockRepo := NewMockCategoriesRepository()
		handler := NewCategoriesHandler(mockRepo)

		req := httptest.NewRequest("POST", "/categories", bytes.NewReader([]byte("invalid json")))
		rec := httptest.NewRecorder()

		handler.HandleCreateCategory(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}
