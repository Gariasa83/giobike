package moto_test

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Gariasa83/giobike/backend/internal/moto"
	"github.com/gin-gonic/gin"
)

// validBody es el JSON de una moto que cumple todas las reglas de validación.
const validBody = `{"brand":"KTM","model":"390 Duke","category":"Naked","displacement":373,"cylinders":1,"year":2023}`

// dataResponse es la forma de una respuesta correcta con una moto.
type dataResponse struct {
	Data moto.Moto `json:"data"`
}

// listResponse es la forma de una respuesta correcta con varias motos.
type listResponse struct {
	Data []moto.Moto `json:"data"`
}

// errorResponse es la forma de una respuesta de error.
type errorResponse struct {
	Error  string            `json:"error"`
	Fields map[string]string `json:"fields"`
}

func TestMain(m *testing.M) {
	// Sin esto, Gin imprime su lista de rutas en modo debug en cada test.
	gin.SetMode(gin.TestMode)
	m.Run()
}

// newRouter monta las rutas de motos sobre repo, igual que main.
func newRouter(repo moto.Repository) http.Handler {
	r := gin.New()
	moto.NewHandler(repo).RegisterRoutes(r.Group("/api/v1"))
	return r
}

// do envía una petición al router, comprueba el código de estado y devuelve la respuesta.
func do(t *testing.T, h http.Handler, method, path, body string, wantStatus int) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != wantStatus {
		t.Fatalf("%s %s: código %d; quiero %d\ncuerpo: %s", method, path, w.Code, wantStatus, w.Body)
	}
	return w
}

// decode lee el cuerpo JSON de la respuesta en v.
func decode(t *testing.T, w *httptest.ResponseRecorder, v any) {
	t.Helper()
	if err := json.Unmarshal(w.Body.Bytes(), v); err != nil {
		t.Fatalf("la respuesta no es JSON válido: %v\ncuerpo: %s", err, w.Body)
	}
}

func TestHandler_CRUD(t *testing.T) {
	router := newRouter(moto.NewMemoryRepository(nil))

	w := do(t, router, http.MethodPost, "/api/v1/motos", validBody, http.StatusCreated)
	var created dataResponse
	decode(t, w, &created)
	if created.Data.ID == "" {
		t.Fatal("POST: la respuesta no trae el ID generado")
	}
	path := "/api/v1/motos/" + created.Data.ID

	w = do(t, router, http.MethodGet, "/api/v1/motos", "", http.StatusOK)
	var list listResponse
	decode(t, w, &list)
	if len(list.Data) != 1 {
		t.Errorf("GET /motos devolvió %d motos; quiero 1", len(list.Data))
	}

	w = do(t, router, http.MethodGet, path, "", http.StatusOK)
	var got dataResponse
	decode(t, w, &got)
	if got.Data != created.Data {
		t.Errorf("GET = %+v; quiero %+v", got.Data, created.Data)
	}

	const changes = `{"brand":"KTM","model":"390 Duke","category":"Naked","displacement":373,"cylinders":1,"year":2023,"priceUsd":5499}`
	w = do(t, router, http.MethodPut, path, changes, http.StatusOK)
	var updated dataResponse
	decode(t, w, &updated)
	if updated.Data.ID != created.Data.ID || updated.Data.PriceUSD != 5499 {
		t.Errorf("PUT = %+v; quiero el mismo ID y PriceUSD 5499", updated.Data)
	}

	w = do(t, router, http.MethodDelete, path, "", http.StatusNoContent)
	if w.Body.Len() != 0 {
		t.Errorf("DELETE: un 204 no lleva cuerpo; llegó %q", w.Body)
	}

	do(t, router, http.MethodGet, path, "", http.StatusNotFound)
}

func TestHandler_Errors(t *testing.T) {
	repo := moto.NewMemoryRepository(nil)
	existing := mustCreate(t, repo, ktm())
	router := newRouter(repo)

	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
		wantError  string
		wantFields map[string]string
	}{
		{
			name: "GET de un ID inexistente", method: http.MethodGet, path: "/api/v1/motos/no-existe",
			wantStatus: http.StatusNotFound, wantError: "moto no encontrada",
		},
		{
			name: "PUT de un ID inexistente", method: http.MethodPut, path: "/api/v1/motos/no-existe", body: validBody,
			wantStatus: http.StatusNotFound, wantError: "moto no encontrada",
		},
		{
			name: "DELETE de un ID inexistente", method: http.MethodDelete, path: "/api/v1/motos/no-existe",
			wantStatus: http.StatusNotFound, wantError: "moto no encontrada",
		},
		{
			name: "sin marca", method: http.MethodPost, path: "/api/v1/motos",
			body:       `{"model":"390 Duke","category":"Naked","displacement":373,"cylinders":1,"year":2023}`,
			wantStatus: http.StatusBadRequest, wantError: "datos inválidos",
			wantFields: map[string]string{"brand": "es obligatorio"},
		},
		{
			name: "marca demasiado larga", method: http.MethodPost, path: "/api/v1/motos",
			body:       `{"brand":"` + strings.Repeat("a", 51) + `","model":"390 Duke","category":"Naked","displacement":373,"cylinders":1,"year":2023}`,
			wantStatus: http.StatusBadRequest, wantError: "datos inválidos",
			wantFields: map[string]string{"brand": "debe tener como máximo 50 caracteres"},
		},
		{
			name: "cilindrada por debajo del mínimo", method: http.MethodPost, path: "/api/v1/motos",
			body:       `{"brand":"KTM","model":"390 Duke","category":"Naked","displacement":10,"cylinders":1,"year":2023}`,
			wantStatus: http.StatusBadRequest, wantError: "datos inválidos",
			wantFields: map[string]string{"displacement": "debe ser mayor o igual a 50"},
		},
		{
			name: "año por encima del máximo", method: http.MethodPost, path: "/api/v1/motos",
			body:       `{"brand":"KTM","model":"390 Duke","category":"Naked","displacement":373,"cylinders":1,"year":2200}`,
			wantStatus: http.StatusBadRequest, wantError: "datos inválidos",
			wantFields: map[string]string{"year": "debe ser menor o igual a 2100"},
		},
		{
			name: "categoría no permitida", method: http.MethodPost, path: "/api/v1/motos",
			body:       `{"brand":"KTM","model":"390 Duke","category":"Scooter","displacement":373,"cylinders":1,"year":2023}`,
			wantStatus: http.StatusBadRequest, wantError: "datos inválidos",
			wantFields: map[string]string{"category": "debe ser uno de: Urbana, Naked, Deportiva, Touring, Adventure, Off-road, Cruiser, Trabajo"},
		},
		{
			name: "número enviado como texto", method: http.MethodPost, path: "/api/v1/motos",
			body:       `{"brand":"KTM","model":"390 Duke","category":"Naked","displacement":"373","cylinders":1,"year":2023}`,
			wantStatus: http.StatusBadRequest, wantError: "datos inválidos",
			wantFields: map[string]string{"displacement": "tiene un tipo de dato incorrecto"},
		},
		{
			name: "URL de imagen inválida", method: http.MethodPost, path: "/api/v1/motos",
			body:       `{"brand":"KTM","model":"390 Duke","category":"Naked","displacement":373,"cylinders":1,"year":2023,"imageUrl":"esto-no-es-una-url"}`,
			wantStatus: http.StatusBadRequest, wantError: "datos inválidos",
			wantFields: map[string]string{"imageUrl": "debe ser una URL válida"},
		},
		{
			name: "objeto vacío", method: http.MethodPost, path: "/api/v1/motos", body: `{}`,
			wantStatus: http.StatusBadRequest, wantError: "datos inválidos",
			wantFields: map[string]string{
				"brand":        "es obligatorio",
				"model":        "es obligatorio",
				"category":     "es obligatorio",
				"displacement": "es obligatorio",
				"cylinders":    "es obligatorio",
				"year":         "es obligatorio",
			},
		},
		{
			name: "JSON mal formado", method: http.MethodPost, path: "/api/v1/motos", body: `{"brand":`,
			wantStatus: http.StatusBadRequest, wantError: "el cuerpo debe ser un JSON válido",
		},
		{
			name: "PUT con datos inválidos", method: http.MethodPut, path: "/api/v1/motos/" + existing.ID,
			body:       `{"brand":"KTM","model":"390 Duke","category":"Naked","displacement":10,"cylinders":1,"year":2023}`,
			wantStatus: http.StatusBadRequest, wantError: "datos inválidos",
			wantFields: map[string]string{"displacement": "debe ser mayor o igual a 50"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := do(t, router, tt.method, tt.path, tt.body, tt.wantStatus)
			var got errorResponse
			decode(t, w, &got)
			if got.Error != tt.wantError {
				t.Errorf("error = %q; quiero %q", got.Error, tt.wantError)
			}
			if !maps.Equal(got.Fields, tt.wantFields) {
				t.Errorf("fields = %v; quiero %v", got.Fields, tt.wantFields)
			}
		})
	}
}

// errDB simula un fallo interno del almacenamiento.
var errDB = errors.New("la base de datos no responde")

// failingRepo es un Repository que siempre falla, para probar las respuestas 500.
type failingRepo struct{}

var _ moto.Repository = failingRepo{}

func (failingRepo) List(context.Context) ([]moto.Moto, error) {
	return nil, errDB
}

func (failingRepo) Get(context.Context, string) (moto.Moto, error) {
	return moto.Moto{}, errDB
}

func (failingRepo) Create(context.Context, moto.Moto) (moto.Moto, error) {
	return moto.Moto{}, errDB
}

func (failingRepo) Update(context.Context, string, moto.Moto) (moto.Moto, error) {
	return moto.Moto{}, errDB
}

func (failingRepo) Delete(context.Context, string) error {
	return errDB
}

func TestHandler_RepositoryError(t *testing.T) {
	router := newRouter(failingRepo{})

	tests := []struct {
		name, method, path, body string
	}{
		{"listar", http.MethodGet, "/api/v1/motos", ""},
		{"obtener", http.MethodGet, "/api/v1/motos/x", ""},
		{"crear", http.MethodPost, "/api/v1/motos", validBody},
		{"actualizar", http.MethodPut, "/api/v1/motos/x", validBody},
		{"borrar", http.MethodDelete, "/api/v1/motos/x", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := do(t, router, tt.method, tt.path, tt.body, http.StatusInternalServerError)
			var got errorResponse
			decode(t, w, &got)
			if got.Error != "error interno del servidor" {
				t.Errorf("error = %q; quiero %q", got.Error, "error interno del servidor")
			}
			// El detalle interno se registra en el log, pero nunca llega al cliente.
			if strings.Contains(w.Body.String(), errDB.Error()) {
				t.Errorf("la respuesta expone el error interno: %s", w.Body)
			}
		})
	}
}
