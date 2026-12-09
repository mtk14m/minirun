package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	fmt.Println("Bonjour", os.Args)
}

func versionLine(v string) string {
	return ""
}

type exitError struct{ code int }

func (e exitError) Error() string { return fmt.Sprintf("exit status %d", e.code) }

func exitCode(err error) int {
	return 1
}

func realMain(args []string, stdout, stderr io.Writer) int {
	return 1
}
