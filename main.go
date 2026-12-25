package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Transaction struct {
	ID           int    `json:"id"`
	Type         string `json:"type"`
	AmountPaise  int64  `json:"amount_paise"`
	BalanceAfter int64  `json:"balance_after"`
}

type Account struct {
	Balance      int64         `json:"balance"`
	Transactions []Transaction `json:"transactions"`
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
	maxInt64 := int64(^uint64(0) >> 1)
	if rupees > (maxInt64-paise)/100 {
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

func saveAccount(account Account) error {
	data, err := json.MarshalIndent(account, "", "  ")
	if err != nil {
		return err
	}
	tempFile, err := os.CreateTemp(".", ".transactions-*.tmp")
	if err != nil {
		return err
	}
	tempName := tempFile.Name()
	defer os.Remove(tempName)
	defer tempFile.Close()
	if err := tempFile.Chmod(0600); err != nil {
		return err
	}
	if _, err := tempFile.Write(data); err != nil {
		return err
	}
	if err := tempFile.Sync(); err != nil {
		return err
	}
	if err := tempFile.Close(); err != nil {
		return err
	}
	if err := os.Rename(tempName, "transactions.json"); err != nil {
		return err
	}
	return nil
}

func loadAccount() (Account, error) {
	var account Account
	data, err := os.ReadFile("transactions.json")
	if err != nil {
		if os.IsNotExist(err) {
			return Account{
				Balance:      0,
				Transactions: []Transaction{},
			}, nil
		}
		return account, nil
	}
	err = json.Unmarshal(data, &account)
	if err != nil {
		return account, fmt.Errorf("could not read transaction data: %w", err)
	}
	if account.Transactions == nil {
		account.Transactions = []Transaction{}
	}
	return account, nil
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
	account, err := loadAccount()
	if err != nil {
		fmt.Println("Error loading account:", err)
		fmt.Println("Application stopped to protect existing data.")
		return
	}
	fmt.Println("================================")
	fmt.Println("       WELCOME TO FINTRACK")
	fmt.Println("================================")
	fmt.Println("Account data loaded successfully!")
	fmt.Println("Current Balance:", formatMoney(account.Balance))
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
			oldBalance := account.Balance
			oldCount := len(account.Transactions)
			account.Deposit(amount)
			err = saveAccount(account)
			if err != nil {
				account.Balance = oldBalance
				account.Transactions = account.Transactions[:oldCount]
				fmt.Println("Could not save transaction:", err)
				continue
			}
			fmt.Println("Deposit successful!")
			fmt.Println("New Balance:", formatMoney(account.Balance))
		case "3":
			fmt.Print("Enter withdrawal amount in INR: ")
			amount, err := parseAmount(readInput(reader))
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
			oldBalance := account.Balance
			oldCount := len(account.Transactions)
			err = account.Withdraw(amount)
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
			err = saveAccount(account)
			if err != nil {
				account.Balance = oldBalance
				account.Transactions = account.Transactions[:oldCount]
				fmt.Println("Could not save transaction:", err)
				continue
			}
			fmt.Println("Withdrawal successful!")
			fmt.Println("New Balance:", formatMoney(account.Balance))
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
