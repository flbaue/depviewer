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
