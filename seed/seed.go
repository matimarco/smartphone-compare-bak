package seed

import (
	"context"
	"time"

	"repo_compare/database"
	"repo_compare/models"

	"go.mongodb.org/mongo-driver/bson"
)

// SeedPhones carga datos iniciales si la colección está vacía
func SeedPhones() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := database.DB.Collection("phones")

	// Verificar si ya hay datos
	count, err := collection.CountDocuments(ctx, bson.M{})
	if err != nil {
		return err
	}

	if count > 0 {
		return nil // Ya hay datos, no hacer seed
	}

	// Datos iniciales con todas las características
	phones := []models.Phone{
		{
			Brand:       "Samsung",
			Model:       "Galaxy S24 Ultra",
			Price:       1299.99,
			Battery:     5000,
			Camera:      200,
			Processor:   "Snapdragon 8 Gen 3",
			RAM:         12,
			Storage:     256,
			ScreenSize:  6.8,
			Resolution:  "1440x3120",
			OS:          "Android 14",
			Score:       9.5,
			ReleaseYear: 2024,
			ImageURL:    "https://example.com/samsung-s24-ultra.jpg",
		},
		{
			Brand:       "Apple",
			Model:       "iPhone 15 Pro Max",
			Price:       1399.99,
			Battery:     4422,
			Camera:      48,
			Processor:   "Apple A17 Pro",
			RAM:         8,
			Storage:     256,
			ScreenSize:  6.7,
			Resolution:  "1290x2796",
			OS:          "iOS 17",
			Score:       9.4,
			ReleaseYear: 2023,
			ImageURL:    "https://example.com/iphone-15-pro-max.jpg",
		},
		{
			Brand:       "Xiaomi",
			Model:       "Xiaomi 14 Pro",
			Price:       899.99,
			Battery:     4880,
			Camera:      50,
			Processor:   "Snapdragon 8 Gen 3",
			RAM:         12,
			Storage:     256,
			ScreenSize:  6.73,
			Resolution:  "1440x3200",
			OS:          "Android 14 (MIUI)",
			Score:       9.1,
			ReleaseYear: 2024,
			ImageURL:    "https://example.com/xiaomi-14-pro.jpg",
		},
		{
			Brand:       "Motorola",
			Model:       "Edge 40 Pro",
			Price:       799.99,
			Battery:     4600,
			Camera:      50,
			Processor:   "Snapdragon 8 Gen 2",
			RAM:         12,
			Storage:     256,
			ScreenSize:  6.67,
			Resolution:  "1080x2400",
			OS:          "Android 13",
			Score:       8.9,
			ReleaseYear: 2023,
			ImageURL:    "https://example.com/motorola-edge-40-pro.jpg",
		},
		{
			Brand:       "Google",
			Model:       "Pixel 8 Pro",
			Price:       999.99,
			Battery:     5050,
			Camera:      50,
			Processor:   "Google Tensor G3",
			RAM:         12,
			Storage:     128,
			ScreenSize:  6.7,
			Resolution:  "1344x2992",
			OS:          "Android 14",
			Score:       9.0,
			ReleaseYear: 2023,
			ImageURL:    "https://example.com/pixel-8-pro.jpg",
		},
		{
			Brand:       "OnePlus",
			Model:       "OnePlus 12",
			Price:       699.99,
			Battery:     5400,
			Camera:      50,
			Processor:   "Snapdragon 8 Gen 3",
			RAM:         16,
			Storage:     256,
			ScreenSize:  6.82,
			Resolution:  "1440x3168",
			OS:          "Android 14 (OxygenOS)",
			Score:       9.2,
			ReleaseYear: 2024,
			ImageURL:    "https://example.com/oneplus-12.jpg",
		},
	}

	// Insertar todos los teléfonos
	var docs []interface{}
	for _, phone := range phones {
		// El ID se generará automáticamente al insertar
		docs = append(docs, phone)
	}

	_, err = collection.InsertMany(ctx, docs)
	if err != nil {
		return err
	}

	return nil
}
