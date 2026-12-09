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
