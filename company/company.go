package company

import "fmt"

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full-time | ID: %d | Name: %s | Monthly salary: %.2f",
		e.ID, e.Name, e.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	pay := e.HourlyRate * e.HoursWorked
	return fmt.Sprintf("Part-time | ID: %d | Name: %s | Rate: %.2f | Hours: %.1f | Pay: %.2f",
		e.ID, e.Name, e.HourlyRate, e.HoursWorked, pay)
}

type Company struct {
	Employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{Employees: make(map[uint64]Employee)}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.Employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.Employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	for _, e := range c.Employees {
		fmt.Println(e.GetDetails())
	}
}

func RunDemo() {
	c := NewCompany()

	err := c.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Aida", MonthlySalary: 500000})
	if err != nil {
		fmt.Println("Error:", err)
	}
	err = c.AddEmployee(2, PartTimeEmployee{ID: 2, Name: "Timur", HourlyRate: 2500, HoursWorked: 40})
	if err != nil {
		fmt.Println("Error:", err)
	}
	err = c.AddEmployee(1, PartTimeEmployee{ID: 1, Name: "Duplicate", HourlyRate: 1000, HoursWorked: 10})
	if err != nil {
		fmt.Println("Error:", err)
	}

	c.ListEmployees()
}
