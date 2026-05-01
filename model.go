package main

import "time"

const (
	TypeIncome  = "income"
	TypeExpense = "expense"
	TypeSalary  = "salary"
)

type Record struct {
	Type        string  `json:"type"`
	Amount      float64 `json:"amount"`
	Description string  `json:"description"`
	Date        string  `json:"date"`
}

type DataStore struct {
	Records  []Record         `json:"records"`
	Stocks   []StockItem      `json:"stocks,omitempty"`
	Accounts []CurrentAccount `json:"accounts,omitempty"`
	Cashbox  []CashMovement   `json:"cashbox,omitempty"`
}

type Totals struct {
	Income  float64
	Expense float64
	Salary  float64
	Net     float64
}

type StockItem struct {
	Name     string  `json:"name"`
	Quantity float64 `json:"quantity"`
	Unit     string  `json:"unit"`
	Value    float64 `json:"value"`
}

type CurrentAccount struct {
	Name    string  `json:"name"`
	Balance float64 `json:"balance"`
	Note    string  `json:"note"`
}

type CashMovement struct {
	Direction   string  `json:"direction"`
	Amount      float64 `json:"amount"`
	Description string  `json:"description"`
	Date        string  `json:"date"`
}

func NewRecord(recordType string, amount float64, description string) Record {
	return Record{
		Type:        recordType,
		Amount:      amount,
		Description: description,
		Date:        time.Now().Format("2006-01-02"),
	}
}

func (d DataStore) Totals() Totals {
	var totals Totals
	for _, record := range d.Records {
		switch record.Type {
		case TypeIncome:
			totals.Income += record.Amount
		case TypeExpense:
			totals.Expense += record.Amount
		case TypeSalary:
			totals.Salary += record.Amount
		}
	}
	totals.Net = totals.Income - totals.Expense - totals.Salary
	return totals
}

func (d DataStore) RecordCounts() (income, expense, salary int) {
	for _, record := range d.Records {
		switch record.Type {
		case TypeIncome:
			income++
		case TypeExpense:
			expense++
		case TypeSalary:
			salary++
		}
	}
	return income, expense, salary
}

func (d DataStore) LargestRecord() Record {
	var largest Record
	for _, record := range d.Records {
		if record.Amount > largest.Amount {
			largest = record
		}
	}
	return largest
}

func (d DataStore) StockValue() float64 {
	var total float64
	for _, item := range d.Stocks {
		total += item.Value
	}
	return total
}

func (d DataStore) AccountBalance() float64 {
	var total float64
	for _, account := range d.Accounts {
		total += account.Balance
	}
	return total
}

func typeLabel(recordType string) string {
	switch recordType {
	case TypeIncome:
		return "Gelir"
	case TypeExpense:
		return "Gider"
	case TypeSalary:
		return "Maas"
	default:
		return "Bilinmeyen"
	}
}
