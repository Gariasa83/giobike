package moto

import (
	"context"
	"errors"
)

// ErrNotFound indica que no existe una moto con el ID pedido.
var ErrNotFound = errors.New("moto no encontrada")

// Repository guarda y recupera motos. Los handlers dependen de esta interfaz,
// no de una implementación concreta, para poder cambiar el almacenamiento.
type Repository interface {
	List(ctx context.Context) ([]Moto, error)
	Get(ctx context.Context, id string) (Moto, error)
	Create(ctx context.Context, m Moto) (Moto, error)
	Update(ctx context.Context, id string, m Moto) (Moto, error)
	Delete(ctx context.Context, id string) error
}
