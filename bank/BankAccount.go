package bank

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type BankAccount struct {
	AccountNumber int
	HolderName    string
	Balance       float64
	Transactions  []string
}

func (b *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("deposit amount should be greater than 0 (got %.2f)", amount)
	}
	b.Balance += amount
	b.Transactions = append(b.Transactions, fmt.Sprintf("Deposited: %.2f", amount))
	return nil
}

func (b *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("withdraw amount should be greater than 0 (got %.2f)", amount)
	}
	if amount > b.Balance {
		return fmt.Errorf("insufficient funds: requested %.2f, balance %.2f", amount, b.Balance)
	}
	b.Balance -= amount
	b.Transactions = append(b.Transactions, fmt.Sprintf("Withdrew: %.2f", amount))
	return nil
}

func (b *BankAccount) GetBalance() float64 {
	return b.Balance
}

func RunMenu(acc *BankAccount) {
	reader := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back")
		fmt.Print("> ")
		if !reader.Scan() {
			return
		}
		choice := strings.TrimSpace(reader.Text())

		switch choice {
		case "1":
			fmt.Print("Amount: ")
			if !reader.Scan() {
				return
			}
			amount, err := strconv.ParseFloat(strings.TrimSpace(reader.Text()), 64)
			if err != nil {
				fmt.Println("Error: invalid number")
				continue
			}
			if err := acc.Deposit(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Deposited.")
			}

		case "2":
			fmt.Print("Amount: ")
			if !reader.Scan() {
				return
			}
			amount, err := strconv.ParseFloat(strings.TrimSpace(reader.Text()), 64)
			if err != nil {
				fmt.Println("Error: invalid number")
				continue
			}
			if err := acc.Withdraw(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Withdrew.")
			}

		case "3":
			fmt.Printf("Balance: %.2f\n", acc.GetBalance())

		case "4":
			if len(acc.Transactions) == 0 {
				fmt.Println("No transactions yet.")
				continue
			}
			for _, tx := range acc.Transactions {
				fmt.Println(tx)
			}

		case "0":
			return
		}
	}
}