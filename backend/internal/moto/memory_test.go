package moto_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/Gariasa83/giobike/backend/internal/moto"
)

// ktm devuelve una moto válida para usar en los tests.
func ktm() moto.Moto {
	return moto.Moto{
		Brand:        "KTM",
		Model:        "390 Duke",
		Category:     "Naked",
		Displacement: 373,
		Cylinders:    1,
		Year:         2023,
	}
}

// mustCreate guarda m en repo y detiene el test si falla.
func mustCreate(t *testing.T, repo *moto.MemoryRepository, m moto.Moto) moto.Moto {
	t.Helper()
	created, err := repo.Create(t.Context(), m)
	if err != nil {
		t.Fatalf("Create: error inesperado: %v", err)
	}
	return created
}

func TestMemoryRepository_CreateAndGet(t *testing.T) {
	repo := moto.NewMemoryRepository(nil)

	created := mustCreate(t, repo, ktm())
	if created.ID == "" {
		t.Fatal("Create devolvió un ID vacío; el repositorio debe generarlo")
	}

	got, err := repo.Get(t.Context(), created.ID)
	if err != nil {
		t.Fatalf("Get: error inesperado: %v", err)
	}
	if got != created {
		t.Errorf("Get = %+v; quiero %+v", got, created)
	}
}

func TestMemoryRepository_List(t *testing.T) {
	repo := moto.NewMemoryRepository([]moto.Moto{ktm(), ktm()})

	list, err := repo.List(t.Context())
	if err != nil {
		t.Fatalf("List: error inesperado: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("List devolvió %d motos; quiero 2", len(list))
	}
	if list[0].ID == "" || list[0].ID == list[1].ID {
		t.Errorf("las motos iniciales deben tener IDs distintos y no vacíos: %q, %q", list[0].ID, list[1].ID)
	}

	// List debe devolver una copia: cambiarla no puede alterar el repositorio.
	list[0].Brand = "Modificada"
	again, _ := repo.List(t.Context())
	if again[0].Brand != "KTM" {
		t.Error("modificar el resultado de List cambió los datos guardados")
	}
}

func TestMemoryRepository_Update(t *testing.T) {
	repo := moto.NewMemoryRepository(nil)
	created := mustCreate(t, repo, ktm())

	changes := ktm()
	changes.ID = "otro-id" // se ignora: manda el ID que se pasa a Update
	changes.PriceUSD = 5499

	updated, err := repo.Update(t.Context(), created.ID, changes)
	if err != nil {
		t.Fatalf("Update: error inesperado: %v", err)
	}
	if updated.ID != created.ID {
		t.Errorf("Update cambió el ID a %q; quiero %q", updated.ID, created.ID)
	}
	if updated.PriceUSD != 5499 {
		t.Errorf("PriceUSD = %d; quiero 5499", updated.PriceUSD)
	}

	got, _ := repo.Get(t.Context(), created.ID)
	if got != updated {
		t.Errorf("Get tras Update = %+v; quiero %+v", got, updated)
	}
}

func TestMemoryRepository_Delete(t *testing.T) {
	repo := moto.NewMemoryRepository(nil)
	created := mustCreate(t, repo, ktm())

	if err := repo.Delete(t.Context(), created.ID); err != nil {
		t.Fatalf("Delete: error inesperado: %v", err)
	}
	if _, err := repo.Get(t.Context(), created.ID); !errors.Is(err, moto.ErrNotFound) {
		t.Errorf("Get tras Delete: error = %v; quiero ErrNotFound", err)
	}
}

func TestMemoryRepository_NotFound(t *testing.T) {
	repo := moto.NewMemoryRepository([]moto.Moto{ktm()})

	tests := []struct {
		name string
		call func(ctx context.Context) error
	}{
		{"Get", func(ctx context.Context) error {
			_, err := repo.Get(ctx, "no-existe")
			return err
		}},
		{"Update", func(ctx context.Context) error {
			_, err := repo.Update(ctx, "no-existe", ktm())
			return err
		}},
		{"Delete", func(ctx context.Context) error {
			return repo.Delete(ctx, "no-existe")
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.call(t.Context()); !errors.Is(err, moto.ErrNotFound) {
				t.Errorf("error = %v; quiero ErrNotFound", err)
			}
		})
	}
}

func TestMemoryRepository_ConcurrentCreate(t *testing.T) {
	repo := moto.NewMemoryRepository(nil)
	const n = 100

	var wg sync.WaitGroup
	for range n {
		wg.Go(func() {
			if _, err := repo.Create(t.Context(), ktm()); err != nil {
				t.Errorf("Create: error inesperado: %v", err)
			}
		})
	}
	wg.Wait()

	list, _ := repo.List(t.Context())
	if len(list) != n {
		t.Errorf("List devolvió %d motos; quiero %d", len(list), n)
	}
}
