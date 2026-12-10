package cart_test

import (
	"testing"

	"example.com/shop/cart"
)

func TestExternal(t *testing.T) {
	c := &cart.Cart{}
	_ = c.Price()
}
