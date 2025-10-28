# Power Application

This is a command-line tool that computes base^exponent with high precision and support for various number formats.

## Features

- Supports integer, floating-point, and complex number calculations
- Handles negative and fractional exponents
- Supports different number formats (decimal, binary, hexadecimal)
- Batch processing from input files
- Multiple output formats
- High precision calculations
- Special cases handling (0^0, x^0, etc.)
- Error handling and validation

## Getting Started

### Prerequisites

- Go 1.21 or higher

### Installation

1. Clone the repository
2. Navigate to the project directory
3. Run `go mod tidy` to install dependencies
4. Build the application: `go build -o power cmd/power/main.go`

### Usage

```bash
# Basic usage
./power 2 3

# Using flags
./power -b 2 -e 3

# With precision
./power -p 5 2 3.5

# From input file
./power -i input.txt -o output.txt
```

For more details, see the [full documentation](docs/README.md).