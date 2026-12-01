package main

import (
	"fmt"
	"os"

	"github.com/SkyGreenxd/bigdata/internal/pr4"
)

func main() {
	var err error
	if len(os.Args) > 1 && os.Args[1] == "upload" {
		err = pr4.Upload(os.Stdin)
	} else {
		err = pr4.Run(os.Args[1:], os.Stdin, os.Stdout)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
