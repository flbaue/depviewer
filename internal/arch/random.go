package arch

// Random is java.util.Random, so the Go port of DecideCheck writes the same random views as the
// Java one (spec FR-073): same seed, same sequence.
type Random struct{ seed int64 }

const (
	randomMultiplier = 0x5DEECE66D
	randomAddend     = 0xB
	randomMask       = (1 << 48) - 1
)

// NewRandom returns a Random with the given seed.
func NewRandom(seed int64) *Random {
	return &Random{seed: (seed ^ randomMultiplier) & randomMask}
}

func (r *Random) next(bits int) int {
	r.seed = (r.seed*randomMultiplier + randomAddend) & randomMask
	return int(int32(uint64(r.seed) >> uint(48-bits)))
}

// NextInt is Random.nextInt(n), n > 0.
func (r *Random) NextInt(n int) int {
	if n&(n-1) == 0 { // a power of two
		return int(int64(n) * int64(r.next(31)) >> 31)
	}
	for {
		bits := r.next(31)
		val := bits % n
		if int32(bits)-int32(val)+int32(n-1) >= 0 { // no overflow in Java's int arithmetic
			return val
		}
	}
}
