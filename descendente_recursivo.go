package main

import (
	"fmt"
	"unicode"
)

var input string
var pos int

func E() bool {
	if !T() {
		return false
	}

	if pos < len(input) && input[pos] == '+' {
		pos++
		return E()
	}

	return true
}

func T() bool {

	if pos < len(input) && unicode.IsDigit(rune(input[pos])) {

		for pos < len(input) && unicode.IsDigit(rune(input[pos])) {
			pos++
		}

		return true
	}

	return false
}

func main() {

	expresiones := []string{
		"3+5",
		"10+20",
		"7+",
	}

	for _, e := range expresiones {

		input = e
		pos = 0

		valido := E() && pos == len(input)

		fmt.Println("Expresión:", e)

		if valido {
			fmt.Println("✔ Sintaxis correcta")
		} else {
			fmt.Println("✖ Error sintáctico")
		}

		fmt.Println()
	}
}
