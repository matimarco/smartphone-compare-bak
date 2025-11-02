package controllers

import (
	"net/http"
	"repo_compare/models"
	"repo_compare/services"

	"github.com/gin-gonic/gin"
)

// GET /phones - Obtiene todos los teléfonos
func GetPhones(c *gin.Context) {
	phones, err := services.GetAllPhones()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, phones)
}

// GET /phones/:id - Obtiene un teléfono por ID
func GetPhoneByID(c *gin.Context) {
	id := c.Param("id")
	phone, err := services.GetPhoneByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, phone)
}

// POST /phones - Crea un nuevo teléfono
func CreatePhone(c *gin.Context) {
	var phone models.Phone
	if err := c.ShouldBindJSON(&phone); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := services.CreatePhone(&phone); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, phone)
}

// PUT /phones/:id - Actualiza un teléfono
func UpdatePhone(c *gin.Context) {
	id := c.Param("id")
	var phone models.Phone
	if err := c.ShouldBindJSON(&phone); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := services.UpdatePhone(id, &phone); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Teléfono actualizado exitosamente"})
}

// DELETE /phones/:id - Elimina un teléfono
func DeletePhone(c *gin.Context) {
	id := c.Param("id")
	if err := services.DeletePhone(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Teléfono eliminado exitosamente"})
}

// GET /phones/compare?id1={id1}&id2={id2} - Compara dos teléfonos
func ComparePhones(c *gin.Context) {
	id1 := c.Query("id1")
	id2 := c.Query("id2")

	if id1 == "" || id2 == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Ambos IDs deben ser provistos."})
		return
	}

	result, err := services.ComparePhones(id1, id2)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

// GET /health - Endpoint de salud del servicio
func Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
