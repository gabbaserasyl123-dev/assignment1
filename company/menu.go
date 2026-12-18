package company

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

func readText(scanner *bufio.Scanner, prompt string) string {
	fmt.Print(prompt)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}

func (c *Company) Menu(scanner *bufio.Scanner) {
	for {
		fmt.Println("=== Company ===")
		fmt.Println("1. Add full-time 2. Add part-time 3. List employees 0. Back")
		fmt.Print("> ")
		if !scanner.Scan() {
			return
		}
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			id, err := strconv.ParseUint(readText(scanner, "ID: "), 10, 64)
			if err != nil {
				fmt.Println("Error: invalid ID")
				continue
			}
			name := readText(scanner, "Name: ")
			salary, err := strconv.ParseFloat(readText(scanner, "Monthly salary: "), 64)
			if err != nil {
				fmt.Println("Error: invalid number")
				continue
			}
			err = c.AddEmployee(id, FullTimeEmployee{ID: id, Name: name, MonthlySalary: salary})
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Employee added.")
			}
		case "2":
			id, err := strconv.ParseUint(readText(scanner, "ID: "), 10, 64)
			if err != nil {
				fmt.Println("Error: invalid ID")
				continue
			}
			name := readText(scanner, "Name: ")
			rate, err := strconv.ParseFloat(readText(scanner, "Hourly rate: "), 64)
			if err != nil {
				fmt.Println("Error: invalid number")
				continue
			}
			hours, err := strconv.ParseFloat(readText(scanner, "Hours worked: "), 64)
			if err != nil {
				fmt.Println("Error: invalid number")
				continue
			}
			err = c.AddEmployee(id, PartTimeEmployee{ID: id, Name: name, HourlyRate: rate, HoursWorked: hours})
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Employee added.")
			}
		case "3":
			if len(c.Employees) == 0 {
				fmt.Println("No employees yet.")
			}
			c.ListEmployees()
		case "0":
			return
		default:
			fmt.Println("Unknown option")
		}
	}
}
