package handler

import (
	"net/http"
	"strconv"

	"github.com/gouravg8/go-ecom/internal/models"
	"github.com/gouravg8/go-ecom/internal/service"
	"github.com/labstack/echo/v4"
)

type ProductHandler struct {
	service *service.ProductService
}

func NewProductHandler(service *service.ProductService) *ProductHandler {
	return &ProductHandler{service: service}
}

func (h *ProductHandler) ListAllProduct(c echo.Context) error {
	pageStr := c.QueryParam("page")
	sizeStr := c.QueryParam("size")

	size, sizeErr := strconv.Atoi(sizeStr)
	if sizeErr != nil {
		return c.JSON(http.StatusBadRequest, "size must be number")
	}

	page, pageErr := strconv.Atoi(pageStr)
	if pageErr != nil {
		return c.JSON(http.StatusBadRequest, "page must be number")
	}

	products, err := h.service.GetProductList(size, page)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, products)
}

func (h *ProductHandler)CreateProduct(c echo.Context)error{
	req:=new(models.Product)
	if err:=c.Bind(req);err!=nil{
		return c.JSON(http.StatusBadRequest,map[string]string{"error":"invalid request"})
	}
	
	product,err:=h.service.CreateProduct(models.Product{req...})
}
