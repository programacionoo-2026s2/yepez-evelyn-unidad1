```mermaid
classDiagram
    class Direccion {
        + Ciudad: string
        + Calle: string
    }

    class Estudiante {
        + Nombre: string
        + Edad: int
        + Notas: []float64
    }

    class Club {
        + Nombre: string
    }

    Estudiante "1" *-- "1" Direccion : dir
    Club "1" o-- "0..*" Estudiante : estudiantes
```
