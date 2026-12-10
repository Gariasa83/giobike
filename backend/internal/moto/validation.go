package moto

import (
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// respondBindError responde 400 cuando el cuerpo de la petición no es una moto válida.
// Si el error se puede atribuir a campos concretos, los incluye en "fields"
// para que el cliente sepa qué corregir.
func respondBindError(c *gin.Context, err error) {
	fields := fieldErrors(err)
	if fields == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "el cuerpo debe ser un JSON válido"})
		return
	}
	c.JSON(http.StatusBadRequest, gin.H{"error": "datos inválidos", "fields": fields})
}

// fieldErrors devuelve un mensaje por campo, con el nombre que el campo tiene en el JSON.
// Devuelve nil si el error no corresponde a campos concretos (por ejemplo, JSON mal formado).
func fieldErrors(err error) map[string]string {
	var validationErrs validator.ValidationErrors
	if errors.As(err, &validationErrs) {
		fields := make(map[string]string, len(validationErrs))
		for _, fe := range validationErrs {
			fields[jsonName(fe.StructField())] = message(fe)
		}
		return fields
	}

	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		return map[string]string{typeErr.Field: "tiene un tipo de dato incorrecto"}
	}

	return nil
}

// jsonName devuelve el nombre del campo de Moto en el JSON (Brand -> brand),
// leyendo su etiqueta json para no repetir los nombres a mano.
func jsonName(structField string) string {
	f, ok := reflect.TypeFor[Moto]().FieldByName(structField)
	if !ok {
		return structField
	}
	name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
	return name
}

// message traduce una regla de validación incumplida a un texto para el usuario.
func message(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "es obligatorio"
	case "max":
		return "debe tener como máximo " + fe.Param() + " caracteres"
	case "gte":
		return "debe ser mayor o igual a " + fe.Param()
	case "lte":
		return "debe ser menor o igual a " + fe.Param()
	case "oneof":
		return "debe ser uno de: " + strings.ReplaceAll(fe.Param(), " ", ", ")
	case "url":
		return "debe ser una URL válida"
	default:
		return "no es válido"
	}
}
