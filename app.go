package main

import (
	"fmt"
	"learning-go/entities"
)

func App() {
	persona := entities.Persona{
		Nombre:   "Juan",
		Apellido: "Perez",
		Edad:     28,
	}

	elemento := entities.TipoElemento{
		Nombre: "Elemento1",
	}

	persona.CumplirAnios()
	fmt.Println("Edad despues de cumplir anios:", persona.Edad)
	fmt.Println("Tipo de elemento:", elemento.Nombre)

	fmt.Println(persona.Saludar())
}