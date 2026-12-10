package util

import "fmt"

// Celsius is a defined type (FR-111: class).
type Celsius float64

// DefaultUnit is a package-level variable (FR-111: field; FR-112: access edge when read).
var DefaultUnit = "EUR"

// MaxItems is a package-level constant.
const MaxItems = 10

// Format formats a Celsius (cross-module call from example.com/shop links here, FR-053).
func Format(c Celsius) string { return fmt.Sprintf("%v°C", float64(c)) }

// hidden is unexported (vis ~).
func hidden() string { return DefaultUnit }

// Handler is a package-level variable that holds a function: calling it reads the variable (FR-112).
var Handler = func() {}

// Check returns the predeclared error, which gives no edge (FR-112).
func Check() error { return nil }

// Temp is an alias: a method on it, in this file, is a child of the type it names (FR-111).
type Temp = Celsius

// Kelvin has the alias as its receiver.
func (t Temp) Kelvin() float64 { return float64(t) + 273.15 }

func init() {}

// init32 is no init, though its name is "init" and the line of the init above (FR-111).
func init32() {}

// Sum reads MaxItems into a local variable: the local gives no edge (FR-112).
func Sum() int {
	total := MaxItems
	return total
}

// Limit is a package-level variable.
var Limit = 3

// NewLimit copies Limit with new(expr) of Go 1.26: it reads Limit, it creates no Limit (FR-112).
func NewLimit() *int { return new(Limit) }
