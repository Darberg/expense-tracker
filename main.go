package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/Darberg/expense-tracker/cli"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: expense-tracker <command> [args...]")
		return
	}

	command := strings.ToLower(os.Args[1])
	args := os.Args[2:]

	commands := map[string]func(...string){
		"add":     cli.Add,
		"list":    cli.List,
		"summary": cli.Summary,
		"delete":  cli.Delete,
	}

	if fn, ok := commands[command]; ok {
		fn(args...)
	} else {
		fmt.Println("Unknown command:", command)
	}
}
