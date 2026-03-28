package main

import "os"

func main() {
	if err := newRootCmd().Execute(); err != nil {
		// cobra already prints the error; ensure we return a non-zero exit code.
		os.Exit(1)
	}
}

