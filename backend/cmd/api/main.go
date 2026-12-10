package main

import (
	"log"
	"net/http"

	"github.com/Gariasa83/giobike/backend/internal/moto"
	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	repo := moto.NewMemoryRepository(moto.Seed())
	moto.NewHandler(repo).RegisterRoutes(router.Group("/api/v1"))

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
