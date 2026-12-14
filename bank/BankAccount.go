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

func WithDraw(b *BankAccount, amount float64) error{
	if amount <= 0 {
		return fmt.Errorf("withdraw amount should be greater than 0", amount)
	}
	if amount > b.Balance {
		return fmt.Errorf("amount must be greater than the balance", amount, b.Balance)
	}
	b.Balance -= amount
	b.Transactions = append(b.Transactions, fmt.Sprintf("Withdrew: %.2f", amount))
	return nil
}

func (b *BankAccount) GetBalance() float64{
	return b.Balance
}





