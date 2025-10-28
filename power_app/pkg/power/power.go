// pkg/power/power.go
package power

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"math/cmplx"
	"strconv"
	"strings"
)

// NumberType represents the type of number
type NumberType int

const (
	Integer NumberType = iota
	Float
	Complex
)

// Number represents a number that can be integer, float, or complex
type Number struct {
	Type NumberType
	Int  *big.Int
	Float float64
	Complex complex128
}

// PowerCalculator provides methods for exponentiation
type PowerCalculator struct {
	precision int
}

// NewPowerCalculator creates a new PowerCalculator with specified precision
func NewPowerCalculator(precision int) *PowerCalculator {
	if precision <= 0 {
		precision = 10
	}
	return &PowerCalculator{
		precision: precision,
	}
}

// CalculatePower computes base raised to the exponent power
func (pc *PowerCalculator) CalculatePower(baseStr, expStr string) (string, error) {
	base, err := pc.parseNumber(baseStr)
	if err != nil {
		return "", fmt.Errorf("error parsing base: %v", err)
	}
	
	exp, err := pc.parseNumber(expStr)
	if err != nil {
		return "", fmt.Errorf("error parsing exponent: %v", err)
	}

	// Perform the exponentiation based on types
	return pc.calculatePowerTypes(base, exp)
}

// parseNumber parses a string representation to a Number struct
func (pc *PowerCalculator) parseNumber(s string) (Number, error) {
	s = strings.TrimSpace(s)
	
	if s == "" {
		return Number{}, errors.New("empty input")
	}
	
	// Check if it's a complex number
	if isComplexNumber(s) {
		cmplxVal, err := parseComplex(s)
		if err != nil {
			return Number{}, err
		}
		return Number{
			Type: Complex,
			Complex: cmplxVal,
		}, nil
	}
	
	// Check if it's an integer
	if isInteger(s) {
		intVal, ok := new(big.Int).SetString(s, 10)
		if !ok {
			return Number{}, errors.New("invalid integer format")
		}
		return Number{
			Type: Integer,
			Int: intVal,
		}, nil
	}
	
	// Otherwise, treat as float
	floatVal, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return Number{}, errors.New("invalid number format")
	}
	
	// Check for special float values
	if math.IsInf(floatVal, 0) {
		return Number{}, errors.New("input is infinite")
	}
	if math.IsNaN(floatVal) {
		return Number{}, errors.New("input is not a number")
	}
	
	return Number{
		Type: Float,
		Float: floatVal,
	}, nil
}

// calculatePowerTypes performs exponentiation based on number types
func (pc *PowerCalculator) calculatePowerTypes(base, exp Number) (string, error) {
	// If either is complex, do complex exponentiation
	if base.Type == Complex || exp.Type == Complex {
		return pc.calculateComplexPower(base, exp)
	}
	
	// If both are integers and exponent is non-negative, do integer exponentiation
	if base.Type == Integer && exp.Type == Integer && exp.Int.Sign() >= 0 && exp.Int.IsInt64() {
		expInt64 := exp.Int.Int64()
		// Remove limit to allow large integer calculations (only limited by memory)
		if expInt64 >= 0 {
			result := new(big.Int).Exp(base.Int, exp.Int, nil)
			return result.String(), nil
		}
	}
	
	// Otherwise use float exponentiation
	return pc.calculateFloatPower(base, exp)
}

// calculateComplexPower handles complex number exponentiation
func (pc *PowerCalculator) calculateComplexPower(base, exp Number) (string, error) {
	baseCmplx := base.Complex
	if base.Type != Complex {
		if base.Type == Integer {
			f, _ := new(big.Float).SetInt(base.Int).Float64()
			baseCmplx = complex(f, 0)
		} else { // Float
			baseCmplx = complex(base.Float, 0)
		}
	}
	
	expCmplx := exp.Complex
	if exp.Type != Complex {
		if exp.Type == Integer {
			f, _ := new(big.Float).SetInt(exp.Int).Float64()
			expCmplx = complex(f, 0)
		} else { // Float
			expCmplx = complex(exp.Float, 0)
		}
	}

	result := cmplx.Pow(baseCmplx, expCmplx)
	return formatComplex(result, pc.precision), nil
}

// calculateFloatPower handles float number exponentiation
func (pc *PowerCalculator) calculateFloatPower(base, exp Number) (string, error) {
	baseFloat := base.Float
	if base.Type == Integer {
		var acc big.Accuracy
		baseFloat, acc = new(big.Float).SetInt(base.Int).Float64()
		if acc != big.Exact {
			// The conversion wasn't exact, but we'll still use it
			// In a more rigorous implementation, we might want to handle this differently
		}
	}
	
	expFloat := exp.Float
	if exp.Type == Integer {
		var acc big.Accuracy
		expFloat, acc = new(big.Float).SetInt(exp.Int).Float64()
		if acc != big.Exact {
			// The conversion wasn't exact, but we'll still use it
			// In a more rigorous implementation, we might want to handle this differently
		}
	}

	// Handle special cases
	result, err := pc.handleSpecialCases(baseFloat, expFloat)
	if err != nil {
		return "", err
	}

	if result != nil {
		return formatFloat(*result, pc.precision), nil
	}

	// Compute power
	resultValue := math.Pow(baseFloat, expFloat)

	// Check for overflow, underflow, or invalid operations
	if math.IsInf(resultValue, 0) {
		return "", errors.New("result is infinite")
	}
	if math.IsNaN(resultValue) {
		return "", errors.New("result is not a number")
	}

	return formatFloat(resultValue, pc.precision), nil
}

// handleSpecialCases handles special cases like 0^0, x^0, 0^x, etc.
func (pc *PowerCalculator) handleSpecialCases(base, exp float64) (*float64, error) {
	// Case: 0^0 (undefined, but often treated as 1 in some contexts)
	if base == 0 && exp == 0 {
		result := 1.0 // By convention in many contexts
		return &result, nil
	}

	// Case: x^0 = 1 (for any x including 0)
	if exp == 0 {
		result := 1.0
		return &result, nil
	}

	// Case: 0^x where x > 0 = 0
	if base == 0 && exp > 0 {
		result := 0.0
		return &result, nil
	}

	// Case: 0^x where x < 0 (undefined - division by zero)
	if base == 0 && exp < 0 {
		return nil, errors.New("undefined: zero cannot be raised to negative power")
	}

	// Case: 1^x = 1
	if base == 1 {
		result := 1.0
		return &result, nil
	}

	// For negative base with non-integer exponent, result is complex
	if base < 0 && exp != math.Floor(exp) {
		// Use complex number calculation
		baseCmplx := complex(base, 0)
		expCmplx := complex(exp, 0)
		resultCmplx := cmplx.Pow(baseCmplx, expCmplx)
		return nil, errors.New("result is complex: " + formatComplex(resultCmplx, pc.precision))
	}

	return nil, nil
}

// isComplexNumber checks if the string representation is a complex number
func isComplexNumber(s string) bool {
	return strings.Contains(s, "i") || strings.Contains(s, "j")
}

// isInteger checks if the string represents an integer
func isInteger(s string) bool {
	_, err := strconv.ParseInt(s, 10, 64)
	return err == nil
}

// parseComplex parses a string representation of a complex number
func parseComplex(s string) (complex128, error) {
	s = strings.TrimSpace(s)
	
	// Handle pure imaginary number like "3i" or "5j"
	if strings.HasSuffix(s, "i") || strings.HasSuffix(s, "j") {
		imagStr := s[:len(s)-1]
		
		// Handle "i" or "j" without coefficient (meaning 1i or 1j)
		if imagStr == "" || imagStr == "+" {
			return complex(0, 1), nil
		}
		if imagStr == "-" {
			return complex(0, -1), nil
		}
		
		imag, err := strconv.ParseFloat(imagStr, 64)
		if err != nil {
			return 0, errors.New("invalid imaginary part")
		}
		return complex(0, imag), nil
	}

	// Handle complex numbers in format like "3+4i", "2-5j", "4i+3", etc.
	var real, imag float64
	var err error
	
	// Look for + or - after the first character (to avoid negative real parts)
	// Find the position of i or j
	iPos := strings.Index(s, "i")
	if iPos == -1 {
		iPos = strings.Index(s, "j")
	}
	
	if iPos != -1 {
		// Complex number with both real and imaginary parts
		// Find the operator between real and imaginary parts
		lastOpPos := -1
		for i := 1; i < len(s); i++ {
			if s[i] == '+' || s[i] == '-' {
				// Check if it's the sign of the imaginary part
				if i < iPos {
					lastOpPos = i
				} else {
					break
				}
			}
		}
		
		if lastOpPos != -1 {
			// Split the string at the last operator before 'i' or 'j'
			realStr := s[:lastOpPos]
			imagStr := s[lastOpPos:iPos]
			
			// Parse real part
			if realStr != "" {
				real, err = strconv.ParseFloat(realStr, 64)
				if err != nil {
					return 0, errors.New("invalid real part")
				}
			}
			
			// Handle case where imagStr is just "+" or "-"
			if imagStr == "+" {
				imag = 1
			} else if imagStr == "-" {
				imag = -1
			} else {
				imag, err = strconv.ParseFloat(imagStr, 64)
				if err != nil {
					return 0, errors.New("invalid imaginary part")
				}
			}
		} else {
			// Only imaginary part (no real part)
			imagStr := strings.ReplaceAll(s, "i", "")
			imagStr = strings.ReplaceAll(imagStr, "j", "")
			
			// Handle case where imagStr is just "1" or empty (meaning 1i or i)
			if imagStr == "" || imagStr == "+" {
				imag = 1
			} else if imagStr == "-" {
				imag = -1
			} else {
				var err error
				imag, err = strconv.ParseFloat(imagStr, 64)
				if err != nil {
					return 0, errors.New("invalid imaginary part")
				}
			}
		}
		
		return complex(real, imag), nil
	}
	
	// If no imaginary part found, treat as real number
	real, err = strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, errors.New("invalid number format")
	}
	
	return complex(real, 0), nil
}

// formatComplex formats a complex number as a string
func formatComplex(c complex128, precision int) string {
	real := real(c)
	imag := imag(c)
	
	realStr := formatFloat(real, precision)
	imagStr := formatFloat(math.Abs(imag), precision)
	
	// Format the imaginary part appropriately
	if imag == 0 {
		return realStr
	} else if real == 0 {
		if imag == 1 {
			return "1i"
		} else if imag == -1 {
			return "-1i"
		} else if imag < 0 {
			return "-" + imagStr + "i"
		} else {
			return imagStr + "i"
		}
	} else {
		// Both real and imaginary parts exist
		if imag > 0 {
			return realStr + "+" + imagStr + "i"
		} else {
			return realStr + "-" + imagStr + "i"
		}
	}
}

// formatFloat formats a float according to precision
func formatFloat(f float64, precision int) string {
	return strconv.FormatFloat(f, 'f', precision, 64)
}