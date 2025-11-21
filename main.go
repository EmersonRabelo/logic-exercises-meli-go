package main

import (
	"bufio"
	"fmt"
	"net/mail"
	"os"
	"strconv"
	"strings"
)

type Person struct {
	Name  string
	Email string
}

func main() {
	running := true
	for running {
		fmt.Println("Programs")
		fmt.Println("\t (0) Exit")
		fmt.Println("\t (1) Calculator")
		fmt.Println("\t (2) Table")
		fmt.Println("\t (3) Parity")
		fmt.Println("\t (4) Factorial")
		fmt.Println("\t (5) FizzBuzz")
		fmt.Println("\t (6) Word Counter")
		fmt.Println("\t (7) E-mail validator")

		fmt.Print("Choose the program: ")

		scanner := bufio.NewScanner(os.Stdin)
		scanner.Scan()
		var program string = scanner.Text()

		switch program {
		case "0":
			fmt.Println("Exiting...")
			running = false
		case "1":
			fmt.Print("\033[H\033[2J")
			calculator()
		case "2":
			fmt.Print("\033[H\033[2J")
			table()
		case "3":
			fmt.Print("\033[H\033[2J")
			parity()
		case "4":
			fmt.Print("\033[H\033[2J")
			factorial()
		case "5":
			fmt.Print("\033[H\033[2J")
			fizzBuzz()
		case "6":
			fmt.Print("\033[H\033[2J")
			for index, value := range wordCounter() {
				fmt.Printf(" %s : %d \n", index, value)
			}
		case "7":
			fmt.Print("\033[H\033[2J")
			structValidator()
		default:
			fmt.Println("Invalid operation.")
		}
	}
}

// Start Calculator
func calculator() {
	running := true
	for running {
		fmt.Println("Calculator")
		fmt.Println("\t (0) Exit")
		fmt.Println("\t (1) Sum")
		fmt.Println("\t (2) Subtraction")
		fmt.Println("\t (3) Multiplication")
		fmt.Println("\t (4) Division")

		fmt.Print("Choose the operation: ")

		scanner := bufio.NewScanner(os.Stdin)
		scanner.Scan()
		var operation string = scanner.Text()

		switch operation {
		case "0":
			fmt.Println("Exiting...")
			fmt.Print("\033[H\033[2J")
			running = false
		case "1":
			fmt.Print("First input: ")
			scanner.Scan()
			var firstInput string = scanner.Text()

			fmt.Print("Second input: ")
			scanner.Scan()
			var secondInput string = scanner.Text()

			firstInputInt, secondInputInt, err := inputHandler(firstInput, secondInput)
			if err != nil {
				fmt.Println(err)
				fmt.Println("Aborting...")
				running = false
			} else {
				fmt.Println("Some: ", sum(firstInputInt, secondInputInt))
			}

		case "2":

			fmt.Print("First input: ")
			scanner.Scan()
			var firstInput string = scanner.Text()

			fmt.Print("Second input: ")
			scanner.Scan()
			var secondInput string = scanner.Text()

			firstInputInt, secondInputInt, err := inputHandler(firstInput, secondInput)

			if err != nil {
				fmt.Println(err)
				fmt.Println("Aborting...")
				running = false
			} else {
				fmt.Println("Subtraction: ", subtraction(firstInputInt, secondInputInt))
			}

		case "3":
			fmt.Print("First input: ")
			scanner.Scan()
			var firstInput string = scanner.Text()

			fmt.Print("Second input: ")
			scanner.Scan()
			var secondInput string = scanner.Text()

			firstInputInt, secondInputInt, err := inputHandler(firstInput, secondInput)

			if err != nil {
				fmt.Println(err)
				fmt.Println("Aborting...")
				running = false
			} else {
				fmt.Println("Multiplication: ", multiplication(firstInputInt, secondInputInt))
			}

		case "4":
			fmt.Print("First input: ")
			scanner.Scan()
			var firstInput string = scanner.Text()

			fmt.Print("Second input: ")
			scanner.Scan()
			var secondInput string = scanner.Text()

			firstInputInt, secondInputInt, err := inputHandler(firstInput, secondInput)

			if err != nil {
				fmt.Println(err)
				fmt.Println("Aborting...")
				running = false
			} else {
				result, err := division(firstInputInt, secondInputInt)
				if err != nil {
					fmt.Println(err)
				} else {
					fmt.Println("Division: ", result)
				}
			}

		default:
			fmt.Println("Invalid operation.")
			running = false
		}

	}
}

func inputHandler(x string, y string) (int, int, error) {

	firstInput, firstErr := strconv.Atoi(x)

	if firstErr != nil {
		return 0, 1, fmt.Errorf("Converting error", x)
	}

	secondInput, secondErr := strconv.Atoi(y)

	if secondErr != nil {
		return 1, 0, fmt.Errorf("Converting error", y)
	}

	return firstInput, secondInput, nil
}

func sum(x int, y int) int {
	return x + y
}

func subtraction(x int, y int) int {
	return x - y
}

func multiplication(x int, y int) int {
	return x * y
}

func division(x int, y int) (float64, error) {
	if y == 0 {
		return 0.0, fmt.Errorf("Division by zero")
	}

	return float64(x) / float64(y), nil
}

// End Calculator

func fizzBuzz() {
	count := 100
	for i := 1; i <= count; i++ {

		if i%3 == 0 && i%5 == 0 {
			fmt.Println("FizzBuzz ", i)
		} else if i%3 == 0 {
			fmt.Println("Fizz ", i)
		} else if i%5 == 0 {
			fmt.Println("Buzz ", i)
		}
	}
}

func factorial() {
	fmt.Println("Factorial")
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("\t Input: ")
	scanner.Scan()
	number, err := strconv.Atoi(scanner.Text())

	if err != nil {
		fmt.Println("Conversion to int error ", err)
	} else {
		accumulator := 1
		for i := number; i >= 1; i-- {
			accumulator *= i
		}

		fmt.Println("Result: ", accumulator)
	}
}

func parity() {
	fmt.Println("Parity")
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Input: ")
	scanner.Scan()
	number, err := strconv.Atoi(scanner.Text())

	if err != nil {
		fmt.Println("Conversion to int error ", err)
	} else {
		if (number & 1) == 0 {
			fmt.Println("Is Even!")
		} else {
			fmt.Println("Is Odd!")
		}
	}
}

func table() {
	max := 10
	fmt.Println("Table")
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Input: ")
	scanner.Scan()
	number, err := strconv.Atoi(scanner.Text())

	if err != nil {
		fmt.Println("Conversion to int error ", err)
	} else {
		for i := 1; i <= max; i++ {
			fmt.Printf("\t %d x %d = %d \n", i, number, (i * number))
		}
	}
}

func wordCounter() map[string]int {
	fmt.Println("Word Counter")
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Sentence: ")
	scanner.Scan()
	var sentence string = scanner.Text()

	if len(sentence) == 0 {
		fmt.Println("Stop playing with me...")
		return nil
	}

	words := strings.Fields(sentence)
	counter := make(map[string]int)

	for _, word := range words {
		counter[strings.ToLower(word)]++
	}

	return counter
}

func isValidEmail(email *string) bool {
	_, err := mail.ParseAddress(*email)
	return err == nil
}

func structValidator() {
	fmt.Println("Validação de e-mail")
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Print("\t Name: ")
	scanner.Scan()
	name := scanner.Text()

	if len(name) == 0 {
		fmt.Println("Name is required.")
		return
	}

	fmt.Print("\t E-mail: ")
	scanner.Scan()
	email := scanner.Text()

	if len(email) == 0 {
		fmt.Println("E-mail is required.")
		return
	} else if !isValidEmail(&email) {
		fmt.Println("E-mail is invalid.")
		return
	}

	person := Person{Name: name, Email: email}

	fmt.Println("Validated!")
	fmt.Println(person)
}
