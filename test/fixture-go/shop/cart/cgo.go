package cart

/*
#include <stdlib.h>
*/
import "C"

// Cgo is left out with CGO_ENABLED=0 (FR-109).
func Cgo() { C.puts(nil) }
