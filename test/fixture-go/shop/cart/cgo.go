package cart

/*
#include <stdlib.h>
*/
import "C"

// Cgo is left out without --trust-project (FR-109).
func Cgo() { C.puts(nil) }
