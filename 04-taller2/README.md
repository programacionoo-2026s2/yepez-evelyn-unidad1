# Taller 2: Calculadora por línea de comandos (`calc`)

## Descripción

Programa en Go que funciona como calculadora desde la terminal recibiendo dos operandos decimales y un operador (`+`, `-`, `x`, `*` o `/`) mediante `os.Args`. Convierte los operandos con `strconv.ParseFloat`, selecciona la operación con una estructura `switch` con declaración corta y valida errores comunes enviando mensajes descriptivos a `stderr` con códigos de salida específicos.

## Cómo ejecutar

1. Compilar el ejecutable dentro de la carpeta `04-taller2`:

```bash
go build -o calc .