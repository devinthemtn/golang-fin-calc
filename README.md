# GoFinCalc - Financial Calculator GUI

A comprehensive financial calculator built with Go and Fyne GUI framework. This application provides various financial calculation tools in an easy-to-use graphical interface.

## Features

### 📊 Loan Calculator
- Calculate monthly loan payments
- Display total payment and interest amounts
- Input: Principal amount, annual interest rate, loan term

### 💰 Investment Calculator
- Calculate future value of investments
- Support for initial investment and monthly contributions
- Shows total contributions and gains
- Input: Initial investment, monthly contribution, annual return rate, investment period

### 🏠 Mortgage Calculator
- Calculate mortgage payments including principal and interest
- Include property tax and insurance in monthly payment
- Input: Home price, down payment, interest rate, loan term, property tax, insurance

### 🎯 Savings Calculator
- Calculate time needed to reach savings goals
- Support for compound interest calculations
- Input: Savings goal, current savings, monthly savings, interest rate

### 🏖️ Retirement Calculator
- Plan for retirement with compound growth projections
- Calculate future retirement savings value
- Input: Current age, retirement age, current savings, monthly contribution, expected return

## Installation

### Prerequisites
- Go 1.21 or later
- Git

### Build from Source

1. Clone the repository:
```bash
git clone <repository-url>
cd goFinCalc
```

2. Install dependencies:
```bash
go mod tidy
```

3. Run the application:
```bash
go run main.go
```

4. Build executable (optional):
```bash
make build
# Executable will be in Build/goFinCalc
```

## Usage

1. Launch the application
2. Select the desired calculator tab from the top navigation
3. Fill in the required input fields
4. Click "Calculate" to see results
5. Results will be displayed below the input fields

### Example Calculations

**Loan Calculator Example:**
- Principal: $200,000
- Interest Rate: 5.5%
- Term: 30 years
- Result: Monthly payment of $1,135.58

**Investment Calculator Example:**
- Initial Investment: $10,000
- Monthly Contribution: $500
- Annual Return: 7%
- Period: 20 years
- Result: Future value of $298,846.95

## Mathematical Formulas Used

### Loan Payment Formula
```
M = P * [r(1+r)^n] / [(1+r)^n - 1]
```
Where:
- M = Monthly payment
- P = Principal amount
- r = Monthly interest rate
- n = Number of payments

### Future Value with Regular Payments
```
FV = PV(1+r)^n + PMT * [((1+r)^n - 1) / r]
```
Where:
- FV = Future value
- PV = Present value
- PMT = Payment amount
- r = Interest rate per period
- n = Number of periods

## Dependencies

- [Fyne v2](https://fyne.io/) - Cross-platform GUI toolkit
- Go standard library (math, fmt, strconv)

## Building for Different Platforms

### Using Makefile (Recommended)
```bash
make build-windows  # Output: Build/goFinCalc.exe
make build-macos    # Output: Build/goFinCalc-macos
make build-linux    # Output: Build/goFinCalc-linux
make build-all      # Build for all platforms
```

### Manual Cross-Compilation
```bash
GOOS=windows GOARCH=amd64 go build -o Build/goFinCalc.exe main.go
GOOS=darwin GOARCH=amd64 go build -o Build/goFinCalc-macos main.go  
GOOS=linux GOARCH=amd64 go build -o Build/goFinCalc-linux main.go
```

**Note:** All build outputs are placed in the `Build/` directory.

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is open source and available under the [MIT License](LICENSE).

## Screenshots

The application features a clean, tabbed interface with:
- Intuitive input fields with placeholder text
- Clear result displays
- Responsive layout that works on different screen sizes
- Professional appearance suitable for financial calculations

## Roadmap

Future enhancements may include:
- [ ] Amortization schedule display
- [ ] Currency conversion
- [ ] Tax calculation features
- [ ] Export results to PDF/CSV
- [ ] Graphical charts for investment growth
- [ ] Dark/light theme toggle
- [ ] Save/load calculation scenarios

## Support

For questions, issues, or suggestions, please open an issue in the GitHub repository.