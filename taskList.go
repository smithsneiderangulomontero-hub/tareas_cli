package main

import (
	"bufio"
	"fmt"
	"os"
)

type Tarea struct {
	ID     int
	Nombre string
	Hecha  bool
}

// Nuestra "base de datos" temporal
var lista []Tarea
var ultimoID int

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n--- GESTOR DE TAREAS CLI ---")
		fmt.Println("1. Agregar tarea")
		fmt.Println("2. Listar tareas")
		fmt.Println("3. Salir")
		fmt.Print("Elige una opción: ")

		scanner.Scan()
		opcion := scanner.Text()

		switch opcion {
		case "1":
			fmt.Print("Nombre de la tarea: ")
			scanner.Scan()
			nombre := scanner.Text()
			agregarTarea(nombre)
		case "2":
			listarTareas()
		case "3":
			fmt.Println("¡Adiós!")
			return
		default:
			fmt.Println("Opción no válida")
		}
	}
}

func agregarTarea(nombre string) {
	ultimoID++
	nueva := Tarea{
		ID:     ultimoID,
		Nombre: nombre,
		Hecha:  false,
	}
	lista = append(lista, nueva)
	fmt.Println("✅ Tarea agregada con éxito.")
}

func listarTareas() {
	if len(lista) == 0 {
		fmt.Println("No hay tareas pendientes.")
		return
	}
	fmt.Println("\n--- TUS TAREAS ---")
	for _, t := range lista {
		estado := " "
		if t.Hecha {
			estado = "X"
		}
		fmt.Printf("[%s] %d: %s\n", estado, t.ID, t.Nombre)
	}
}
