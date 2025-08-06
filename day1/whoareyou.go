package main

import "fmt"

func main() {

	var idade int
	var nome string

	//entrada de dados
	fmt.Print("Digite seu nome: ")
	fmt.Scanln(&nome)

	fmt.Print("Digite sua idade: ")
	fmt.Scanln(&idade)

	//saída formatada
	fmt.Printf("Olá, %s! Você tem %d anos.\n", nome, idade)
}
