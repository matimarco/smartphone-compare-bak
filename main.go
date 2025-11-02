package main

import (
	"log"
	"os"
	"repo_compare/database"
	"repo_compare/routes"
	"repo_compare/seed"

	"github.com/gin-gonic/gin"
)

func main() {
	// Obtener la cadena de conexión desde variable de entorno o usar default
	connectionString := os.Getenv("MONGODB_URI")
	if connectionString == "" {
		connectionString = "mongodb://localhost:27017" // Default para desarrollo local
	}

	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		dbName = "phone_compare" // Nombre de la base de datos
	}

	// Conectar a MongoDB
	if err := database.Connect(connectionString, dbName); err != nil {
		log.Fatal("Error conectando a MongoDB:", err)
	}
	defer database.Disconnect()

	// Seed inicial de datos (solo si la colección está vacía)
	if err := seed.SeedPhones(); err != nil {
		log.Printf("Advertencia en seed: %v", err)
	}

	// Configurar Gin
	r := gin.Default()

	// CORS básico para desarrollo (ajustar para producción)
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	routes.RegisterRoutes(r)

	log.Println("🚀 Servidor iniciado en :8080")
	r.Run() // Por defecto en :8080
}
