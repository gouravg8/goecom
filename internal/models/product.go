package models

type Product struct {
	Id          int    `json:"id" gorm:"primary_key"`
	Name        string `json:"name"`
	Description string `json:"description"`
	ImageUrl    string `json:"image_url"`
	Price       int    `json:"price"`
	Stock       int    `json:"stock"`
	Active      bool   `json:"active"`
}
