package cli

import (
	"fmt"
	"strconv"
	"time"

	"github.com/Darberg/expense-tracker/repository"
)

func Add(args ...string) {

	validArgs := map[string]bool{
		"--description": true,
		"--amount":      true,
	}

	validatedArgs := validator(validArgs, args...)

	description := ""
	amount := ""

	for i, v := range validatedArgs {
		switch v {
		case "--description":
			description = validatedArgs[i+1]

		case "--amount":
			amount = validatedArgs[i+1]
		}
	}

	expence := new(repository.Expence)
	expence.Id = repository.UUID()
	expence.Amount = amount
	expence.Description = description
	expence.Date = time.Now().Format("2006/02/01")
	repository.Save(*expence)
}

func List(args ...string) {
	result, err := repository.Get()
	if err != nil {
		fmt.Errorf("An Error occured during receive the list: %s", err)
		return
	}

	spaces := "         "
	fmt.Printf("ID%sDate%sDescription%sAmount", spaces, spaces, spaces)
	for _, v := range result {
		fmt.Println()
		fmt.Printf("%d%s%s%s%s%s%s", v.Id, spaces, v.Date, spaces, v.Description, spaces, v.Amount)
		fmt.Println()
	}
}

func Summary(args ...string) {
	expenses, err := repository.Get()
	if err != nil {
		fmt.Println("Error reading expenses:", err)
		return
	}

	var monthFilter int
	useMonthFilter := false

	for i, v := range args {
		if v == "--month" && i+1 < len(args) {
			m, err := strconv.Atoi(args[i+1])
			if err == nil {
				monthFilter = m
				useMonthFilter = true
			}
		}
	}

	total := 0.0

	for _, e := range expenses {
		amount, err := strconv.ParseFloat(e.Amount, 64)
		if err != nil {
			continue
		}

		if useMonthFilter {
			t, err := time.Parse("2006/01/02", e.Date)
			if err != nil {
				continue
			}

			if int(t.Month()) != monthFilter {
				continue
			}
		}

		total += amount
	}

	if useMonthFilter {
		monthName := time.Month(monthFilter).String()
		fmt.Printf("Total expenses for %s: $%.2f\n", monthName, total)
		return
	}

	fmt.Printf("Total expenses: $%.2f\n", total)
}

func Delete(args ...string) {

	validArgs := map[string]bool{
		"--id": true,
	}
	validated := validator(validArgs, args...)

	for i, v := range validated {
		if v == "--id" {
			id, err := strconv.Atoi(validated[i+1])
			if err != nil {
				panic(err)
			}
			repository.Delete(id)
			return
		}
	}
}

func validator(validOption map[string]bool, args ...string) []string {
	result := make([]string, 0, len(args))

	for i, v := range args {
		if validOption[v] {
			result = append(result, v, args[i+1])
		}
	}

	return result
}
