package main

import (
	"fmt"
	"strings"
)

func main() {
	// numeros
	entero := 10
	decimal := 3.14
	suma := entero + int(decimal)

	// Textos
	mensaje := "Hola, "
	concatenado := mensaje + "mundo!"
	enMayusculas := strings.ToUpper(concatenado)

	// Booleanos
	esVerdadero := true
	esFalso := false
	condicion := esVerdadero && !esFalso

	// Arrays

	arrayFijo := [3]int{1,2,3}
	
	sliceVariable := []int{1,2,3,4,5}
	sliceVariable = append(sliceVariable, 6)

	// Mapas
	diccionario := map[string]int{
		"clave1": 1,
		"clave2": 2,
	}
	diccionario["clave3"] = 3
	
	// Structs
	type Persona struct {
		Nombre string
		Edad   int
	}

	// Crear una instancia de Persona
	persona := Persona{
		Nombre: "Felipe",
		Edad:   25,
	}
	persona.Edad = 30

	// Imprimir resultados

	fmt.Println("Suma", suma)
	fmt.Println("Concatenado:", concatenado)
	fmt.Println("En Mayusculas:", enMayusculas)
	fmt.Println("Condicion:", condicion)
	fmt.Println("Array Fijo:", arrayFijo)
	fmt.Println("Slice Variable:", sliceVariable)
	fmt.Println("Diccionario:", diccionario)
	fmt.Println("Persona:", persona)
}

// int, int64, int32, int16, int8. -> enteros | controlar el tamñano de los enteros.
// uint, uint64, uint32, uint16, uint8. -> enteros sin signo | controlar el tamaño de los enteros sin signo. cuando no queremos negativos
// float32, float64. -> numeros con decimales | controlar la precision de los numeros decimales 
// bool -> true or false | flag o condicional
// string -> cadena de texto | representa texto entre comillas dobles
// byte (alias for uint8) ==> uint8 => trabajar datos binarios
// rune (alias for int32, represents a Unicode code point) -> cuando queremos representar un solo caracter  que ocipa mas de un byte
// complex64, complex128 -> numeros complejos | operaciones matematicas avanzadas | N + iN


