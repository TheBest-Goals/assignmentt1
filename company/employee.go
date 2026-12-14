	package company

	import(
	"fmt"
	)

	type Employee interface{
		GetDetails() string
	}

	type FullTimeEmployee struct{
		ID uint64
		Name string
		MonthlySalary int
	}

	type PartTimeEmployee struct{
		ID string
		Name string
		HourlyRate int
		HoursWorked int
	}

		type Company struct{
		employees map[uint64]Employee
	}

	func NewCompany() *Company{
		return &Company{
			employees: make(map[uint64]Employee),
		}	
	}

	func(c *Company) AddEmployee(id uint64, e Employee) error {
		if _, exists := c.employees[id]; exists{
			return fmt.Errorf("the ID already exists", id)
		}
		c.employees[id] = e
		return nil
	}

	func(c *Company) ListEmployees(e Employee){
		for _, e := range c.employees{
			fmt.Printf(e.GetDetails())
		}
	}	