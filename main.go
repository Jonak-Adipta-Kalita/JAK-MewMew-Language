package main

import (
	"os"

	"github.com/Jonak-Adipta-Kalita/JAK-MewMew-Language/repl"
)

func main() {
	repl.Start(os.Stdin, os.Stdout)
}
