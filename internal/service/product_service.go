package service

import (
	"fmt"

	"github.com/gouravg8/go-ecom/internal/models"
	"github.com/gouravg8/go-ecom/internal/repository"
)

type ProductService struct {
	repo *repository.ProductRepo
}

func NewProductService(repo *repository.ProductRepo) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) GetProductList(size, page int) ([]models.Product, error) {
	products, err := s.repo.GetProductList(size, page)
	if err != nil {
		return nil, err
	}
	return products, nil
}

func (s *ProductService) CreateProduct(product models.Product) (*models.Product, error) {
	if product.Name == "" || product.Price == 0 || product.Stock == 0 {
		return nil, fmt.Errorf("Product name, price and stock is required")
	}

	alreadyProduct, err := s.repo.FindProductById(product.Id)
	if err == nil && alreadyProduct != nil {
		return nil, fmt.Errorf("product already exits")
	}

	if err := s.repo.Create(&product); err != nil {
		return nil, err
	}

	return &product, nil
}
