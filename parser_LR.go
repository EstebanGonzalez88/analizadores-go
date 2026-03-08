package main

import (
	"fmt"
)

func esNumero(c byte) bool {
	return c >= '0' && c <= '9'
}

func parserLR(cadena string) {

	pila := []string{}

	for i := 0; i < len(cadena); i++ {

		c := cadena[i]

		if esNumero(c) {
			pila = append(pila, "num")
		} else if c == '+' {
			pila = append(pila, "+")
		}

		reducir(&pila)
	}

	reducir(&pila)

	if len(pila) == 1 && pila[0] == "E" {
		fmt.Println("Cadena válida")
	} else {
		fmt.Println("Error sintáctico")
	}
}

func reducir(pila *[]string) {

	for {

		n := len(*pila)

		if n >= 1 && (*pila)[n-1] == "num" {
			(*pila)[n-1] = "E"
		} else if n >= 3 &&
			(*pila)[n-3] == "E" &&
			(*pila)[n-2] == "+" &&
			(*pila)[n-1] == "E" {

			*pila = (*pila)[:n-3]
			*pila = append(*pila, "E")

		} else {
			break
		}
	}
}

func main() {

	parserLR("3+5")
	parserLR("8+2+4")
	parserLR("5+")
}
