package ui

import (
	"fmt"
	"os"
	"strings"
	"syscall"

	"github.com/AlecAivazis/survey/v2"
	"github.com/fatih/color"
	"golang.org/x/term"
)

// Colors for UI elements
var (
	InfoColor    = color.New(color.FgCyan)
	SuccessColor = color.New(color.FgGreen)
	ErrorColor   = color.New(color.FgRed)
	WarnColor    = color.New(color.FgYellow)
	BoldColor    = color.New(color.Bold)
)

// PrintInfo prints an info message
func PrintInfo(format string, a ...interface{}) {
	InfoColor.Printf(format+"\n", a...)
}

// PrintSuccess prints a success message
func PrintSuccess(format string, a ...interface{}) {
	SuccessColor.Printf(format+"\n", a...)
}

// PrintError prints an error message
func PrintError(format string, a ...interface{}) {
	ErrorColor.Printf(format+"\n", a...)
}

// PrintWarning prints a warning message
func PrintWarning(format string, a ...interface{}) {
	WarnColor.Printf(format+"\n", a...)
}

// PrintBold prints a bold message
func PrintBold(format string, a ...interface{}) {
	BoldColor.Printf(format+"\n", a...)
}

// ReadPassword reads a password from stdin without echoing
func ReadPassword(prompt string) (string, error) {
	fmt.Print(prompt)
	passwordBytes, err := term.ReadPassword(int(syscall.Stdin))
	fmt.Println() // Add newline after password input
	if err != nil {
		return "", fmt.Errorf("failed to read password: %w", err)
	}
	return string(passwordBytes), nil
}

// Confirm asks for confirmation with yes/no
func Confirm(message string, defaultValue bool) bool {
	confirm := false
	prompt := &survey.Confirm{
		Message: message,
		Default: defaultValue,
	}
	survey.AskOne(prompt, &confirm)
	return confirm
}

// Input asks for text input
func Input(message string, defaultValue string) string {
	var answer string
	prompt := &survey.Input{
		Message: message,
		Default: defaultValue,
	}
	survey.AskOne(prompt, &answer)
	return answer
}

// Select asks to select one option from a list
func Select(message string, options []string) string {
	var answer string
	prompt := &survey.Select{
		Message: message,
		Options: options,
	}
	survey.AskOne(prompt, &answer)
	return answer
}

// MultiSelect asks to select multiple options from a list
func MultiSelect(message string, options []string) []string {
	var answer []string
	prompt := &survey.MultiSelect{
		Message: message,
		Options: options,
	}
	survey.AskOne(prompt, &answer)
	return answer
}

// ValidatePassword validates a password meets minimum requirements
func ValidatePassword(password string) error {
	if len(password) < 8 {
		return fmt.Errorf("password must be at least 8 characters long")
	}
	return nil
}

// ValidateSecretName validates a secret name
func ValidateSecretName(name string) error {
	if name == "" {
		return fmt.Errorf("secret name cannot be empty")
	}
	if strings.Contains(name, " ") {
		return fmt.Errorf("secret name cannot contain spaces")
	}
	return nil
}

// ExitWithError prints an error message and exits with code 1
func ExitWithError(format string, a ...interface{}) {
	PrintError(format, a...)
	os.Exit(1)
}