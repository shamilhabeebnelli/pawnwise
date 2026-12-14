package main

import (
	"os"

	"github.com/shamilhabeebnelli/pawnwise"
)

func main() {
	pawnwise.UCI(os.Stdin, os.Stdout)
}
