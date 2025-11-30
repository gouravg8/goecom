package repository

import (
	"github.com/gouravg8/go-ecom/internal/models"
	"gorm.io/gorm"
)

type ProductRepo struct {
	db *gorm.DB
}

func NewProductRepo(db *gorm.DB) *ProductRepo {
	return &ProductRepo{db: db}
}

func (r *ProductRepo) Create(product *models.Product) error {
	return r.db.Create(product).Error
}

func (r *ProductRepo) FindProductById(id int) (*models.Product, error) {
	var product models.Product
	err := r.db.Where("id = ?", id).First(&product).Error
	if err != nil {
		return nil, err
	}

	return &product, nil
}

func (r *ProductRepo) GetProductList(size, page int) ([]models.Product, error) {
	var products []models.Product
	result := r.db.Limit(size).Offset(size * page).Find(&products)
	if result.Error != nil {
		return nil, result.Error
	}
	return products, nil
}

func (r *ProductRepo) UpdateProductById(id int, newProduct models.Product) (*models.Product, error) {
	var product models.Product
	err := r.db.Model(&product).Updates(map[string]interface{}{
		"Name":        newProduct.Name,
		"Description": newProduct.Description,
		"ImageUrl":    newProduct.ImageUrl,
		"Price":       newProduct.Price,
		"Stock":       newProduct.Stock,
		"Active":      newProduct.Active,
	}).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *ProductRepo) DeleteProductById(id int) (string, error) {
	err := r.db.Where("id = ?", id).Delete(&models.Product{}).Error
	if err != nil {
		return "", err
	}

	return "Product Deleteted successfully", nil
}
