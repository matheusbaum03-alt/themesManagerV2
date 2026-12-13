package main

import (
	"fmt"
	"log"

	"themes/thmFile"
)

func main() {
	err := thmFile.ValidateThm("./sha256", "./theme.thm")
	if err != nil {
		log.Fatal(err.Error())
	}
	fmt.Println("Did well")
}
