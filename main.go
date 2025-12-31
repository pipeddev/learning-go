package main

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"
)

func main2() {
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


/* conditionales*/

func main3() {
	// defer: se ejecuta al final de la funcion
	defer fmt.Println("FIN")
	// Condicional if-else
	// Assetive / negative programming
	edad := 20
	if edad < 18 {
		fmt.Println("Eres menor de edad")
		return
	} 

	fmt.Println("Eres mayor de edad")

	// Bucle for
	for i := 0; i < 5; i++ {
		fmt.Printf("Iteracion: %d\n", i)
	}

	// Bucle tipo while
	n := 0
	for n < 3 {
		fmt.Printf("While Iteracion: %d\n", n)
		n++
	}

	// Bucle infinito con break
	n = 0
	for {
		n++

		if n == 5 {
			continue
		}

		fmt.Printf("n en bucle infinito: %d\n", n)

		if n > 7 {
			break
		} 
	}

	// Range
	slices := []string{"uno", "dos", "tres"}

	for index, value := range slices {
		fmt.Printf("Index: %d, Value: %s\n", index, value)
	}

	// Switch
	valor := 2
	switch valor {
	case 1:
		fmt.Println("Valor es uno")
	case 2:
		fmt.Println("Valor es dos")
	default:
		fmt.Println("Valor no es ni uno ni dos")
	}
}

/*Funciones*/

// function classic
//func suma(a, b int) int {
func suma(a int, b int) int {
	return a + b
}

// function que devuelve más de un valor.
func dividir(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("no se puede dividir por cero")
	}

	cociente := a / b
	
	return cociente, nil
}

// function con numero variable de argumentos
func imprimirNombres(nombres ...string) {
	for _, nombre := range nombres {
		fmt.Println("Nombre:", nombre)
	}
}

// Ejemplo de closure
func contador() func() int {
	contador := 0
	return func() int {
		contador++
		return contador
	}
}

type Rectangulo struct {
	Ancho, Alto float64
}

func (r Rectangulo) Area() float64 {
	return r.Ancho * r.Alto
}

func main4(){
	resultado := suma(3, 5)
	fmt.Println("Resultado de la suma:", resultado)

	cociente, error  := dividir(10, 0)
	if error != nil {
		fmt.Println("Error al dividir:", error)
	} else {
		fmt.Println("Cociente:", cociente)
	}

	imprimirNombres("Ana", "Luis", "Carlos")

	// Uso del closure
	contar := contador()
	fmt.Println("Contador:", contar())
	fmt.Println("Contador:", contar())
	fmt.Println("Contador:", contar())

	rect:= Rectangulo{Ancho: 5, Alto: 10}
	fmt.Println("Area del rectangulo:", rect.Area())
	
}


/*Punteros*/
// * -> Puntero
// & -> Direccion de memoria

func incrementar(numero *int) {
	// NUNCA modifiques el argumento directamente
	*numero++
}

// queremos modificar el valor original
// 

func main5() {
	valor := 10
	fmt.Println("Valor antes de incrementar:", valor)
	incrementar(&valor)
	fmt.Println("Valor despues de incrementar:", valor)

	// new() -> reservar espacio en memoria para un tipo de dato
	puntero := new(int) // puntero int inicializado en 0
	fmt.Println("Valor del puntero:", *puntero)
	*puntero = 42
	fmt.Println("Valor del puntero:", *puntero)
	
}

/*Interfaces*/

// las interfaces NO se implementan al menos manualmente.
// las interfaces se cumplen

type Forma interface{
	Area() float64
}

type Circulo struct {
	Radio float64
}

func (c Circulo) Area() float64 {
	return math.Pi * c.Radio * c.Radio
}

func imprimirArea(f Forma) {
	fmt.Printf("Area: %.2f\n", f.Area())
}

func main6() {
	c := Circulo{Radio: 5}
	imprimirArea(c)
}


/* Concurrencia*/

// go => lanzar una goroutine (hilo ligero)
// GoRoutine => función que se ejecuta de manera concurrente
// Channel => pra comunicación entre goroutines

func decirHola(canal chan<- string) {
	time.Sleep(1 * time.Second)

	canal <- "Hola desde la goroutine!"
}

func imprimirMensaje(canal <-chan string) {
	fmt.Println("Esperando mensaje...")
	mensaje := <-canal
	fmt.Println(mensaje)
}

func main7() {
	canal := make(chan string)
	
	go decirHola(canal)
	imprimirMensaje(canal)
	
	canal2 := make(chan int)

	go func() {
		for i := 0; i < 5; i++ {
			canal2 <- i
		}

		close(canal2)
	}()

	

	for num := range canal2 {
		fmt.Println("Numero recibido:", num)
	}


	// Ejemplo de Mutex

	var contador int
	var mu sync.RWMutex // para reservar recursos

	// Writer

	go func() {
		for i := 0; i < 5; i++ {
			mu.Lock()
			contador++
			mu.Unlock()
			time.Sleep(100 * time.Millisecond)
		}
	}()

	// Reader

	for i := 0; i < 3; i++ {
		go func(id int) {
			for j := 0; j < 5; j++ {
				mu.RLock()
				fmt.Printf("Goroutine %d - Contador: %d\n", id, contador)
				mu.RUnlock()
				time.Sleep(150 * time.Millisecond)
			}
		}(i)
	}

	time.Sleep(2 * time.Second)
}


/* Paquetes */

func main() {
	App()
}