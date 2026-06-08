package repository

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Expence struct {
	Id          int
	Description string
	Amount      string
	Date        string
}

func Get() ([]Expence, error) {
	expences := readAndParse()
	return expences, nil
}

func Save(data Expence) {
	writeToFile(data)
}

func Delete(id int) {
	expnces, err := Get()
	if err != nil {
		panic(err)
	}

	result := make([]Expence, 0, len(expnces))
	for _, v := range expnces {
		if v.Id != id {
			result = append(result, v)
		}
	}

	bt, err := json.Marshal(result)
	if err != nil {
		panic(err)
	}

	err = os.WriteFile(getPath(), bt, 0644)
	if err != nil {
		panic(err)
	}
}

func getPath() string {

	currentDir, err := os.Getwd()
	if err != nil {
		fmt.Errorf("An error occured %s", err)
	}
	return filepath.Join(currentDir, "repository", "storage.json")
}

func readAndParse() []Expence {
	b, err := os.ReadFile(getPath())

	if err != nil {
		panic(err)
	}

	var data []Expence
	json.Unmarshal(b, &data)

	return data
}

func writeToFile(data Expence) {
	expences, err := Get()
	if err != nil {
		expences = []Expence{}
	}

	expences = append(expences, data)

	bt, err := json.Marshal(expences)
	if err != nil {
		panic(err)
	}

	err = os.WriteFile(getPath(), bt, 0644)
	if err != nil {
		panic(err)
	}
}

func UUID() int {
	expences, _ := Get()

	if len(expences) == 0 {
		return 1
	}

	return expences[len(expences)-1].Id + 1
}
