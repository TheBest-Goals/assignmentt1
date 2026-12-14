	package company

	import(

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