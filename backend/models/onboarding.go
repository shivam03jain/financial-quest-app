package models

type OnboardingData struct {
	Goal            string `json:"goal"`
	Income          int    `json:"income"`
	IncomeType      string `json:"incomeType"`
	Expenses        int    `json:"expenses"`
	Dependents      int    `json:"dependents"`
	HasHighDebt     bool   `json:"hasHighDebt"`
	HighDebtAmount  int    `json:"highDebtAmount"`
	EmergencyMonths int    `json:"emergencyMonths"`
}
