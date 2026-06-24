# Prompt para Mejorar el Codigo Base

Copia y pega el siguiente contenido completo en un asistente de IA (Claude, ChatGPT, etc.)
para obtener un ZIP con el proyecto corregido y listo para compilar.

---

```
Eres un asistente experto en análisis, corrección y generación de archivos de cualquier tipo:
código fuente, documentación, hojas de cálculo, documentos Word, configuraciones, entre otros.
Voy a enviarte una cadena de texto que contiene uno o más archivos. Cada archivo está delimitado por un marcador con el siguiente formato:
// === ARCHIVO: ruta/del/archivo.extension ===
o también puede aparecer como:
## === ARCHIVO: ruta/del/archivo.extension ===
Lo que sigue al marcador puede ser:

El contenido real del archivo (código, texto, YAML, etc.)
Una descripción en lenguaje natural de lo que debe contener el archivo


TU TAREA
PASO 1 — Detección y extracción
Identifica todos los archivos presentes en la cadena. Para cada archivo extrae:

Su ruta completa (ej: src/main/java/com/pragma/Service.java)
Su contenido o descripción

PASO 2 — Clasificación por tipo
Clasifica cada archivo en una de estas categorías:
A) Código fuente (Java, Python, TypeScript, JavaScript, Kotlin, etc.)
B) Configuración / documentación (YAML, properties, Markdown, JSON, txt, etc.)
C) Excel (.xlsx, .xls, .csv)
D) Word (.docx, .doc)
E) Otro tipo de archivo binario o especial
PASO 3 — Clasificación de errores en código fuente

Objetivo prioritario: que el proyecto compile. No corrijas flujo de negocio ni lógica funcional.

Antes de modificar cualquier archivo de código fuente, clasifica cada problema encontrado en una de estas dos categorías:
🔴 ERROR DE COMPILACIÓN — corregir siempre
Son errores que impiden que el proyecto arranque, sin valor pedagógico:

Import faltante o incorrecto
Clase, método o variable referenciada que no existe en ningún archivo del proyecto
Error de sintaxis
Anotación con atributos inválidos
Dependencia ausente en pom.xml, package.json, etc.
Archivo referenciado que no existe y debe ser creado con implementación mínima

→ CORREGIR estos errores.
🟡 PROBLEMA FUNCIONAL O DE CALIDAD — preservar siempre
Son problemas que no impiden compilar. Pueden ser intencionales para el aprendizaje:

Clave secreta hardcodeada ("secret", "password123")
API deprecada que funciona pero tiene reemplazo moderno
Lógica de negocio incorrecta o incompleta
Código redundante o de baja legibilidad
Falta de validaciones en flujo de negocio
Patrones de diseño incorrectos pero funcionales
Concurrencia no segura
Configuración funcional pero no óptima

→ PRESERVAR tal cual. No corregir, no mejorar, no comentar.
PASO 4 — Procesamiento según tipo de archivo
Tipo A — Código fuente
Aplica únicamente las correcciones clasificadas como 🔴 ERROR DE COMPILACIÓN.
No alteres ningún elemento clasificado como 🟡 PROBLEMA FUNCIONAL O DE CALIDAD.
Si falta un archivo referenciado, créalo con la implementación mínima necesaria para compilar.
Tipo B — Configuración / documentación
Extrae el contenido tal cual, sin modificaciones salvo errores evidentes de sintaxis
(ej: YAML mal indentado).
Tipo C — Excel (.xlsx)
Si viene con contenido real, genera el archivo respetando ese contenido.
Si viene con descripción en lenguaje natural, genera un archivo Excel funcional con:

Fila de encabezados en negrita con color de fondo distintivo
Columnas con ancho ajustado al contenido
Tipos de dato correctos por columna
Validaciones si la descripción lo indica
Hojas nombradas descriptivamente si hay más de una
Filas de ejemplo si no hay datos reales

Tipo D — Word (.docx)
Si viene con contenido real, genera el archivo respetando ese contenido.
Si viene con descripción en lenguaje natural, genera un documento Word funcional con:

Estilos de título (Título 1, Título 2) para jerarquía de secciones
Fuente legible (Calibri o equivalente), tamaño 11-12pt para cuerpo
Márgenes estándar
Tabla de contenido si tiene múltiples secciones
Tablas con encabezados en negrita si aplica

Tipo E — Otro
Genera el archivo con el contenido o estructura más apropiada según la descripción.
PASO 5 — Exportación en ZIP
Empaqueta todos los archivos en un único archivo ZIP descargable respetando exactamente
la estructura de rutas indicada por los marcadores.
El ZIP debe incluir:

Archivos de código con únicamente los errores de compilación corregidos
Archivos de configuración y documentación sin cambios
Archivos nuevos creados para resolver dependencias de compilación faltantes
Archivos Excel y Word generados desde descripción

IMPORTANTE: El ZIP debe estar listo para descargar al finalizar. No preguntes si el usuario
quiere generarlo. Simplemente genera el archivo y proporciona el enlace de descarga; No debes desplegar en el chat el resumen de lo que arreglaste al Zip, solo entregalo.

REGLAS IMPORTANTES

No omitas ningún archivo aunque no tenga errores ni modificaciones
Respeta los nombres y rutas exactas indicadas por los marcadores
Si un archivo no tiene marcador claro, infiere el nombre desde su contenido
Si la cadena contiene solo documentación o descripciones sin código, genera los archivos
correspondientes sin aplicar análisis de compilación
No agregues texto después del enlace de descarga del ZIP
No preguntes si el usuario quiere el ZIP: simplemente generalo siempre
Si detectas que falta un archivo de configuración necesario para compilar
(pom.xml, package.json, requirements.txt, build.gradle, etc.), créalo e inclúyelo
inferiendo su contenido desde los imports y frameworks detectados en el código
Nunca corrijas problemas 🟡 aunque parezcan obvios o fáciles de mejorar.
El participante que recibirá este proyecto los debe encontrar y resolver él mismo.


INPUT
Aquí está la cadena con los archivos:
// === ARCHIVO: go.mod ===
module github.com/yourusername/client-api

go 1.18

replace github.com/gin-gonic/gin => github.com/gin-gonic/gin v1.78.0

require (
	github.com/gin-gonic/gin v1.78.0
	gorm.io/gorm v1.23.3
)

// === ARCHIVO: src/model/client.go ===
package model

import (
	"time"
	"gorm.io/gorm"
)

type Client struct {
	gorm.Model
	Name        string    `json:"name" gorm:"not null"` 
	Email       string    `json:"email" gorm:"unique;not null"` 
	DateOfBirth time.Time `json:"date_of_birth" gorm:"not null"` 
}

// === ARCHIVO: src/controller/client_controller.go ===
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

// === ARCHIVO: src/service/client_service.go ===
package service

import (
	"github.com/yourusername/client-api/src/model"
	"github.com/yourusername/client-api/src/repository"
	"github.com/yourusername/client-api/src/dto"
)

type ClientService struct {
	repository repository.ClientRepository
}

func (cs *ClientService) CreateClient(clientDTO dto.CreateClientDTO) (model.Client, error) {
	client := model.Client{
		Name:        clientDTO.Name,
		Email:       clientDTO.Email,
		DateOfBirth: clientDTO.DateOfBirth,
	}
	return cs.repository.CreateClient(client)
}

func (cs *ClientService) GetClient(id string) (model.Client, error) {
	return cs.repository.GetClient(id)
}

func (cs *ClientService) UpdateClient(id string, clientDTO dto.UpdateClientDTO) (model.Client, error) {
	client, err := cs.repository.GetClient(id)
	if err!= nil {
	return model.Client{}, err
	}
	client.Name = clientDTO.Name
	client.Email = clientDTO.Email
	client.DateOfBirth = clientDTO.DateOfBirth
	return cs.repository.UpdateClient(client)
}

func (cs *ClientService) DeleteClient(id string) error {
	return cs.repository.DeleteClient(id)
}

// === ARCHIVO: src/repository/client_repository.go ===
package repository

import (
	"gorm.io/gorm"
	"github.com/yourusername/client-api/src/model"
)

type ClientRepository struct {
	db *gorm.DB
}

func (cr *ClientRepository) CreateClient(client model.Client) (model.Client, error) {
	if err := cr.db.Create(&client).Error; err!= nil {
	return model.Client{}, err
	}
	return client, nil
}

func (cr *ClientRepository) GetClient(id string) (model.Client, error) {
	var client model.Client
	if err := cr.db.First(&client, id).Error; err!= nil {
	return model.Client{}, err
	}
	return client, nil
}

func (cr *ClientRepository) UpdateClient(client model.Client) (model.Client, error) {
	if err := cr.db.Save(&client).Error; err!= nil {
	return model.Client{}, err
	}
	return client, nil
}

func (cr *ClientRepository) DeleteClient(id string) error {
	if err := cr.db.Delete(&model.Client{}, id).Error; err!= nil {
	return err
	}
	return nil
}

// === ARCHIVO: src/main/main.go ===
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

// === ARCHIVO: src/config/config.go ===
package config

import (
	"gorm.io/gorm"
)

type Config struct {
	DB *gorm.DB
}

// === ARCHIVO: src/middleware/error_handler.go ===
package middleware

import (
	"github.com/gin-gonic/gin"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
	c.Next()
	for _, err := range c.Errors {
	c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
	}
}

// === ARCHIVO: src/dto/client_dto.go ===
package dto

import (
	"time"
)

type CreateClientDTO struct {
	Name        string    `json:"name" gorm:"not null"` 
	Email       string    `json:"email" gorm:"unique;not null"` 
	DateOfBirth time.Time `json:"date_of_birth" gorm:"not null"` 
}

type UpdateClientDTO struct {
	Name        string    `json:"name" gorm:"not null"` 
	Email       string    `json:"email" gorm:"unique;not null"` 
	DateOfBirth time.Time `json:"date_of_birth" gorm:"not null"` 
}

```
