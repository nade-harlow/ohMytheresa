package models

import (
	"gorm.io/gorm"
)

type ProductsRepository struct {
	db *gorm.DB
}

func NewProductsRepository(db *gorm.DB) *ProductsRepository {
	return &ProductsRepository{
		db: db,
	}
}

// GetAllProducts retrieves all products with their variants and categories.
func (r *ProductsRepository) GetAllProducts() ([]Product, error) {
	var products []Product
	if err := r.db.Preload("Category").Preload("Variants").Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}

// ListProducts retrieves products with pagination and filtering support.
// Offset: starting position (default 0)
// Limit: number of records to return (default 10, max 100, min 1)
// CategoryCode: filter by category code (optional)
// PriceLessThan: filter by price less than this value (optional)
func (r *ProductsRepository) ListProducts(offset, limit int, categoryCode *string, priceLessThan *float64) ([]Product, int64, error) {
	if offset < 0 {
		offset = 0
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	query := r.db.Preload("Category").Preload("Variants")

	if categoryCode != nil && *categoryCode != "" {
		query = query.Joins("JOIN categories ON products.category_id = categories.id").
			Where("categories.code = ?", *categoryCode)
	}

	if priceLessThan != nil {
		query = query.Where("price < ?", *priceLessThan)
	}

	var total int64
	if err := query.Model(&Product{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var products []Product
	if err := query.Offset(offset).Limit(limit).Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

// GetProductByCode retrieves a product by its code with variants and category.
func (r *ProductsRepository) GetProductByCode(code string) (*Product, error) {
	var product Product
	if err := r.db.Preload("Category").Preload("Variants").Where("code = ?", code).First(&product).Error; err != nil {
		return nil, err
	}
	return &product, nil
}
