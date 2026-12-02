# Ejercicio 10 - Calculadora de Descuentos por Categoría

Programa de línea de comandos desarrollado en **Go** que calcula el precio final de un producto aplicando un porcentaje de descuento según la categoría ingresada.

## Requisitos

- Tener instalado [Go](https://go.dev) (versión 1.18 o superior).

## Reglas de Descuento

| Categoría | Descuento aplicado | Porcentaje a pagar |
| :--- | :--- | :--- |
| **A** | 20% | 80% del valor original |
| **B** | 10% | 90% del valor original |
| **C** | 10% | 90% del valor original |

## Uso

Ejecuta el programa desde la terminal pasando el **valor** y la **categoría** como argumentos:

```bash
go run main.go <valor> <categoria>
```

### Ejemplos de ejecución

* **Categoría A (20% de descuento):**
  ```bash
  go run main.go 100 A
  # Salida: 80
  ```

* **Categoría B o C (10% de descuento):**
  ```bash
  go run main.go 200 B
  # Salida: 180
  ```

## Manejo de Errores y Códigos de Salida

El programa valida los argumentos ingresados y devuelve mensajes por `stderr` junto con códigos de salida específicos en caso de error:

* **Código `0`:** Ejecución exitosa.
* **Código `1`:** El valor ingresado no es un número válido o es menor o igual a `0` (`valor invalido`).
* **Código `2`:** Faltan o sobran argumentos en la ejecución (`uso: precio <valor> <categoria>`).
* **Código `3`:** La categoría ingresada no corresponde a `A`, `B` o `C` (`categoria "<cat>" desconocida`).
