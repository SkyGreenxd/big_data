package main

import (
	"fmt"
	"os"

	"github.com/SkyGreenxd/bigdata/internal/pr3"
)

func main() {
	if err := pr3.Run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
