package bank

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

func readAmount(scanner *bufio.Scanner) (float64, error) {
	fmt.Print("Amount: ")
	scanner.Scan()
	text := strings.TrimSpace(scanner.Text())
	return strconv.ParseFloat(text, 64)
}

func (a *BankAccount) Menu(scanner *bufio.Scanner) {
	for {
		fmt.Println("=== Bank ===")
		fmt.Println("1. Deposit 2. Withdraw 3. Balance 4. Transaction history 0. Back")
		fmt.Print("> ")
		if !scanner.Scan() {
			return
		}
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			amount, err := readAmount(scanner)
			if err != nil {
				fmt.Println("Error: invalid number")
				continue
			}
			err = a.Deposit(amount)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Deposit successful.")
			}
		case "2":
			amount, err := readAmount(scanner)
			if err != nil {
				fmt.Println("Error: invalid number")
				continue
			}
			err = a.Withdraw(amount)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Withdrawal successful.")
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", a.GetBalance())
		case "4":
			if len(a.Transactions) == 0 {
				fmt.Println("No transactions yet.")
			}
			for i, t := range a.Transactions {
				fmt.Printf("%d. %s %.2f\n", i+1, t.Type, t.Amount)
			}
		case "0":
			return
		default:
			fmt.Println("Unknown option")
		}
	}
}
