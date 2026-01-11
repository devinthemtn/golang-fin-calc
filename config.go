package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Config holds application configuration settings
type Config struct {
	// UI Configuration
	WindowWidth  int    `json:"window_width"`
	WindowHeight int    `json:"window_height"`
	Theme        string `json:"theme"`

	// Default Values for Calculations
	DefaultLoanRate       float64 `json:"default_loan_rate"`
	DefaultMortgageRate   float64 `json:"default_mortgage_rate"`
	DefaultInvestmentRate float64 `json:"default_investment_rate"`
	DefaultRetirementRate float64 `json:"default_retirement_rate"`

	// Currency and Formatting
	CurrencySymbol     string `json:"currency_symbol"`
	DecimalPlaces      int    `json:"decimal_places"`
	ThousandsSeparator string `json:"thousands_separator"`

	// Advanced Settings
	CompoundingFrequency string `json:"compounding_frequency"` // "monthly", "quarterly", "annually"
	RoundingMode         string `json:"rounding_mode"`         // "up", "down", "nearest"
}

// DefaultConfig returns the default application configuration
func DefaultConfig() *Config {
	return &Config{
		WindowWidth:           800,
		WindowHeight:          600,
		Theme:                 "light",
		DefaultLoanRate:       5.0,
		DefaultMortgageRate:   4.5,
		DefaultInvestmentRate: 7.0,
		DefaultRetirementRate: 6.5,
		CurrencySymbol:        "$",
		DecimalPlaces:         2,
		ThousandsSeparator:    ",",
		CompoundingFrequency:  "monthly",
		RoundingMode:          "nearest",
	}
}

// LoadConfig loads configuration from file or creates default if not found
func LoadConfig() (*Config, error) {
	configPath := getConfigPath()

	// If config file doesn't exist, return default config
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return DefaultConfig(), nil
	}

	// Read config file
	data, err := os.ReadFile(configPath)
	if err != nil {
		return DefaultConfig(), err
	}

	// Parse JSON
	config := &Config{}
	if err := json.Unmarshal(data, config); err != nil {
		return DefaultConfig(), err
	}

	// Validate and fill missing fields with defaults
	validateConfig(config)

	return config, nil
}

// SaveConfig saves the configuration to file
func (c *Config) SaveConfig() error {
	configPath := getConfigPath()

	// Create config directory if it doesn't exist
	configDir := filepath.Dir(configPath)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return err
	}

	// Marshal to JSON with indentation
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	// Write to file
	return os.WriteFile(configPath, data, 0644)
}

// getConfigPath returns the path to the configuration file
func getConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "config.json" // fallback to current directory
	}

	return filepath.Join(home, ".goFinCalc", "config.json")
}

// validateConfig ensures all config fields have valid values
func validateConfig(config *Config) {
	defaults := DefaultConfig()

	if config.WindowWidth <= 0 {
		config.WindowWidth = defaults.WindowWidth
	}
	if config.WindowHeight <= 0 {
		config.WindowHeight = defaults.WindowHeight
	}
	if config.Theme == "" {
		config.Theme = defaults.Theme
	}
	if config.DefaultLoanRate < 0 {
		config.DefaultLoanRate = defaults.DefaultLoanRate
	}
	if config.DefaultMortgageRate < 0 {
		config.DefaultMortgageRate = defaults.DefaultMortgageRate
	}
	if config.DefaultInvestmentRate < 0 {
		config.DefaultInvestmentRate = defaults.DefaultInvestmentRate
	}
	if config.DefaultRetirementRate < 0 {
		config.DefaultRetirementRate = defaults.DefaultRetirementRate
	}
	if config.CurrencySymbol == "" {
		config.CurrencySymbol = defaults.CurrencySymbol
	}
	if config.DecimalPlaces < 0 || config.DecimalPlaces > 6 {
		config.DecimalPlaces = defaults.DecimalPlaces
	}
	if config.ThousandsSeparator == "" {
		config.ThousandsSeparator = defaults.ThousandsSeparator
	}
	if config.CompoundingFrequency == "" {
		config.CompoundingFrequency = defaults.CompoundingFrequency
	}
	if config.RoundingMode == "" {
		config.RoundingMode = defaults.RoundingMode
	}
}

// FormatCurrency formats a float64 value as currency according to config settings
func (c *Config) FormatCurrency(amount float64) string {
	// Simple formatting - in a real application, you might use a more sophisticated
	// currency formatting library
	if c.DecimalPlaces == 0 {
		return c.CurrencySymbol + formatWithSeparator(int64(amount), c.ThousandsSeparator)
	}

	format := c.CurrencySymbol + "%.2f"
	if c.DecimalPlaces != 2 {
		format = c.CurrencySymbol + "%." + string(rune('0'+c.DecimalPlaces)) + "f"
	}

	return fmt.Sprintf(format, amount)
}

// formatWithSeparator adds thousands separators to an integer
func formatWithSeparator(n int64, separator string) string {
	str := fmt.Sprintf("%d", n)
	if len(str) <= 3 {
		return str
	}

	result := ""
	for i, char := range str {
		if i > 0 && (len(str)-i)%3 == 0 {
			result += separator
		}
		result += string(char)
	}

	return result
}

// GetCompoundingPeriodsPerYear returns the number of compounding periods per year
func (c *Config) GetCompoundingPeriodsPerYear() int {
	switch c.CompoundingFrequency {
	case "annually":
		return 1
	case "quarterly":
		return 4
	case "monthly":
		return 12
	default:
		return 12 // default to monthly
	}
}
