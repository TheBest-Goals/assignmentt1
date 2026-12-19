package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"assik1/bank"
	"assik1/company"
	"assik1/library"
	"assik1/shapes"
)

func main() {
	reader := bufio.NewScanner(os.Stdin)

	lib := library.NewLibrary()
	acc := &bank.BankAccount{
		AccountNumber: 1001,
		HolderName:    "Demo User",
		Balance:       0,
	}

	for {
		fmt.Println("\n1. Library  2. Shapes  3. Company  4. Bank  0. Exit")
		fmt.Print("> ")
		if !reader.Scan() {
			return
		}
		choice := strings.TrimSpace(reader.Text())

		switch choice {
		case "1":
			library.RunMenu(lib)
		case "2":
			shapes.RunShapes()
		case "3":
			company.Test()
		case "4":
			bank.RunMenu(acc)
		case "0":
			return
		}
	}
}