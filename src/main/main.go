package main

import (
	"github.com/gin-gonic/gin"
	"github.com/yourusername/client-api/src/controller"
	"github.com/yourusername/client-api/src/service"
	"github.com/yourusername/client-api/src/repository"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	router := gin.Default()

	db, err := gorm.Open(sqlite.Open("clients.db"), &gorm.Config{})
	if err!= nil {
	panic("failed to connect database")
	}

	repository := repository.ClientRepository{db: db}
	service := service.ClientService{repository: repository}
	controller := controller.ClientController{service: service}

	clientGroup := router.Group("/clients")
	{
		clientGroup.POST("/", controller.CreateClient)
		clientGroup.GET("/:id", controller.GetClient)
		clientGroup.PUT("/:id", controller.UpdateClient)
		clientGroup.DELETE("/:id", controller.DeleteClient)
	}

	router.Run(":8080")
}