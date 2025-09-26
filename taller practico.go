package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func conversor() {

	op := 0
	var cant float64
	for {
		fmt.Print("Escoja una opción:\n1) Euros \n2) Libras Esterlinas\n3) Wones\n4) Bitcoin\n0) Salir\n")
		fmt.Scan(&op)
		if op == 0 {
			fmt.Print("Gracias por usar el conversor, adiós.")
			break
		} else {
			fmt.Print("Ingrese la cantidad de dólares que desea convertir: $")
			fmt.Scan(&cant)

			switch op {
			case 1:
				cant *= 0.86
				fmt.Printf("Dólares: $%.2f\nEuros: €%.2f\n\n", cant/0.86, cant)
			case 2:
				cant *= 0.75
				fmt.Printf("Dólares: $%.2f\nLibras esterlinas: £%.2f\n\n", cant/0.75, cant)
			case 3:
				cant *= 1409.58
				fmt.Printf("Dólares: $%.2f\nWones: ₩%.2f\n\n", cant/1409.58, cant)
			case 4:
				cant *= 0.0000091
				fmt.Printf("Dólares: $%.2f\nBitcoins: ₿%f\n\n", cant/0.0000091, cant)
			}
		}

	}

}

func vocales() {
	lect := bufio.NewReader(os.Stdin)
	a, e, i, o, u := 0, 0, 0, 0, 0

	fmt.Println("Contador de vocales.")
	println("Ingresa una frase")
	fra, er := lect.ReadString('\n')
	fra = strings.ToLower(fra)

	if er != nil {
		fmt.Print("Ha ocurrido un error al leer la frase, adios.")
		return
	} else {
		for _, carac := range fra {
			switch carac {
			case 'a':
				a++

			case 'e':
				e++
			case 'i':
				i++
			case 'o':
				o++
			case 'u':
				u++
			}

		}
		fmt.Print("\nCantidad de Vocales en la frase: ", fra)
		fmt.Printf("a: %d\n", a)
		fmt.Printf("e: %d\n", e)
		fmt.Printf("i: %d\n", i)
		fmt.Printf("o: %d\n", o)
		fmt.Printf("u: %d\n", u)

	}
}
