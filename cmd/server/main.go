package main

import (
	"log"
	"net/http"

	"github.com/gouravg8/go-ecom/internal/handler"
	"github.com/gouravg8/go-ecom/internal/models"
	"github.com/gouravg8/go-ecom/internal/repository"
	"github.com/gouravg8/go-ecom/internal/service"
	"github.com/labstack/echo/v4"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	dsn := "host=localhost user=postgres password=pass dbname=goecom port=5432"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect db", err)
	}

	migrationErr := db.AutoMigrate(&models.User{})
	if migrationErr != nil {
		log.Fatalf("Migratino failed %v", migrationErr)
	} else {
		log.Println("Migration ran successfully!")
	}

	userRepo := repository.NewUserRepo(db)
	userService := service.NewService(userRepo)
	userHandler := handler.NewHandler(userService)

	
	productRepo:= repository.NewProductRepo(db)
	productService := service.NewProductService(productRepo)
	productHandler := handler.NewProductHandler(productService)

	
	e := echo.New()
	e.GET("/", func(c echo.Context) error {
		return c.String(http.StatusOK, "hellow world!")
	})

	e.POST("/register", userHandler.Register)
	e.POST("/login", userHandler.Login)

	api := e.Group("/api")
	
	product := api.Group("/product")
	product.GET("/list", productHandler.ListAllProduct)
	product.POST("/create", productHandler.)

	e.Logger.Fatal(e.Start(":1233"))
}
