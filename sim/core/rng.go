package core

// Rng32 is a deterministic zero-allocation xorshift32 PRNG identical across Go & TinyGo WASM.
type Rng32 struct {
	state uint32
}

// NewRng creates a deterministic PRNG from seed (substituting non-zero default for 0).
func NewRng(seed uint32) Rng32 {
	if seed == 0 {
		seed = 0x9e3779b9
	}
	r := Rng32{state: seed}
	r.Next()
	r.Next()
	return r
}

// Next returns the next pseudo-random uint32.
func (r *Rng32) Next() uint32 {
	x := r.state
	x ^= x << 13
	x ^= x >> 17
	x ^= x << 5
	if x == 0 {
		x = 0x6d2b79f5
	}
	r.state = x
	return x
}

// Intn returns a pseudo-random integer in [0, n).
func (r *Rng32) Intn(n int) int {
	if n <= 1 {
		return 0
	}
	return int(r.Next() % uint32(n))
}

// MixSeed derives a deterministic non-zero seed from a game salt and 0-based index.
func MixSeed(salt, idx uint32) uint32 {
	h := salt ^ (idx * 0x9e3779b9) ^ 0x85ebca6b
	h ^= h >> 16
	h *= 0x85ebca6b
	h ^= h >> 13
	h *= 0xc2b2ae35
	h ^= h >> 16
	if h == 0 {
		return 1
	}
	return h
}

// DailySeed derives a deterministic non-zero seed from a game salt and YYYYMMDD date key.
func DailySeed(salt, dateKey uint32) uint32 {
	if dateKey == 0 {
		dateKey = 20261201
	}
	return MixSeed(salt^0x5a17c3d1, dateKey)
}
