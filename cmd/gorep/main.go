package main

import (
	"fmt"
	"os"

	"gorep/internal/cli"
	"gorep/internal/search"
)

func main() {
	config := cli.Parse()

	results, err := search.Run(config)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	for _, line := range results {
		fmt.Println(line)
	}
}
