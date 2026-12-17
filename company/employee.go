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

	func (f FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full-time #%d: %s, salary: %d", f.ID, f.Name, f.MonthlySalary)
    }

	type PartTimeEmployee struct{
		ID uint64
		Name string
		HourlyRate int
		HoursWorked int
	}

	func (p PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Part-time #%d: %s, total: %d", p.ID, p.Name, p.HourlyRate*p.HoursWorked)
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
			return fmt.Errorf("the ID %d already exists", id)
		}
		c.employees[id] = e
		return nil
	}

	func(c *Company) ListEmployees(){
		for _, e := range c.employees{
			fmt.Println(e.GetDetails())
		}
	}	

	func Test() {
	comp := NewCompany()
	_ = comp.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Alex", MonthlySalary: 4000})
	_ = comp.AddEmployee(2, PartTimeEmployee{ID: 2, Name: "Dana", HourlyRate: 25, HoursWorked: 40})
	comp.ListEmployees()
}