package cart

import "testing"

func TestCart(t *testing.T) {
	c := new(Cart)
	c.Reset()
	_ = c.Price()
}
