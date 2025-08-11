package main

import "fmt"

func main() {

	var N int
	var soma int

	fmt.Print("Digite um número: ")
	fmt.Scanln(&N)

	for i := 0; i <= N; i++ {
		if i%2 == 0 {
			soma += i
		}
	}

	fmt.Println("A soma dos números pares é:", soma)

}
