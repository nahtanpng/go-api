package main

import (
	"go-api/controllers"
	"go-api/db"
	"go-api/repositories"
	"go-api/usecases"

	"github.com/gin-gonic/gin"
)

func main() {
	server := gin.Default()

	dbConnection, error := db.ConnectDB()

	if error != nil {
		panic(error)
	}

	ProductRepository := repositories.NewProductRepository(dbConnection)
	ProductUseCase := usecases.NewProductUseCase(ProductRepository)
	ProductController := controllers.NewProductController(ProductUseCase)

	server.GET("/ping", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{
			"message": "pong",
		})
	})

	server.GET("/products", ProductController.GetProducts)
	server.POST("/products", ProductController.CreateProduct)
	server.GET("/products/:id", ProductController.GetProductById)

	server.Run(":8000")
}
