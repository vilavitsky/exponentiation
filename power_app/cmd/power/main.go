// cmd/power/main.go
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"power_app/pkg/power"
)

var (
	base      string
	exponent  string
	precision int
	format    string
	inputFile string
	outputFile string
	version   = "1.0.0"
)

var rootCmd = &cobra.Command{
	Use:   "power",
	Short: "A CLI tool to raise a number to a power",
	Long:  `Power is a command-line tool that computes base^exponent with high precision and support for various number formats.`,
	Run: func(cmd *cobra.Command, args []string) {
		if inputFile != "" {
			// Process file input
			err := processFileInput()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error processing file: %v\n", err)
				os.Exit(1)
			}
		} else if len(args) == 2 {
			// Process direct input
			base = args[0]
			exponent = args[1]
			computeAndPrint()
		} else if base != "" && exponent != "" {
			// Process input from flags
			computeAndPrint()
		} else {
			// Show help if no args provided
			cmd.Help()
		}
	},
}

func init() {
	rootCmd.Flags().StringVarP(&base, "base", "b", "", "Base number (x in x^y)")
	rootCmd.Flags().StringVarP(&exponent, "exponent", "e", "", "Exponent (y in x^y)")
	rootCmd.Flags().IntVarP(&precision, "precision", "p", 10, "Precision for floating point calculations")
	rootCmd.Flags().StringVarP(&format, "format", "f", "standard", "Output format: standard, scientific, fraction")
	rootCmd.Flags().StringVarP(&inputFile, "input", "i", "", "Input file with pairs of numbers")
	rootCmd.Flags().StringVarP(&outputFile, "output", "o", "", "Output file to write results")
	
	// Don't mark flags as required to allow positional arguments
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func computeAndPrint() {
	// Convert base and exponent to proper format if needed
	convertedBase, err := convertNumberFormat(base)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error converting base: %v\n", err)
		os.Exit(1)
	}
	
	convertedExp, err := convertNumberFormat(exponent)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error converting exponent: %v\n", err)
		os.Exit(1)
	}

	calc := power.NewPowerCalculator(precision)
	result, err := calc.CalculatePower(convertedBase, convertedExp)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	formattedResult := formatResult(result)
	
	if outputFile != "" {
		// Write to output file
		err := os.WriteFile(outputFile, []byte(formattedResult), 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error writing to file: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Result written to %s\n", outputFile)
	} else {
		// Print to stdout
		fmt.Println(formattedResult)
	}
}

func convertNumberFormat(input string) (string, error) {
	// Check if input starts with 0x/0X for hexadecimal
	if strings.HasPrefix(strings.ToLower(input), "0x") {
		hexStr := input[2:] // Remove "0x" prefix
		i, err := strconv.ParseInt(hexStr, 16, 64)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%d", i), nil
	}
	
	// Check if input starts with 0b for binary
	if strings.HasPrefix(strings.ToLower(input), "0b") {
		binStr := input[2:] // Remove "0b" prefix
		i, err := strconv.ParseInt(binStr, 2, 64)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%d", i), nil
	}
	
	// Input is already in decimal or complex format
	return input, nil
}

func formatResult(result string) string {
	// Format according to the user's preferred format
	switch format {
	case "scientific":
		// Try to convert to scientific notation if it's a real number
		if !strings.Contains(result, "i") { // Not a complex number
			num, err := strconv.ParseFloat(result, 64)
			if err == nil {
				return fmt.Sprintf("%."+strconv.Itoa(precision)+"e", num)
			}
		}
	case "fraction":
		// For now, just return the standard format as proper fraction conversion would require more sophisticated implementation
		fallthrough
	default:
		// Standard format
		return result
	}
	return result
}

func processFileInput() error {
	content, err := os.ReadFile(inputFile)
	if err != nil {
		return err
	}
	
	lines := strings.Split(string(content), "\n")
	results := make([]string, 0, len(lines))
	
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue // Skip empty lines and comments
		}
		
		parts := strings.Fields(line)
		if len(parts) != 2 {
			fmt.Fprintf(os.Stderr, "Invalid line format: %s\n", line)
			continue
		}
		
		base := parts[0]
		exp := parts[1]
		
		// Convert numbers if needed
		convertedBase, err := convertNumberFormat(base)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error converting base %s: %v\n", base, err)
			continue
		}
		
		convertedExp, err := convertNumberFormat(exp)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error converting exponent %s: %v\n", exp, err)
			continue
		}
		
		calc := power.NewPowerCalculator(precision)
		result, err := calc.CalculatePower(convertedBase, convertedExp)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error calculating %s^%s: %v\n", base, exp, err)
			continue
		}
		
		formattedResult := formatResult(result)
		resultLine := fmt.Sprintf("%s^%s = %s", base, exp, formattedResult)
		results = append(results, resultLine)
	}
	
	if outputFile != "" {
		// Write all results to output file
		output := strings.Join(results, "\n") + "\n"
		err := os.WriteFile(outputFile, []byte(output), 0644)
		if err != nil {
			return err
		}
		fmt.Printf("Results written to %s\n", outputFile)
	} else {
		// Print all results to stdout
		for _, result := range results {
			fmt.Println(result)
		}
	}
	
	return nil
}