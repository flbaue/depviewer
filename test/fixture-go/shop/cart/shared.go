package cart

// Several names in one declaration (FR-112).
var sharedA, sharedB *Item

// Shared has two fields with one type.
type Shared struct{ first, second *Item }

func pair() (int, error) { return 1, nil }
func one() int           { return 1 }
func two() int           { return 2 }

var left, right = pair()
var only, _ = pair()
var own1, own2 = one(), two()
var own3, _ = one(), two()
