package models

import "go.mongodb.org/mongo-driver/bson/primitive"

// Phone representa un teléfono celular con todas sus características
type Phone struct {
	ID          primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Brand       string             `json:"brand" bson:"brand" binding:"required"`
	Model       string             `json:"model" bson:"model" binding:"required"`
	Price       float64            `json:"price" bson:"price" binding:"required"`
	Battery     int                `json:"battery" bson:"battery"`         // mAh
	Camera      int                `json:"camera" bson:"camera"`           // MP
	Processor   string             `json:"processor" bson:"processor"`     // Nombre del procesador
	RAM         int                `json:"ram" bson:"ram"`                 // GB
	Storage     int                `json:"storage" bson:"storage"`         // GB
	ScreenSize  float64            `json:"screen_size" bson:"screen_size"` // Pulgadas
	Resolution  string             `json:"resolution" bson:"resolution"`   // Ej: "1080x2400"
	OS          string             `json:"os" bson:"os"`                   // Sistema operativo
	Score       float64            `json:"score" bson:"score"`             // Puntuación general
	ReleaseYear int                `json:"release_year" bson:"release_year"`
	ImageURL    string             `json:"image_url" bson:"image_url,omitempty"`
}

// ComparisonResult representa el resultado de comparar dos teléfonos
type ComparisonResult struct {
	Phone1          Phone             `json:"phone1"`
	Phone2          Phone             `json:"phone2"`
	CategoryWinners map[string]string `json:"category_winners"` // Ejemplo: "battery":"PhoneID"
	Recommendation  string            `json:"recommendation"`
}
