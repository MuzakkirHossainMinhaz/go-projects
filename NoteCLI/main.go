package main

import (
	"fmt"
	"os"

	"NoteCLI/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}
}
