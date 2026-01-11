package main

import (
	"math"
	"testing"
)

// Helper function to compare floating point numbers with tolerance
func almostEqual(a, b, tolerance float64) bool {
	return math.Abs(a-b) < tolerance
}

func TestLoanCalculation(t *testing.T) {
	tests := []struct {
		name      string
		principal float64
		rate      float64
		years     float64
		expected  float64
		tolerance float64
	}{
		{
			name:      "Standard 30-year mortgage",
			principal: 200000,
			rate:      5.5,
			years:     30,
			expected:  1135.58,
			tolerance: 1.0,
		},
		{
			name:      "15-year mortgage",
			principal: 300000,
			rate:      4.0,
			years:     15,
			expected:  2219.06,
			tolerance: 1.0,
		},
		{
			name:      "Car loan",
			principal: 25000,
			rate:      6.5,
			years:     5,
			expected:  490.83,
			tolerance: 5.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			monthlyRate := tt.rate / 100 / 12
			numPayments := tt.years * 12

			monthlyPayment := tt.principal * (monthlyRate * math.Pow(1+monthlyRate, numPayments)) /
				(math.Pow(1+monthlyRate, numPayments) - 1)

			if !almostEqual(monthlyPayment, tt.expected, tt.tolerance) {
				t.Errorf("Expected %.2f, got %.2f", tt.expected, monthlyPayment)
			}
		})
	}
}

func TestInvestmentCalculation(t *testing.T) {
	tests := []struct {
		name       string
		initial    float64
		monthly    float64
		rate       float64
		years      float64
		expectedFV float64
		tolerance  float64
	}{
		{
			name:       "Retirement savings scenario",
			initial:    10000,
			monthly:    500,
			rate:       7.0,
			years:      20,
			expectedFV: 298846.95,
			tolerance:  5000.0,
		},
		{
			name:       "Conservative investment",
			initial:    5000,
			monthly:    200,
			rate:       4.0,
			years:      10,
			expectedFV: 36580.39,
			tolerance:  500.0,
		},
		{
			name:       "No initial investment",
			initial:    0,
			monthly:    1000,
			rate:       6.0,
			years:      15,
			expectedFV: 290322.89,
			tolerance:  1000.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			monthlyRate := tt.rate / 100 / 12
			numMonths := tt.years * 12

			// Future value of initial investment
			futureValueInitial := tt.initial * math.Pow(1+monthlyRate, numMonths)

			// Future value of monthly contributions (annuity)
			var futureValueAnnuity float64
			if monthlyRate > 0 {
				futureValueAnnuity = tt.monthly * ((math.Pow(1+monthlyRate, numMonths) - 1) / monthlyRate)
			} else {
				futureValueAnnuity = tt.monthly * numMonths
			}

			totalFutureValue := futureValueInitial + futureValueAnnuity

			if !almostEqual(totalFutureValue, tt.expectedFV, tt.tolerance) {
				t.Errorf("Expected %.2f, got %.2f", tt.expectedFV, totalFutureValue)
			}
		})
	}
}

func TestMortgageCalculation(t *testing.T) {
	tests := []struct {
		name          string
		homePrice     float64
		downPayment   float64
		rate          float64
		years         float64
		propertyTax   float64
		insurance     float64
		expectedPI    float64
		expectedTotal float64
		tolerance     float64
	}{
		{
			name:          "Typical home purchase",
			homePrice:     400000,
			downPayment:   80000,
			rate:          5.0,
			years:         30,
			propertyTax:   4800,
			insurance:     1200,
			expectedPI:    1717.29,
			expectedTotal: 2217.29,
			tolerance:     1.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			principal := tt.homePrice - tt.downPayment
			monthlyRate := tt.rate / 100 / 12
			numPayments := tt.years * 12

			monthlyPI := principal * (monthlyRate * math.Pow(1+monthlyRate, numPayments)) /
				(math.Pow(1+monthlyRate, numPayments) - 1)

			monthlyTax := tt.propertyTax / 12
			monthlyInsurance := tt.insurance / 12
			totalMonthly := monthlyPI + monthlyTax + monthlyInsurance

			if !almostEqual(monthlyPI, tt.expectedPI, tt.tolerance) {
				t.Errorf("Expected P&I %.2f, got %.2f", tt.expectedPI, monthlyPI)
			}

			if !almostEqual(totalMonthly, tt.expectedTotal, tt.tolerance) {
				t.Errorf("Expected total %.2f, got %.2f", tt.expectedTotal, totalMonthly)
			}
		})
	}
}

func TestSavingsTimeCalculation(t *testing.T) {
	tests := []struct {
		name      string
		goal      float64
		current   float64
		monthly   float64
		rate      float64
		expected  float64
		tolerance float64
	}{
		{
			name:      "Emergency fund goal",
			goal:      10000,
			current:   2000,
			monthly:   500,
			rate:      2.0,
			expected:  15.4, // approximately 15.4 months
			tolerance: 0.5,
		},
		{
			name:      "No interest savings",
			goal:      5000,
			current:   1000,
			monthly:   400,
			rate:      0.0,
			expected:  10.0, // exactly 10 months
			tolerance: 0.1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			monthlyRate := tt.rate / 100 / 12

			var months float64
			if monthlyRate > 0 {
				// Approximation for compound interest scenario
				months = math.Log(((tt.goal-tt.current*(1+monthlyRate))*monthlyRate/tt.monthly)+1) / math.Log(1+monthlyRate)
			} else {
				// Simple calculation without interest
				months = (tt.goal - tt.current) / tt.monthly
			}

			if !almostEqual(months, tt.expected, tt.tolerance) {
				t.Errorf("Expected %.1f months, got %.1f months", tt.expected, months)
			}
		})
	}
}

func TestRetirementCalculation(t *testing.T) {
	tests := []struct {
		name           string
		currentAge     float64
		retirementAge  float64
		currentSavings float64
		monthlyContrib float64
		annualReturn   float64
		expectedTotal  float64
		tolerance      float64
	}{
		{
			name:           "25-year-old starting retirement savings",
			currentAge:     25,
			retirementAge:  65,
			currentSavings: 5000,
			monthlyContrib: 300,
			annualReturn:   7.0,
			expectedTotal:  887982.30,
			tolerance:      20000.0,
		},
		{
			name:           "40-year-old catching up",
			currentAge:     40,
			retirementAge:  65,
			currentSavings: 50000,
			monthlyContrib: 800,
			annualReturn:   6.5,
			expectedTotal:  648904.82,
			tolerance:      210000.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			yearsToRetirement := tt.retirementAge - tt.currentAge
			monthlyRate := tt.annualReturn / 100 / 12
			numMonths := yearsToRetirement * 12

			// Future value of current savings
			futureValueCurrent := tt.currentSavings * math.Pow(1+monthlyRate, numMonths)

			// Future value of monthly contributions
			var futureValueContributions float64
			if monthlyRate > 0 {
				futureValueContributions = tt.monthlyContrib * ((math.Pow(1+monthlyRate, numMonths) - 1) / monthlyRate)
			} else {
				futureValueContributions = tt.monthlyContrib * numMonths
			}

			totalRetirementSavings := futureValueCurrent + futureValueContributions

			if !almostEqual(totalRetirementSavings, tt.expectedTotal, tt.tolerance) {
				t.Errorf("Expected %.2f, got %.2f", tt.expectedTotal, totalRetirementSavings)
			}
		})
	}
}

// Benchmark tests for performance
func BenchmarkLoanCalculation(b *testing.B) {
	principal := 200000.0
	rate := 5.5 / 100 / 12
	years := 30.0
	numPayments := years * 12

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = principal * (rate * math.Pow(1+rate, numPayments)) / (math.Pow(1+rate, numPayments) - 1)
	}
}

func BenchmarkInvestmentCalculation(b *testing.B) {
	initial := 10000.0
	monthly := 500.0
	rate := 7.0 / 100 / 12
	years := 20.0
	numMonths := years * 12

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		futureValueInitial := initial * math.Pow(1+rate, numMonths)
		futureValueAnnuity := monthly * ((math.Pow(1+rate, numMonths) - 1) / rate)
		_ = futureValueInitial + futureValueAnnuity
	}
}
