package main

import "fmt"

func DobrarValor(namber float64) float64 {
	return namber * 2
}

func main() {

	var K float64

	fmt.Printf("Digite o numero a ser dobrado: ")
	fmt.Scanf("%f", &K)

	resultado := DobrarValor(K)
	fmt.Println("O dobro é: ", resultado)

}
