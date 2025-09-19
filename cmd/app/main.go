package main

import (
	"fmt"
	"os"
	"statusChecker/internal/flagsReader"
	"statusChecker/internal/schemaInserter"
	"statusChecker/internal/statusChecker"
)

func main() {
	// Reading cli flags
	flags := flagsReader.NewFlags()
	flags.Read()

	// Exit with status 1 if no URLs provided
	if len(flags.URLs) == 0 {
		fmt.Fprintln(os.Stderr, "no URLs provided")
		os.Exit(1)
	}

	// Inserting a schema into a URL if it is not there
	flags.URLs = schemaInserter.Insert(flags.URLs)

	checker := statusChecker.NewStatusChecker(flags.URLs)
	checker.CheckStatus()
	checker.Output(os.Stdout, flags)
}
