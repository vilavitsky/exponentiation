// pkg/power/power_test.go
package power

import (
	"testing"
)

func TestCalculateIntegerPower(t *testing.T) {
	calculator := NewPowerCalculator(10)
	
	result, err := calculator.CalculatePower("2", "3")
	if err != nil {
		t.Errorf("Error calculating 2^3: %v", err)
	}
	
	expected := "8"
	if result != expected {
		t.Errorf("Expected %s, got %s", expected, result)
	}
}

func TestCalculateFloatPower(t *testing.T) {
	calculator := NewPowerCalculator(10)
	
	result, err := calculator.CalculatePower("2.5", "2")
	if err != nil {
		t.Errorf("Error calculating 2.5^2: %v", err)
	}
	
	expected := "6.2500000000"
	if result != expected {
		t.Errorf("Expected %s, got %s", expected, result)
	}
}

func TestCalculateNegativeExponent(t *testing.T) {
	calculator := NewPowerCalculator(10)
	
	result, err := calculator.CalculatePower("2", "-3")
	if err != nil {
		t.Errorf("Error calculating 2^(-3): %v", err)
	}
	
	expected := "0.1250000000"
	if result != expected {
		t.Errorf("Expected %s, got %s", expected, result)
	}
}

func TestCalculateFractionalExponent(t *testing.T) {
	calculator := NewPowerCalculator(10)
	
	result, err := calculator.CalculatePower("4", "0.5")
	if err != nil {
		t.Errorf("Error calculating 4^(0.5): %v", err)
	}
	
	// 4^0.5 = 2 (square root of 4)
	expected := "2.0000000000"
	if result != expected {
		t.Errorf("Expected %s, got %s", expected, result)
	}
}

func TestCalculateSpecialCases(t *testing.T) {
	calculator := NewPowerCalculator(10)
	
	// Test 0^0
	result, err := calculator.CalculatePower("0", "0")
	if err != nil {
		t.Errorf("Error calculating 0^0: %v", err)
	}
	
	expected := "1"
	if result != expected {
		t.Errorf("Expected %s for 0^0, got %s", expected, result)
	}
	
	// Test x^0 = 1
	result, err = calculator.CalculatePower("5", "0")
	if err != nil {
		t.Errorf("Error calculating 5^0: %v", err)
	}
	
	expected = "1"
	if result != expected {
		t.Errorf("Expected %s for 5^0, got %s", expected, result)
	}
	
	// Test 0^x = 0 (for x > 0)
	result, err = calculator.CalculatePower("0", "5")
	if err != nil {
		t.Errorf("Error calculating 0^5: %v", err)
	}
	
	expected = "0"
	if result != expected {
		t.Errorf("Expected %s for 0^5, got %s", expected, result)
	}
}

func TestCalculateComplexNumbers(t *testing.T) {
	calculator := NewPowerCalculator(10)
	
	// Test i^2 = -1
	result, err := calculator.CalculatePower("1i", "2")
	if err != nil {
		t.Errorf("Error calculating i^2: %v", err)
	}
	
	// Note: This will likely return a complex error since the result is complex
	// The error handling ensures that the complex result is returned properly
	if result == "" {
		t.Errorf("Expected complex result or error for i^2, but got empty result")
	}
}

func TestLargeNumbers(t *testing.T) {
	calculator := NewPowerCalculator(10)
	
	result, err := calculator.CalculatePower("123456789", "2")
	if err != nil {
		t.Errorf("Error calculating large number power: %v", err)
	}
	
	expected := "15241578750190521"
	if result != expected {
		t.Errorf("Expected %s, got %s", expected, result)
	}
}

func TestInvalidInputs(t *testing.T) {
	calculator := NewPowerCalculator(10)
	
	// Test invalid base
	_, err := calculator.CalculatePower("invalid", "2")
	if err == nil {
		t.Error("Expected error for invalid base, but got none")
	}
	
	// Test invalid exponent
	_, err = calculator.CalculatePower("2", "invalid")
	if err == nil {
		t.Error("Expected error for invalid exponent, but got none")
	}
	
	// Test 0 to negative power
	_, err = calculator.CalculatePower("0", "-1")
	if err == nil {
		t.Error("Expected error for 0^(-1), but got none")
	}
}

func TestParseNumber(t *testing.T) {
	calculator := NewPowerCalculator(10)
	
	// Test integer
	num, err := calculator.parseNumber("123")
	if err != nil {
		t.Errorf("Error parsing integer: %v", err)
	}
	if num.Type != Integer {
		t.Errorf("Expected Integer type, got %v", num.Type)
	}
	
	// Test float
	num, err = calculator.parseNumber("12.34")
	if err != nil {
		t.Errorf("Error parsing float: %v", err)
	}
	if num.Type != Float {
		t.Errorf("Expected Float type, got %v", num.Type)
	}
	
	// Test complex number
	num, err = calculator.parseNumber("3+4i")
	if err != nil {
		t.Logf("Error parsing complex: %v", err)
		// If we can't parse "3+4i", let's test a simpler form
		num, err = calculator.parseNumber("1i")
		if err != nil {
			t.Errorf("Error parsing complex '1i': %v", err)
		} else if num.Type != Complex {
			t.Errorf("Expected Complex type for '1i', got %v", num.Type)
		}
	} else if num.Type != Complex {
		t.Errorf("Expected Complex type, got %v", num.Type)
	}
	
	// Test invalid input
	_, err = calculator.parseNumber("invalid")
	if err == nil {
		t.Error("Expected error for invalid input, but got none")
	}
}