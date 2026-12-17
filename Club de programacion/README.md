# 08-autonomo — Biblioteca UIDE

Programa en Go que modela el registro y préstamo de libros para "Biblioteca UIDE" usando structs, slice, errores centinela (`ErrNoDisponible`, `ErrNoEncontrado`) y `errors.Is`.
Ejecución: `go run .` (tras revisar con `gofmt -l .` y `go vet ./...`).
Salida esperada: listado de 3 libros disponibles, `<nil>`, `libro no disponible`, `disponibles: 2`, `error: libro no encontrado`, `Atlas del mar (2015) - disponible` y `disponibles: 3`.
Receptores por puntero: `Prestar` y `Devolver` en `Libro` (mutan `Disponible`) y `Agregar` en `Biblioteca` (modifica el slice `Libros`).
Receptores por valor: `String` en `Libro` y `Buscar` / `Disponibles` en `Biblioteca` (solo consultan sin modificar el estado).
