package util

import "example.com/shop/money"

// List is generic (FR-111: a method on a generic receiver is a child of its type).
type List[E any] struct{ items []E }

// Push has a generic receiver.
func (l *List[E]) Push(e E) { l.items = append(l.items, e) }

// T has the name of the type parameter of Map and of the local type in Local.
type T struct{}

// Map is generic: its type parameter T gives no edge, not even to util.T (FR-112).
func Map[T any](v T) T { return v }

// Local declares a type T of its own: no edge to util.T.
func Local() int {
	type T struct{ Y int }
	return T{}.Y
}

// Price uses a package of example.com/shop, which imports util: the workspace links both ways,
// whatever order the modules are found in (FR-053).
func Price() money.Amount { return 0 }

// OnlyC is a constraint: its type element Celsius gives uses, not extends (FR-112).
type OnlyC interface{ Celsius }

// Anon embeds T in an anonymous struct: that is no extends of a declared type, but a use (FR-112).
func Anon() any { return struct{ T }{} }
