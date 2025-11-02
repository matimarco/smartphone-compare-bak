package services

import (
	"errors"
	"repo_compare/models"
	"repo_compare/repositories"
)

// GetAllPhones obtiene todos los teléfonos desde la base de datos
func GetAllPhones() ([]models.Phone, error) {
	return repositories.GetAllPhones()
}

// GetPhoneByID obtiene un teléfono por su ID
func GetPhoneByID(id string) (*models.Phone, error) {
	return repositories.GetPhoneByID(id)
}

// CreatePhone crea un nuevo teléfono
func CreatePhone(phone *models.Phone) error {
	return repositories.CreatePhone(phone)
}

// UpdatePhone actualiza un teléfono existente
func UpdatePhone(id string, phone *models.Phone) error {
	return repositories.UpdatePhone(id, phone)
}

// DeletePhone elimina un teléfono
func DeletePhone(id string) error {
	return repositories.DeletePhone(id)
}

// ComparePhones compara dos teléfonos por sus IDs
func ComparePhones(id1, id2 string) (models.ComparisonResult, error) {
	p1, err := repositories.GetPhoneByID(id1)
	if err != nil {
		return models.ComparisonResult{}, errors.New("Primer teléfono no encontrado: " + err.Error())
	}

	p2, err := repositories.GetPhoneByID(id2)
	if err != nil {
		return models.ComparisonResult{}, errors.New("Segundo teléfono no encontrado: " + err.Error())
	}

	// Comparación mejorada con más categorías
	catWinners := make(map[string]string)

	// Batería (mayor es mejor)
	if p1.Battery > p2.Battery {
		catWinners["battery"] = p1.ID.Hex()
	} else {
		catWinners["battery"] = p2.ID.Hex()
	}

	// Cámara (mayor es mejor)
	if p1.Camera > p2.Camera {
		catWinners["camera"] = p1.ID.Hex()
	} else {
		catWinners["camera"] = p2.ID.Hex()
	}

	// Rendimiento (score mayor es mejor)
	if p1.Score > p2.Score {
		catWinners["performance"] = p1.ID.Hex()
	} else {
		catWinners["performance"] = p2.ID.Hex()
	}

	// Precio (menor es mejor)
	if p1.Price < p2.Price {
		catWinners["price"] = p1.ID.Hex()
	} else {
		catWinners["price"] = p2.ID.Hex()
	}

	// RAM (mayor es mejor)
	if p1.RAM > p2.RAM {
		catWinners["ram"] = p1.ID.Hex()
	} else {
		catWinners["ram"] = p2.ID.Hex()
	}

	// Almacenamiento (mayor es mejor)
	if p1.Storage > p2.Storage {
		catWinners["storage"] = p1.ID.Hex()
	} else {
		catWinners["storage"] = p2.ID.Hex()
	}

	// Pantalla (mayor es mejor)
	if p1.ScreenSize > p2.ScreenSize {
		catWinners["screen"] = p1.ID.Hex()
	} else {
		catWinners["screen"] = p2.ID.Hex()
	}

	// Calcular recomendación basada en categorías ganadas
	c1, c2 := 0, 0
	for _, v := range catWinners {
		if v == p1.ID.Hex() {
			c1++
		} else if v == p2.ID.Hex() {
			c2++
		}
	}

	var recommendation string
	if c1 > c2 {
		recommendation = p1.Brand + " " + p1.Model + " es más recomendable para el usuario promedio."
	} else if c2 > c1 {
		recommendation = p2.Brand + " " + p2.Model + " es más recomendable para el usuario promedio."
	} else {
		recommendation = "Ambos teléfonos están muy parejos. Elige según tus preferencias específicas."
	}

	return models.ComparisonResult{
		Phone1:          *p1,
		Phone2:          *p2,
		CategoryWinners: catWinners,
		Recommendation:  recommendation,
	}, nil
}
