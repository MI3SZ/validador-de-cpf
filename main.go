package main

import (
	"fmt"
	"regexp"
)

func main() {
	var cpf string
	regexcpf := regexp.MustCompile(`^([0-9]{3}\.?[0-9]{3}\.?[0-9]{3}-?[0-9]{2})$`)

	fmt.Print("Digite seu CPF: ")
	fmt.Scanln(&cpf)

	if regexcpf.MatchString(cpf) {
		fmt.Println("CPF válido")
	} else {
		fmt.Println("CPF inválido")
	}
}
