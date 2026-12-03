# ADR-0001 — Stack tecnológico

- **Estado:** Aceptada
- **Fecha:** 2026-12-03

## Contexto

GioBike es un proyecto de portafolio: un catálogo de motos con API REST y una interfaz web.
El objetivo es mostrar desarrollo backend en Go con herramientas que se usan en la industria:
un framework web, una base de datos relacional, una SPA, contenedores, autenticación, pruebas
automáticas y despliegue en la nube.

## Decisión

- **Backend:** Go con Gin. Es uno de los frameworks web más usados en Go y trae listos el
  enrutamiento, los middlewares y la validación de JSON.
- **Datos:** PostgreSQL con GORM, levantado con Docker Compose en local. Mientras no exista la
  base, los datos viven en memoria detrás de una interfaz de repositorio.
- **Frontend:** React con Vite, como aplicación independiente que consume la API.
- **Autenticación:** JWT. Ver el catálogo no requiere cuenta; crear, editar y borrar sí.
- **Pruebas y CI:** `go test` con `httptest`, y GitHub Actions en cada Pull Request.
- **Idioma:** documentación, comentarios y commits en español. Los identificadores del código
  van en inglés, salvo el término del dominio `moto`.

## Consecuencias

- Se necesita Docker para desarrollar con la base de datos real.
- Gracias a la interfaz de repositorio, pasar de memoria a PostgreSQL no cambia los handlers.
- El hosting se decidirá en un ADR aparte, antes de la fase de despliegue.
