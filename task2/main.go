package main

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type Money int

func (m Money) String() string {
	digits := strconv.Itoa(int(m))
	sign := ""
	if m < 0 {
		sign, digits = "-", digits[1:]
	}

	var groups []string
	for len(digits) > 3 {
		groups = append(groups, digits[len(digits)-3:])
		digits = digits[:len(digits)-3]
	}
	groups = append(groups, digits)
	slices.Reverse(groups)

	return sign + strings.Join(groups, " ") + " KZT"
}

const (
	MaxBooks = 3
	FinePerDay Money = 100
)

type Account struct {
	Name     string
	Borrowed []int
	Fines    Money
}

func (a *Account) Borrow(id int) error {
	switch {
	case a.Fines > 0:
		return fmt.Errorf("%s has unpaid fines of %v", a.Name, a.Fines)
	case len(a.Borrowed) >= MaxBooks:
		return fmt.Errorf("%s has reached the limit of %d books", a.Name, MaxBooks)
	case slices.Contains(a.Borrowed, id):
		return fmt.Errorf("book %d is already borrowed by %s", id, a.Name)
	}
	a.Borrowed = append(a.Borrowed, id)
	return nil
}

func (a *Account) Return(id, daysLate int) error {
	if daysLate < 0 {
		return errors.New("days late must not be negative")
	}
	i := slices.Index(a.Borrowed, id)
	if i < 0 {
		return fmt.Errorf("%s has not borrowed book %d", a.Name, id)
	}
	a.Borrowed = slices.Delete(a.Borrowed, i, i+1)
	a.Fines += Money(daysLate) * FinePerDay
	return nil
}

func (a *Account) Pay(amount Money) (change Money, err error) {
	if amount <= 0 {
		return 0, fmt.Errorf("payment must be positive, got %v", amount)
	}
	if amount > a.Fines {
		change = amount - a.Fines
		a.Fines = 0
		return change, nil
	}
	a.Fines -= amount
	return 0, nil
}

func (a Account) String() string {
	return fmt.Sprintf("%s: %d book(s) %v, fines %v", a.Name, len(a.Borrowed), a.Borrowed, a.Fines)
}

func report(err error) {
	if err != nil {
		fmt.Println("error:", err)
	}
}

func pay(a *Account, amount Money) {
	change, err := a.Pay(amount)
	fmt.Printf("paid %v, change: %v %v\n", amount, change, err)
}

func main() {
	fmt.Printf("%v | %v | %v | %v\n", Money(1250000), Money(-500), Money(0), Money(999))

	a := &Account{Name: "Aruzhan"}
	for _, id := range []int{101, 205, 101, 310, 412} {
		report(a.Borrow(id))
	}
	fmt.Println(a)

	report(a.Return(205, 4))
	report(a.Return(999, 0))
	fmt.Println(a)

	report(a.Borrow(500))
	pay(a, 300)
	pay(a, 1000)
	report(a.Borrow(500))
	fmt.Println(a)
}
