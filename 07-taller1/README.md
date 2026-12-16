## Descripción
Programa en Go que modela los libros de una librería mediante los structs `Autor` y `Libro`. Crea un libro usando nombres de campo (dejando el autor en su valor cero) y otro de forma posicional con su autor anidado, modifica un campo, asigna un autor a `l1` y compara el paso por copia (`Libro`) frente al paso por puntero (`*Libro`) al aplicar un descuento.

## Cómo ejecutar
Abre una terminal dentro de la carpeta `07-taller1` y ejecuta:

```bash
go run .

Pruebas realizadas 
{Titulo:Cuentos de la luna Paginas:180 Precio:12.5 Autor:{Nombre: Pais:}}
{Titulo:Atlas del mar Paginas:320 Precio:25 Autor:{Nombre:Rosa Vega Pais:Peru}}
Cuentos de la luna 10
copia: 25
puntero: 20
Cuentos de la luna de Ana Mora (Chile)
Atlas del mar de Rosa Vega (Peru)


a) ¿Por qué después de aplicarDescuentoCopia(l2, 20) el precio sigue en 25 y después de aplicarDescuento(&l2, 20) baja a 20?
Cuando llamo a aplicarDescuentoCopia(l2, 20), el parámetro l es de tipo Libro, así que Go entrega una copia completa del struct l2; al hacer l.Precio -= l.Precio * pct / 100, solo se modifica esa copia y l2.Precio en main sigue en 25. En cambio, al llamar a aplicarDescuento(&l2, 20), envío la dirección de memoria de l2 (*Libro), por lo que l.Precio apunta al Libro original en main y su precio baja a 20.
b) ¿Qué mensaje te da Go si llamas aplicarDescuento(l2, 20) sin el &, y qué te dice ese mensaje sobre lo que espera la función?
Al quitar el & en aplicarDescuento(l2, 20) y ejecutar go build, Go me indica que hay un error de incompatibilidad de tipos porque l2 es de tipo Libro pero la función aplicarDescuento(l *Libro, pct float64) espera un puntero *Libro. Ese mensaje me dice que la función necesita la dirección de memoria de un valor Libro (usando &l2) para poder modificar el struct original y no trabajar sobre una copia.
