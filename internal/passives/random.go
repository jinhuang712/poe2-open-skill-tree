package passives

import (
	"math"
	"math/bits"
)

// random is the Mersenne Twister with the draws of the first version of this program, which was written in Python.
// The search for a route draws from it, so the same plan still gets the same route.
type random struct {
	state [624]uint32
	next  int
}

const (
	shift  = 397
	size   = 624
	upper  = 0x80000000
	lower  = 0x7fffffff
	matrix = 0x9908b0df
)

// newRandom starts the generator from the seed 1.
func newRandom() *random {
	r := &random{next: size}
	r.state[0] = 19650218
	for i := 1; i < size; i++ {
		r.state[i] = 1812433253*(r.state[i-1]^r.state[i-1]>>30) + uint32(i)
	}
	const seed = 1
	i := 1
	for range size {
		r.state[i] = (r.state[i] ^ (r.state[i-1]^r.state[i-1]>>30)*1664525) + seed
		i = r.step(i)
	}
	for range size - 1 {
		r.state[i] = (r.state[i] ^ (r.state[i-1]^r.state[i-1]>>30)*1566083941) - uint32(i)
		i = r.step(i)
	}
	r.state[0] = upper
	return r
}

func (r *random) step(i int) int {
	if i+1 < size {
		return i + 1
	}
	r.state[0] = r.state[size-1]
	return 1
}

func (r *random) word() uint32 {
	if r.next == size {
		for k := range size {
			y := r.state[k]&upper | r.state[(k+1)%size]&lower
			r.state[k] = r.state[(k+shift)%size] ^ y>>1 ^ (y&1)*matrix
		}
		r.next = 0
	}
	y := r.state[r.next]
	r.next++
	y ^= y >> 11
	y ^= y << 7 & 0x9d2c5680
	y ^= y << 15 & 0xefc60000
	return y ^ y>>18
}

// below returns a number from 0 to n-1.
func (r *random) below(n int) int {
	drop := 32 - bits.Len(uint(n))
	for {
		if k := int(r.word() >> drop); k < n {
			return k
		}
	}
}

// half tells heads from tails.
func (r *random) half() bool {
	a, b := r.word()>>5, r.word()>>6
	return (float64(a)*(1<<26)+float64(b))/(1<<53) < .5
}

// sample returns k of the passives in a random order.
func (r *random) sample(from []ID, k int) []ID {
	out, most := make([]ID, k), 21
	if k > 5 {
		most += int(math.Pow(4, math.Ceil(math.Log(float64(k*3))/math.Log(4))))
	}
	if len(from) <= most {
		pool := append([]ID(nil), from...)
		for i := range out {
			j := r.below(len(from) - i)
			out[i], pool[j] = pool[j], pool[len(from)-i-1]
		}
		return out
	}
	drawn := map[int]bool{}
	for i := range out {
		j := r.below(len(from))
		for drawn[j] {
			j = r.below(len(from))
		}
		drawn[j], out[i] = true, from[j]
	}
	return out
}
