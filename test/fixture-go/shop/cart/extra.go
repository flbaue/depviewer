package cart

// Reset is declared in another file than Cart: a top-level method Cart.Reset of this file (FR-111).
func (c *Cart) Reset() { c.Name = "" }
