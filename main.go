package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Transaction struct {
	ID           int
	Type         string
	AmountPaise  int64
	BalanceAfter int64
}

type Account struct {
	Balance      int64
	Transactions []Transaction
}

func readInput(reader *bufio.Reader) string {
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}

func parseAmount(input string) (int64, error) {
	parts := strings.Split(strings.TrimSpace(input), ".")
	if len(parts) > 2 || parts[0] == "" {
		return 0, fmt.Errorf("invalid amount")
	}
	rupees, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || rupees < 0 {
		return 0, fmt.Errorf("invalid amount")
	}
	paise := int64(0)
	if len(parts) == 2 {
		if len(parts[1]) == 0 || len(parts[1]) > 2 {
			return 0, fmt.Errorf("enter upto two decimal places")
		}
		fraction := parts[1]
		if len(fraction) == 1 {
			fraction += "0"
		}
		paise, err = strconv.ParseInt(fraction, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid amount")
		}
	}
	if rupees > (int64(^uint64(0)>>1)-paise)/100 {
		return 0, fmt.Errorf("amount is too large")
	}
	total := rupees*100 + paise
	if total <= 0 {
		return 0, fmt.Errorf("amount must be greater than zero")
	}
	return total, nil
}

func formatMoney(amount int64) string {
	return fmt.Sprintf("₹%d.%02d", amount/100, amount%100)
}

func (account *Account) Deposit(amount int64) {
	account.Balance += amount
	transaction := Transaction{
		ID:           len(account.Transactions) + 1,
		Type:         "Deposit",
		AmountPaise:  amount,
		BalanceAfter: account.Balance,
	}
	account.Transactions = append(account.Transactions, transaction)
}

func (account *Account) Withdraw(amount int64) error {
	if amount > account.Balance {
		return fmt.Errorf("insufficient balance")
	}
	account.Balance -= amount
	transaction := Transaction{
		ID:           len(account.Transactions) + 1,
		Type:         "Withdrawal",
		AmountPaise:  amount,
		BalanceAfter: account.Balance,
	}
	account.Transactions = append(account.Transactions, transaction)
	return nil
}

func (account *Account) ShowBalance() {
	fmt.Println("\nCurrent Balance:", formatMoney(account.Balance))
}

func (account *Account) ShowHistory() {
	fmt.Println("\n========== TRANSACTION HISTORY ==========")
	if len(account.Transactions) == 0 {
		fmt.Println("No transactions found.")
		return
	}
	for _, transaction := range account.Transactions {
		fmt.Printf(
			"ID: %d | Type: %s | Amount: %s | Balance: %s\n",
			transaction.ID,
			transaction.Type,
			formatMoney(transaction.AmountPaise),
			formatMoney(transaction.BalanceAfter),
		)
	}
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	account := Account{
		Balance:      0,
		Transactions: []Transaction{},
	}
	fmt.Println("================================")
	fmt.Println("       WELCOME TO FINTRACK")
	fmt.Println("================================")
	for {
		fmt.Println("\n1. Check Balance")
		fmt.Println("2. Deposit Money")
		fmt.Println("3. Withdraw Money")
		fmt.Println("4. Transaction History")
		fmt.Println("5. Exit")
		fmt.Print("\nChoose an option: ")
		choice := readInput(reader)
		switch choice {
		case "1":
			account.ShowBalance()
		case "2":
			fmt.Print("Enter deposit amount in INR: ")
			amount, err := parseAmount(readInput(reader))
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
			account.Deposit(amount)
			fmt.Println("Deposit successful!")
		case "3":
			fmt.Print("Enter withdrawal amount in INR: ")
			amount, err := parseAmount(readInput(reader))
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
			err = account.Withdraw(amount)
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
			fmt.Println("Withdrawal successful!")
		case "4":
			account.ShowHistory()
		case "5":
			fmt.Println("Thank you for using FinTrack!")
			return
		default:
			fmt.Println("Invalid option. Please try again.")
		}
	}
}
