package main

import (
	"fmt"
	"math"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

type FinancialCalculator struct {
	window fyne.Window
}

func main() {
	myApp := app.New()
	myApp.SetIcon(nil)

	calculator := &FinancialCalculator{
		window: myApp.NewWindow("Financial Calculator"),
	}

	calculator.window.Resize(fyne.NewSize(800, 600))
	calculator.window.SetContent(calculator.makeUI())
	calculator.window.ShowAndRun()
}

func (fc *FinancialCalculator) makeUI() *container.AppTabs {
	tabs := container.NewAppTabs(
		container.NewTabItem("Loan Calculator", fc.makeLoanCalculator()),
		container.NewTabItem("Investment Calculator", fc.makeInvestmentCalculator()),
		container.NewTabItem("Mortgage Calculator", fc.makeMortgageCalculator()),
		container.NewTabItem("Savings Calculator", fc.makeSavingsCalculator()),
		container.NewTabItem("Retirement Calculator", fc.makeRetirementCalculator()),
	)

	return tabs
}

// Loan Calculator Tab
func (fc *FinancialCalculator) makeLoanCalculator() *fyne.Container {
	principalEntry := widget.NewEntry()
	principalEntry.SetPlaceHolder("Principal amount ($)")

	rateEntry := widget.NewEntry()
	rateEntry.SetPlaceHolder("Annual interest rate (%)")

	termEntry := widget.NewEntry()
	termEntry.SetPlaceHolder("Loan term (years)")

	resultLabel := widget.NewLabel("Monthly Payment: $0.00")
	resultLabel.Wrapping = fyne.TextWrapWord

	calculateBtn := widget.NewButton("Calculate", func() {
		principal, _ := strconv.ParseFloat(principalEntry.Text, 64)
		annualRate, _ := strconv.ParseFloat(rateEntry.Text, 64)
		years, _ := strconv.ParseFloat(termEntry.Text, 64)

		if principal > 0 && annualRate > 0 && years > 0 {
			monthlyRate := annualRate / 100 / 12
			numPayments := years * 12

			monthlyPayment := principal * (monthlyRate * math.Pow(1+monthlyRate, numPayments)) /
				(math.Pow(1+monthlyRate, numPayments) - 1)

			totalPayment := monthlyPayment * numPayments
			totalInterest := totalPayment - principal

			result := fmt.Sprintf("Monthly Payment: $%.2f\nTotal Payment: $%.2f\nTotal Interest: $%.2f",
				monthlyPayment, totalPayment, totalInterest)
			resultLabel.SetText(result)
		}
	})

	return container.NewVBox(
		widget.NewLabel("Loan Calculator"),
		widget.NewSeparator(),
		principalEntry,
		rateEntry,
		termEntry,
		calculateBtn,
		widget.NewSeparator(),
		resultLabel,
	)
}

// Investment Calculator Tab
func (fc *FinancialCalculator) makeInvestmentCalculator() *fyne.Container {
	initialEntry := widget.NewEntry()
	initialEntry.SetPlaceHolder("Initial investment ($)")

	monthlyEntry := widget.NewEntry()
	monthlyEntry.SetPlaceHolder("Monthly contribution ($)")

	rateEntry := widget.NewEntry()
	rateEntry.SetPlaceHolder("Annual return rate (%)")

	yearsEntry := widget.NewEntry()
	yearsEntry.SetPlaceHolder("Investment period (years)")

	resultLabel := widget.NewLabel("Future Value: $0.00")
	resultLabel.Wrapping = fyne.TextWrapWord

	calculateBtn := widget.NewButton("Calculate", func() {
		initial, _ := strconv.ParseFloat(initialEntry.Text, 64)
		monthly, _ := strconv.ParseFloat(monthlyEntry.Text, 64)
		annualRate, _ := strconv.ParseFloat(rateEntry.Text, 64)
		years, _ := strconv.ParseFloat(yearsEntry.Text, 64)

		if annualRate >= 0 && years > 0 {
			monthlyRate := annualRate / 100 / 12
			numMonths := years * 12

			// Future value of initial investment
			futureValueInitial := initial * math.Pow(1+monthlyRate, numMonths)

			// Future value of monthly contributions (annuity)
			var futureValueAnnuity float64
			if monthlyRate > 0 {
				futureValueAnnuity = monthly * ((math.Pow(1+monthlyRate, numMonths) - 1) / monthlyRate)
			} else {
				futureValueAnnuity = monthly * numMonths
			}

			totalFutureValue := futureValueInitial + futureValueAnnuity
			totalContributions := initial + (monthly * numMonths)
			totalGain := totalFutureValue - totalContributions

			result := fmt.Sprintf("Future Value: $%.2f\nTotal Contributions: $%.2f\nTotal Gain: $%.2f",
				totalFutureValue, totalContributions, totalGain)
			resultLabel.SetText(result)
		}
	})

	return container.NewVBox(
		widget.NewLabel("Investment Calculator"),
		widget.NewSeparator(),
		initialEntry,
		monthlyEntry,
		rateEntry,
		yearsEntry,
		calculateBtn,
		widget.NewSeparator(),
		resultLabel,
	)
}

// Mortgage Calculator Tab
func (fc *FinancialCalculator) makeMortgageCalculator() *fyne.Container {
	homePriceEntry := widget.NewEntry()
	homePriceEntry.SetPlaceHolder("Home price ($)")

	downPaymentEntry := widget.NewEntry()
	downPaymentEntry.SetPlaceHolder("Down payment ($)")

	rateEntry := widget.NewEntry()
	rateEntry.SetPlaceHolder("Interest rate (%)")

	termEntry := widget.NewEntry()
	termEntry.SetPlaceHolder("Loan term (years)")

	propertyTaxEntry := widget.NewEntry()
	propertyTaxEntry.SetPlaceHolder("Annual property tax ($)")

	insuranceEntry := widget.NewEntry()
	insuranceEntry.SetPlaceHolder("Annual insurance ($)")

	resultLabel := widget.NewLabel("Monthly Payment: $0.00")
	resultLabel.Wrapping = fyne.TextWrapWord

	calculateBtn := widget.NewButton("Calculate", func() {
		homePrice, _ := strconv.ParseFloat(homePriceEntry.Text, 64)
		downPayment, _ := strconv.ParseFloat(downPaymentEntry.Text, 64)
		annualRate, _ := strconv.ParseFloat(rateEntry.Text, 64)
		years, _ := strconv.ParseFloat(termEntry.Text, 64)
		propertyTax, _ := strconv.ParseFloat(propertyTaxEntry.Text, 64)
		insurance, _ := strconv.ParseFloat(insuranceEntry.Text, 64)

		if homePrice > 0 && annualRate > 0 && years > 0 {
			principal := homePrice - downPayment
			monthlyRate := annualRate / 100 / 12
			numPayments := years * 12

			monthlyPrincipalInterest := principal * (monthlyRate * math.Pow(1+monthlyRate, numPayments)) /
				(math.Pow(1+monthlyRate, numPayments) - 1)

			monthlyTax := propertyTax / 12
			monthlyInsurance := insurance / 12
			totalMonthlyPayment := monthlyPrincipalInterest + monthlyTax + monthlyInsurance

			result := fmt.Sprintf("Principal & Interest: $%.2f\nProperty Tax: $%.2f/month\nInsurance: $%.2f/month\nTotal Monthly Payment: $%.2f",
				monthlyPrincipalInterest, monthlyTax, monthlyInsurance, totalMonthlyPayment)
			resultLabel.SetText(result)
		}
	})

	return container.NewVBox(
		widget.NewLabel("Mortgage Calculator"),
		widget.NewSeparator(),
		homePriceEntry,
		downPaymentEntry,
		rateEntry,
		termEntry,
		propertyTaxEntry,
		insuranceEntry,
		calculateBtn,
		widget.NewSeparator(),
		resultLabel,
	)
}

// Savings Calculator Tab
func (fc *FinancialCalculator) makeSavingsCalculator() *fyne.Container {
	goalEntry := widget.NewEntry()
	goalEntry.SetPlaceHolder("Savings goal ($)")

	currentEntry := widget.NewEntry()
	currentEntry.SetPlaceHolder("Current savings ($)")

	monthlyEntry := widget.NewEntry()
	monthlyEntry.SetPlaceHolder("Monthly savings ($)")

	rateEntry := widget.NewEntry()
	rateEntry.SetPlaceHolder("Interest rate (%)")

	resultLabel := widget.NewLabel("Time to Goal: 0 months")
	resultLabel.Wrapping = fyne.TextWrapWord

	calculateBtn := widget.NewButton("Calculate", func() {
		goal, _ := strconv.ParseFloat(goalEntry.Text, 64)
		current, _ := strconv.ParseFloat(currentEntry.Text, 64)
		monthly, _ := strconv.ParseFloat(monthlyEntry.Text, 64)
		annualRate, _ := strconv.ParseFloat(rateEntry.Text, 64)

		if goal > current && monthly > 0 {
			monthlyRate := annualRate / 100 / 12

			if monthlyRate > 0 {
				// Using logarithmic formula for compound interest with regular payments
				months := math.Log((goal*monthlyRate/monthly)+1) / math.Log(1+monthlyRate)
				if current > 0 {
					months = math.Log(((goal-current*(1+monthlyRate))*monthlyRate/monthly)+1) / math.Log(1+monthlyRate)
				}

				years := months / 12
				result := fmt.Sprintf("Time to Goal: %.1f months (%.1f years)", months, years)
				resultLabel.SetText(result)
			} else {
				// Simple calculation without interest
				months := (goal - current) / monthly
				years := months / 12
				result := fmt.Sprintf("Time to Goal: %.1f months (%.1f years)", months, years)
				resultLabel.SetText(result)
			}
		}
	})

	return container.NewVBox(
		widget.NewLabel("Savings Calculator"),
		widget.NewSeparator(),
		goalEntry,
		currentEntry,
		monthlyEntry,
		rateEntry,
		calculateBtn,
		widget.NewSeparator(),
		resultLabel,
	)
}

// Retirement Calculator Tab
func (fc *FinancialCalculator) makeRetirementCalculator() *fyne.Container {
	currentAgeEntry := widget.NewEntry()
	currentAgeEntry.SetPlaceHolder("Current age")

	retirementAgeEntry := widget.NewEntry()
	retirementAgeEntry.SetPlaceHolder("Retirement age")

	currentSavingsEntry := widget.NewEntry()
	currentSavingsEntry.SetPlaceHolder("Current retirement savings ($)")

	monthlyContributionEntry := widget.NewEntry()
	monthlyContributionEntry.SetPlaceHolder("Monthly contribution ($)")

	returnRateEntry := widget.NewEntry()
	returnRateEntry.SetPlaceHolder("Expected annual return (%)")

	resultLabel := widget.NewLabel("Retirement Savings: $0.00")
	resultLabel.Wrapping = fyne.TextWrapWord

	calculateBtn := widget.NewButton("Calculate", func() {
		currentAge, _ := strconv.ParseFloat(currentAgeEntry.Text, 64)
		retirementAge, _ := strconv.ParseFloat(retirementAgeEntry.Text, 64)
		currentSavings, _ := strconv.ParseFloat(currentSavingsEntry.Text, 64)
		monthlyContribution, _ := strconv.ParseFloat(monthlyContributionEntry.Text, 64)
		annualReturn, _ := strconv.ParseFloat(returnRateEntry.Text, 64)

		if retirementAge > currentAge && annualReturn >= 0 {
			yearsToRetirement := retirementAge - currentAge
			monthlyRate := annualReturn / 100 / 12
			numMonths := yearsToRetirement * 12

			// Future value of current savings
			futureValueCurrent := currentSavings * math.Pow(1+monthlyRate, numMonths)

			// Future value of monthly contributions
			var futureValueContributions float64
			if monthlyRate > 0 {
				futureValueContributions = monthlyContribution * ((math.Pow(1+monthlyRate, numMonths) - 1) / monthlyRate)
			} else {
				futureValueContributions = monthlyContribution * numMonths
			}

			totalRetirementSavings := futureValueCurrent + futureValueContributions
			totalContributions := currentSavings + (monthlyContribution * numMonths)
			totalGrowth := totalRetirementSavings - totalContributions

			result := fmt.Sprintf("Retirement Savings: $%.2f\nTotal Contributions: $%.2f\nTotal Growth: $%.2f\nYears to Retirement: %.0f",
				totalRetirementSavings, totalContributions, totalGrowth, yearsToRetirement)
			resultLabel.SetText(result)
		}
	})

	return container.NewVBox(
		widget.NewLabel("Retirement Calculator"),
		widget.NewSeparator(),
		currentAgeEntry,
		retirementAgeEntry,
		currentSavingsEntry,
		monthlyContributionEntry,
		returnRateEntry,
		calculateBtn,
		widget.NewSeparator(),
		resultLabel,
	)
}
