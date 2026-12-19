package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/MaksimKosarevHSE/nginxctl/internal/processor"
)

func main() {
	args := os.Args

	if err := processor.Run(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
