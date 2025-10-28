# Power Application

Power is a command-line tool that computes base^exponent with high precision and support for various number formats.

## Installation

```bash
cd power_app
go mod tidy
go build -o power cmd/power/main.go
```

## Usage

### Basic usage
```bash
./power 2 3        # Calculates 2^3
./power -b 2 -e 3  # Same calculation using flags
```

### Using different number formats
```bash
./power 0x10 2     # Hexadecimal base (16^2)
./power 0b10 3     # Binary base (2^3)
```

### Working with complex numbers
```bash
./power "3+4i" 2   # Complex base
./power "1i" 2     # Imaginary unit squared
```

### Adjusting precision
```bash
./power -p 5 2 3.5  # 5 decimal places precision
```

### Batch processing
```bash
./power -i input.txt -o output.txt  # Process file input
```

### Output formats
```bash
./power -f standard 2 10    # Standard format
./power -f scientific 2 10  # Scientific notation
```

## Features

- Supports integer, floating-point, and complex number calculations
- Handles negative and fractional exponents
- Supports different number formats (decimal, binary, hexadecimal)
- Batch processing from input files
- Multiple output formats
- High precision calculations
- Special cases handling (0^0, x^0, etc.)
- Error handling and validation

## Input File Format

The input file should contain pairs of numbers separated by whitespace, one pair per line:

```
# This is a comment
2 3
0x10 2
3.14 2.5
```

## Supported Operations

- Integer exponentiation: `2^10`
- Float exponentiation: `2.5^3.2`
- Negative exponents: `2^-3`
- Fractional exponents: `4^0.5` (square root)
- Complex numbers: `(3+4i)^2`
- Special cases: `0^0`, `x^0`, `0^x`

## Examples

1. Basic calculation: `./power 2 8` (computes 2^8 = 256)
2. Fractional exponent: `./power 16 0.5` (computes square root of 16 = 4)
3. Negative exponent: `./power 10 -2` (computes 1/100 = 0.01)
4. Complex number: `./power "1i" 2` (computes i^2 = -1)
5. Large numbers: `./power 123456789 2`
6. Batch processing: `./power -i calculations.txt -o results.txt`

## Error Handling

The application handles various error conditions:
- Invalid number formats
- Division by zero cases (like 0^negative_number)
- Infinite results
- Overflow conditions
- Invalid input files

## Precision

By default, calculations are displayed with 10 decimal places of precision. This can be adjusted using the `-p` flag.