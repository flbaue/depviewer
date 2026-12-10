package main

import (
	"fmt"
	"net/http"

	"example.com/missing/thing"
	"example.com/shop/cart"
	"example.com/util"
)

func main() {
	c := &cart.Cart{}
	c.Add(util.DefaultUnit)
	fmt.Println(c.Total(), c.Label(), cost(c), util.Format(util.Celsius(2)), http.MethodGet, thing.Name)
}

// cost calls through the interface: the edge goes to Priced.Price (FR-112).
func cost(p cart.Priced) float64 { return p.Price() }
