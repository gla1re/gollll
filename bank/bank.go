package bank

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	transactions  []string
}

func NewBankAccount(number, holder string) *BankAccount {
	return &BankAccount{AccountNumber: number, HolderName: holder}
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be greater than 0")
	}
	a.Balance += amount
	a.transactions = append(a.transactions, fmt.Sprintf("deposit %.2f", amount))
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("withdrawal amount must be greater than 0")
	}
	if amount > a.Balance {
		return fmt.Errorf("insufficient funds: balance is %.2f", a.Balance)
	}
	a.Balance -= amount
	a.transactions = append(a.transactions, fmt.Sprintf("withdraw %.2f", amount))
	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func (a *BankAccount) Run() {
	scanner := bufio.NewScanner(os.Stdin)
	ask := func(prompt string) string {
		fmt.Print(prompt)
		scanner.Scan()
		return strings.TrimSpace(scanner.Text())
	}
	readAmount := func() (float64, bool) {
		var amount float64
		_, err := fmt.Sscanf(ask("Amount: "), "%f", &amount)
		if err != nil {
			fmt.Println("Error: invalid amount")
			return 0, false
		}
		return amount, true
	}

	for {
		fmt.Println("=== Bank ===")
		fmt.Println("1. Deposit 2. Withdraw 3. Balance 4. History 0. Back")
		switch ask("> ") {
		case "1":
			if amt, ok := readAmount(); ok {
				if err := a.Deposit(amt); err != nil {
					fmt.Println("Error:", err)
				} else {
					fmt.Println("Deposited.")
				}
			}
		case "2":
			if amt, ok := readAmount(); ok {
				if err := a.Withdraw(amt); err != nil {
					fmt.Println("Error:", err)
				} else {
					fmt.Println("Withdrawn.")
				}
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", a.GetBalance())
		case "4":
			if len(a.transactions) == 0 {
				fmt.Println("No transactions.")
			}
			for _, t := range a.transactions {
				fmt.Println(t)
			}
		case "0":
			return
		default:
			fmt.Println("Invalid choice")
		}
	}
}
