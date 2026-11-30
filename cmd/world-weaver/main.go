package main

import (
	"fmt"
	"os"

	"github.com/jdhunterae/world-weaver/internal/render"
)

const version = "0.1.0-dev"
const status = "Static World"

func main() {
	fmt.Println("==============================")
	fmt.Println("    WORLD WEAVER")
	fmt.Println("==============================")
	fmt.Println()
	fmt.Printf("Version: %s\n", version)
	fmt.Printf("Status: %s\n", status)
	fmt.Println()

	w, err := newDemoWorld()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize demo world: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("World dimensions: %d x %d\n", w.Width(), w.Height())
	fmt.Println()

	ascii, err := render.ASCII(w)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to render world: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(ascii)
	fmt.Println()
	fmt.Println("Every world has a story.")
	fmt.Println("Let's discover yours.")
}
