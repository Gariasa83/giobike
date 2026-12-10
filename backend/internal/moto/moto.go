// Package moto define el catálogo de motos: el modelo, su almacenamiento y sus rutas HTTP.
package moto

// Moto es una motocicleta del catálogo.
type Moto struct {
	ID           string  `json:"id"`
	Brand        string  `json:"brand" binding:"required,max=50"`
	Model        string  `json:"model" binding:"required,max=50"`
	Category     string  `json:"category" binding:"required,oneof=Urbana Naked Deportiva Touring Adventure Off-road Cruiser Trabajo"`
	Displacement int     `json:"displacement" binding:"required,gte=50,lte=2500"`
	Cylinders    int     `json:"cylinders" binding:"required,gte=1,lte=8"`
	Year         int     `json:"year" binding:"required,gte=1950,lte=2100"`
	PowerHP      float64 `json:"powerHp" binding:"gte=0,lte=400"`
	PriceUSD     int     `json:"priceUsd" binding:"gte=0,lte=1000000"`
	Description  string  `json:"description" binding:"max=1000"`
	ImageURL     string  `json:"imageUrl" binding:"omitempty,url"`
}
