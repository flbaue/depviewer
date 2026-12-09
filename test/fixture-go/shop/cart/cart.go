package cart

import "example.com/util"

// Priced is anything with a price (FR-112: a call through an interface goes to its method).
type Priced interface {
	Price() float64
}

// Item is embedded in Cart (FR-112: embedding gives an extends edge).
type Item struct {
	Name string
}

// Label is promoted to Cart (FR-112: a promoted call goes to the method on Item).
func (i Item) Label() string { return i.Name }

// Cart embeds Item.
type Cart struct {
	Item
	Discount float64
}

// Alias is a type alias (FR-111).
type Alias = util.Celsius

// Total is a defined type (FR-111: class).
type Total float64

// Compile-time check: the file needs Priced and Cart (FR-112: var _ gives uses edges from its file).
var _ Priced = (*Cart)(nil)

// Price implements Priced.
func (c *Cart) Price() float64 { return float64(c.Total()) }

// Total sums up (calls through the interface, FR-112).
func (c *Cart) Total() Total { return Total(len(c.Name)) }

// Add uses the package-level variable of another module (FR-112: access edge).
func (c *Cart) Add(unit string) { _ = util.DefaultUnit; c.Name = unit }

// Exported is exported (vis +).
func Exported() {}

// hidden is unexported (vis ~).
func hidden() {}
