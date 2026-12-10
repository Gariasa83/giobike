package moto

import (
	"context"
	"slices"
	"sync"

	"github.com/google/uuid"
)

// Comprueba al compilar que MemoryRepository cumple la interfaz Repository.
var _ Repository = (*MemoryRepository)(nil)

// MemoryRepository guarda las motos en memoria; los datos se pierden al reiniciar.
type MemoryRepository struct {
	mu    sync.RWMutex
	motos []Moto
}

// NewMemoryRepository crea un repositorio con las motos iniciales, asignándoles un ID.
func NewMemoryRepository(seed []Moto) *MemoryRepository {
	r := &MemoryRepository{}
	for _, m := range seed {
		m.ID = uuid.NewString()
		r.motos = append(r.motos, m)
	}
	return r
}

// List devuelve una copia de todas las motos.
func (r *MemoryRepository) List(_ context.Context) ([]Moto, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]Moto, len(r.motos))
	copy(out, r.motos)
	return out, nil
}

// Get devuelve la moto con ese ID, o ErrNotFound.
func (r *MemoryRepository) Get(_ context.Context, id string) (Moto, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	i := r.indexOf(id)
	if i < 0 {
		return Moto{}, ErrNotFound
	}
	return r.motos[i], nil
}

// Create guarda una moto nueva con un ID generado por el servidor.
func (r *MemoryRepository) Create(_ context.Context, m Moto) (Moto, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	m.ID = uuid.NewString()
	r.motos = append(r.motos, m)
	return m, nil
}

// Update reemplaza la moto con ese ID, o devuelve ErrNotFound.
func (r *MemoryRepository) Update(_ context.Context, id string, m Moto) (Moto, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	i := r.indexOf(id)
	if i < 0 {
		return Moto{}, ErrNotFound
	}
	m.ID = id
	r.motos[i] = m
	return m, nil
}

// Delete elimina la moto con ese ID, o devuelve ErrNotFound.
func (r *MemoryRepository) Delete(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	i := r.indexOf(id)
	if i < 0 {
		return ErrNotFound
	}
	r.motos = slices.Delete(r.motos, i, i+1)
	return nil
}

// indexOf devuelve la posición de la moto o -1. Quien la llama debe tener el candado.
func (r *MemoryRepository) indexOf(id string) int {
	return slices.IndexFunc(r.motos, func(m Moto) bool { return m.ID == id })
}
