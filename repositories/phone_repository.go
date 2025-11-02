package repositories

import (
	"context"
	"errors"
	"time"

	"repo_compare/database"
	"repo_compare/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

const phoneCollection = "phones"

// GetAllPhones obtiene todos los teléfonos de la base de datos
func GetAllPhones() ([]models.Phone, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := database.DB.Collection(phoneCollection).Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var phones []models.Phone
	if err = cursor.All(ctx, &phones); err != nil {
		return nil, err
	}

	return phones, nil
}

// GetPhoneByID obtiene un teléfono por su ID
func GetPhoneByID(id string) (*models.Phone, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, errors.New("ID inválido")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var phone models.Phone
	err = database.DB.Collection(phoneCollection).FindOne(ctx, bson.M{"_id": objectID}).Decode(&phone)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("teléfono no encontrado")
		}
		return nil, err
	}

	return &phone, nil
}

// CreatePhone crea un nuevo teléfono en la base de datos
func CreatePhone(phone *models.Phone) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	phone.ID = primitive.NewObjectID()
	_, err := database.DB.Collection(phoneCollection).InsertOne(ctx, phone)
	return err
}

// UpdatePhone actualiza un teléfono existente
func UpdatePhone(id string, phone *models.Phone) error {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("ID inválido")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	update := bson.M{
		"$set": bson.M{
			"brand":        phone.Brand,
			"model":        phone.Model,
			"price":        phone.Price,
			"battery":      phone.Battery,
			"camera":       phone.Camera,
			"processor":    phone.Processor,
			"ram":          phone.RAM,
			"storage":      phone.Storage,
			"screen_size":  phone.ScreenSize,
			"resolution":   phone.Resolution,
			"os":           phone.OS,
			"score":        phone.Score,
			"release_year": phone.ReleaseYear,
			"image_url":    phone.ImageURL,
		},
	}

	result, err := database.DB.Collection(phoneCollection).UpdateOne(ctx, bson.M{"_id": objectID}, update)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return errors.New("teléfono no encontrado")
	}

	return nil
}

// DeletePhone elimina un teléfono por su ID
func DeletePhone(id string) error {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("ID inválido")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, err := database.DB.Collection(phoneCollection).DeleteOne(ctx, bson.M{"_id": objectID})
	if err != nil {
		return err
	}

	if result.DeletedCount == 0 {
		return errors.New("teléfono no encontrado")
	}

	return nil
}
