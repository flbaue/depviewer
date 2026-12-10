package cart

import "example.com/util"

// Order has a field named like Item's: access edges go to the field of the right struct (FR-112).
type Order struct {
	Name string
	_    [4]byte // blank fields give no node
	_    [4]byte
	*Item             // embedded through a pointer: extends
	util.List[string] // embedded generic type of another package: extends
}

// OrderName reads Order.Name, not Item.Name.
func OrderName(o Order) string { return o.Name }

// NewOrder writes a field in a composite literal: access.
func NewOrder() Order { return Order{Name: "o"} }

// Limit is initialised from another package: the edge comes from the variable (FR-112).
var Limit = util.MaxItems
