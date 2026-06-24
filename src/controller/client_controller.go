package controller

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"github.com/yourusername/client-api/src/service"
	"github.com/yourusername/client-api/src/dto"
)

type ClientController struct {
	service service.ClientService
}

func (cc *ClientController) CreateClient(c *gin.Context) {
	var clientDTO dto.CreateClientDTO
	if err := c.ShouldBindJSON(&clientDTO); err!= nil {
	c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	return
	}
	client, err := cc.service.CreateClient(clientDTO)
	if err!= nil {
	c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	return
	}
	c.JSON(http.StatusCreated, client)
}

func (cc *ClientController) GetClient(c *gin.Context) {
	id := c.Param("id")
	client, err := cc.service.GetClient(id)
	if err!= nil {
	c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	return
	}
	c.JSON(http.StatusOK, client)
}

func (cc *ClientController) UpdateClient(c *gin.Context) {
	id := c.Param("id")
	var clientDTO dto.UpdateClientDTO
	if err := c.ShouldBindJSON(&clientDTO); err!= nil {
	c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	return
	}
	client, err := cc.service.UpdateClient(id, clientDTO)
	if err!= nil {
	c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	return
	}
	c.JSON(http.StatusOK, client)
}

func (cc *ClientController) DeleteClient(c *gin.Context) {
	id := c.Param("id")
	if err := cc.service.DeleteClient(id); err!= nil {
	c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	return
	}
	c.Status(http.StatusNoContent)
}