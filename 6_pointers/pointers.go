// Package pointers provides awesomeness
package pointers

import (
	"errors"
	"fmt"
)

type Bitcoin int

func (b Bitcoin) String() string {
	return fmt.Sprintf("%d BTC", b)
}

type Wallet struct {
	balance Bitcoin
}

func (w *Wallet) Deposit(amount Bitcoin) {
	w.balance += amount
}

var ErrInsufficientFunds = errors.New("insufficient funds")

func (w *Wallet) Withdraw(amount Bitcoin) error {
	diff := w.balance - amount

	if diff < 0 {
		return ErrInsufficientFunds
	}

	w.balance = diff
	return nil
}

func (w Wallet) Balance() Bitcoin {
	return w.balance
}

func ProcessWithdrawal(wallet *Wallet, accountID string, amount Bitcoin) error {
	if err := wallet.Withdraw(amount); err != nil {
		return fmt.Errorf("processing withdrawal for account %s: %w", accountID, err)
	}
	return nil
}
