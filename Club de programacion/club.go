package main

import "fmt"

// Parte 2: Structs traducidos del diagrama de clases
type Direccion struct {
	Ciudad string
	Calle  string
}

type Estudiante struct {
	Nombre string
	Edad   int
	Dir    Direccion // Composición: valor embebido
	Notas  []float64
}

type Club struct {
	Nombre      string
	Estudiantes []Estudiante // Agregación: slice de estudiantes
}

func agregar(c *Club, e Estudiante) {
	c.Estudiantes = append(c.Estudiantes, e)
}

// Parte 3: Copia frente a puntero
func cumplirAniosCopia(e Estudiante) {
	e.Edad += 1
}

func cumplirAnios(e *Estudiante) {
	e.Edad += 1
}

func imprimirEdades(titulo string, estudiantes []Estudiante) {
	fmt.Printf("--- %s ---\n", titulo)
	for _, est := range estudiantes {
		fmt.Printf("%s: %d años\n", est.Nombre, est.Edad)
	}
}

func main() {
	// Parte 2: Crear el club y agregar los 3 estudiantes
	club := Club{
		Nombre: "Gophers UIDE",
	}

	agregar(&club, Estudiante{
		Nombre: "Ana",
		Edad:   20,
		Dir:    Direccion{Ciudad: "Quito", Calle: "Av. Sol"},
		Notas:  []float64{8, 9},
	})
	agregar(&club, Estudiante{
		Nombre: "Luis",
		Edad:   22,
		Dir:    Direccion{Ciudad: "Guayaquil", Calle: "Calle 10"},
		Notas:  []float64{6, 7},
	})
	agregar(&club, Estudiante{
		Nombre: "Eva",
		Edad:   19,
		Dir:    Direccion{Ciudad: "Cuenca", Calle: "Av. Luna"},
		Notas:  []float64{9.5},
	})

	fmt.Printf("Club: %s | Cantidad de estudiantes: %d\n\n", club.Nombre, len(club.Estudiantes))

	// Parte 3: Llamadas sobre el primer estudiante del slice
	fmt.Printf("Edad inicial de %s: %d\n", club.Estudiantes[0].Nombre, club.Estudiantes[0].Edad)

	cumplirAniosCopia(club.Estudiantes[0])
	fmt.Printf("Tras cumplirAniosCopia: %d\n", club.Estudiantes[0].Edad)

	cumplirAnios(&club.Estudiantes[0])
	fmt.Printf("Tras cumplirAnios (puntero): %d\n\n", club.Estudiantes[0].Edad)

	// Parte 4: Recorrido con range (falla por copia de valor)
	for _, e := range club.Estudiantes {
		e.Edad += 10
	}
	imprimirEdades("Después de range con copia (sin cambio real)", club.Estudiantes)

	// Parte 4: Recorrido corregido usando índice
	for i := range club.Estudiantes {
		club.Estudiantes[i].Edad += 10
	}
	imprimirEdades("Después de range con índice (+10 real)", club.Estudiantes)

	fmt.Println()

	// Parte 4: Map porNombre y consulta con comma-ok
	porNombre := make(map[string]Estudiante)
	for _, e := range club.Estudiantes {
		porNombre[e.Nombre] = e
	}

	if eva, ok := porNombre["Eva"]; ok {
		fmt.Printf("Ciudad de Eva: %s\n", eva.Dir.Ciudad)
		eva.Edad += 1
		porNombre["Eva"] = eva
	}

	fmt.Printf("Edad de Eva almacenada en el map: %d\n", porNombre["Eva"].Edad)
}
