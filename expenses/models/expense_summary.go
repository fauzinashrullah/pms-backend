package models

type ExpenseOverview struct {
	TotalExpense     float64 `json:"totalExpense"`
	TransactionCount int64   `json:"transactionCount"`
	AverageExpense   float64 `json:"averageExpense"`
	HighestExpense   float64 `json:"highestExpense"`
	LowestExpense    float64 `json:"lowestExpense"`
}

type CategorySummary struct {
	Category   string  `json:"category"`
	Total      float64 `json:"total"`
	Count      int64   `json:"count"`
	Percentage float64 `json:"percentage"`
}

type DailySummary struct {
	Date  string  `json:"date"`
	Total float64 `json:"total"`
	Count int64   `json:"count"`
}

type ExpenseComparison struct {
	PreviousTotal    float64 `json:"previousTotal"`
	Difference       float64 `json:"difference"`
	PercentageChange float64 `json:"percentageChange"`
}

type ExpenseSummary struct {
	Overview        ExpenseOverview   `json:"overview"`
	CategorySummary []CategorySummary `json:"categorySummary"`
	DailySummary    []DailySummary    `json:"dailySummary"`
	Comparison      ExpenseComparison `json:"comparison"`
}
