package data

import "repo_compare/models"

var Phones = []models.Phone{
	{
		ID:        "1",
		Brand:     "Samsung",
		Model:     "Galaxy S24 Ultra",
		Price:     1299.99,
		Battery:   5000,
		Camera:    200,
		Processor: "Snapdragon 8 Gen 3",
		Score:     9.5,
	},
	{
		ID:        "2",
		Brand:     "Apple",
		Model:     "iPhone 15 Pro Max",
		Price:     1399.99,
		Battery:   4422,
		Camera:    48,
		Processor: "Apple A17 Pro",
		Score:     9.4,
	},
	{
		ID:        "3",
		Brand:     "Xiaomi",
		Model:     "Xiaomi 14 Pro",
		Price:     899.99,
		Battery:   4880,
		Camera:    50,
		Processor: "Snapdragon 8 Gen 3",
		Score:     9.1,
	},
	{
		ID:        "4",
		Brand:     "Motorola",
		Model:     "Edge 40 Pro",
		Price:     799.99,
		Battery:   4600,
		Camera:    50,
		Processor: "Snapdragon 8 Gen 2",
		Score:     8.9,
	},
	{
		ID:        "5",
		Brand:     "Google",
		Model:     "Pixel 8 Pro",
		Price:     999.99,
		Battery:   5050,
		Camera:    50,
		Processor: "Google Tensor G3",
		Score:     9.0,
	},
}
