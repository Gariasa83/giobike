package moto

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Handler atiende las rutas HTTP del catálogo de motos.
type Handler struct {
	repo Repository
}

// NewHandler crea un Handler que guarda y lee las motos en repo.
func NewHandler(repo Repository) *Handler {
	return &Handler{repo: repo}
}

// RegisterRoutes registra las rutas de motos en r.
func (h *Handler) RegisterRoutes(r gin.IRouter) {
	r.GET("/motos", h.list)
	r.GET("/motos/:id", h.get)
	r.POST("/motos", h.create)
	r.PUT("/motos/:id", h.update)
	r.DELETE("/motos/:id", h.remove)
}

func (h *Handler) list(c *gin.Context) {
	motos, err := h.repo.List(c.Request.Context())
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": motos})
}

func (h *Handler) get(c *gin.Context) {
	m, err := h.repo.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": m})
}

func (h *Handler) create(c *gin.Context) {
	var m Moto
	if err := c.ShouldBindJSON(&m); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	created, err := h.repo.Create(c.Request.Context(), m)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": created})
}

func (h *Handler) update(c *gin.Context) {
	var m Moto
	if err := c.ShouldBindJSON(&m); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	updated, err := h.repo.Update(c.Request.Context(), c.Param("id"), m)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": updated})
}

func (h *Handler) remove(c *gin.Context) {
	if err := h.repo.Delete(c.Request.Context(), c.Param("id")); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// respondError traduce un error del repositorio a una respuesta HTTP.
// Los errores inesperados se registran en el log, pero al cliente no se le dan detalles.
func respondError(c *gin.Context, err error) {
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	_ = c.Error(err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
}
