package main

import (
	"fmt"
	"github.com/feralonsomaccari/my-cli-tools/commands"
	"os"
)

func main() {

	arguments := os.Args

	if len(arguments) < 2 {
		fmt.Println("Usage: ftools <tool>")
	}

	switch arguments[1] {
	case "openrep":
		commands.OpenRepository()
	case "openpr":
		commands.OpenPR()
	case "openjira":
		commands.OpenJira()
	case "openpaas":
		commands.OpenPAAS()
	default:
		fmt.Println("Uknown command:", arguments[1])
	}

}
