package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/gabbaserasyl123-dev/assignment1/bank"
	"github.com/gabbaserasyl123-dev/assignment1/company"
	"github.com/gabbaserasyl123-dev/assignment1/library"
	"github.com/gabbaserasyl123-dev/assignment1/shapes"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	lib := library.NewLibrary()
	comp := company.NewCompany()
	account := bank.NewBankAccount("12345", "Kim Yang")
	for {
		fmt.Println("=== Main menu ===")
		fmt.Println("1. Library 2. Shapes 3. Company 4. Bank 0. Exit")
		fmt.Print("> ")
		if !scanner.Scan() {
			return
		}

		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			lib.Menu(scanner)
		case "2":
			shapes.PrintAll()
		case "3":
			comp.Menu(scanner)
		case "4":
			account.Menu(scanner)
		case "0":
			fmt.Println("Bye")
			return
		default:
			fmt.Println("Unknown option")
		}
	}
}
