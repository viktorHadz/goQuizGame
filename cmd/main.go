package main

import (
	"fmt"
	"os"
	"path/filepath"
)

type userAnswers struct {
	right int
	wrong int
}

type Quiz struct {
	csvContent []byte
	questions string 
	answers string
}

func check(e error) {
	if e != nil {
		panic(e)
	}
}
func main() {
	fmt.Printf("Welcome to the quiz!\n\n")

	entries, err := os.ReadDir("../quizes")
	check(err)

	fmt.Println("Available quizzes:")
	for _, e := range entries {
		if !e.IsDir() {
			fmt.Println("-", e.Name())
		}
	}

	var fileName string
	var quiz Quiz

	for {
		fmt.Print("\nType quiz name (without .csv): ")
		fmt.Scan(&fileName)

		f := filepath.Join("../quizes", fileName+".csv")

		quiz.csvContent, err = os.ReadFile(f)

		if err == nil {
			break
		}

		fmt.Println("File not found. Please try again.")
	}

	fmt.Printf("\nGreat! You chose the %v quiz.\n", fileName)
	fmt.Println("File contents:")
	fmt.Println(string(quiz.csvContent))

	// Separate questions and answers 
	// csvRead := csv.NewReader(f)

	// quizQuestions = make([]byte)
	//44 is ","

}
