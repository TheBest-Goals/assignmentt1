package bank

import(
	"fmt"
)

type BankAccount struct{
	AccountNumber int
	HolderName string
	Balance float64
	Transactions []string
}

func (b *BankAccount) Deposit(amount float64) error{
	if amount <= 0 {
		return fmt.Errorf("deposit amount should be greater than 0", amount)
	}
	b.Balance += amount
	b.Transactions = append(b.Transactions, fmt.Sprintf("Deposited: %.2f", amount))
	return nil
}






