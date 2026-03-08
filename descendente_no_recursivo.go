package main

import (
	"fmt"
)

func analizar(cadena string) {

	pila := []string{"$", "E"}
	input := cadena + "$"

	i := 0

	for len(pila) > 0 {

		tope := pila[len(pila)-1]
		simbolo := string(input[i])

		if tope == simbolo {
			pila = pila[:len(pila)-1]
			i++
		} else if tope == "E" {

			pila = pila[:len(pila)-1]
			pila = append(pila, "E")
			pila = append(pila, "+")
			pila = append(pila, "T")

		} else if tope == "T" {

			pila = pila[:len(pila)-1]
			pila = append(pila, "num")

		} else if tope == "num" {

			if simbolo >= "0" && simbolo <= "9" {
				pila = pila[:len(pila)-1]
				i++
			} else {
				fmt.Println("Error sintáctico")
				return
			}

		} else {
			fmt.Println("Error sintáctico")
			return
		}

		if simbolo == "$" && len(pila) == 0 {
			break
		}
	}

	fmt.Println("Cadena válida")
}

func main() {

	analizar("3+5")
}
