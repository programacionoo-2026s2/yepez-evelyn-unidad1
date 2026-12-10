package main

import (
	"fmt"
	"sort"
)

func main() {
	// Parte 1 · Slice de títulos
	var titulos []string
	titulos = append(
		titulos,
		"Cuentos de la luna",
		"Atlas del mar",
		"Poemas del río",
		"Mapas antiguos",
	)

	sort.Strings(titulos)
	fmt.Printf("Títulos ordenados: %v | len: %d | cap: %d\n", titulos, len(titulos), cap(titulos))

	titulos = append(titulos, "Jardines de papel")
	fmt.Printf("Con 5 títulos: %v | len: %d | cap: %d\n", titulos, len(titulos), cap(titulos))

	// Parte 2 · Map de stock
	stock := map[string]int{
		"Cuentos de la luna": 12,
		"Atlas del mar":      5,
		"Poemas del río":     0,
		"Mapas antiguos":     8,
	}

	if cantidad, ok := stock["Atlas del mar"]; ok {
		fmt.Printf("Stock de 'Atlas del mar': %d\n", cantidad)
	}

	if _, ok := stock["Libro fantasma"]; !ok {
		fmt.Println("Libro fantasma no existe")
	}

	stock["Atlas del mar"] += 10
	delete(stock, "Poemas del río")
	fmt.Printf("len(stock): %d | stock: %v\n", len(stock), stock)

	// Parte 3 · Alias y copia
	primeros := titulos[:2]
	primeros[0] = "MODIFICADO"
	fmt.Printf("titulos[0]: %q | primeros[0]: %q\n", titulos[0], primeros[0])

	independiente := make([]string, 2)
	copy(independiente, titulos[:2])
	independiente[1] = "OTRO"
	fmt.Printf("titulos[1]: %q | independiente[1]: %q\n", titulos[1], independiente[1])
}
