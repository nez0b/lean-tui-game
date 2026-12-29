package art

import "math"

// hash gives a repeatable random number in [0,1) for a place.
func hash(x, y, z int) float64 {
	n := uint64(uint32(x))*0x9E3779B97F4A7C15 ^ uint64(uint32(y))*0xC2B2AE3D27D4EB4F ^ uint64(uint32(z))*0x165667B19E3779F9
	n ^= n >> 29
	n *= 0xBF58476D1CE4E5B9
	n ^= n >> 32
	n *= 0x94D049BB133111EB
	n ^= n >> 31
	return float64(n>>11) / (1 << 53)
}

func smooth(t float64) float64      { return t * t * (3 - 2*t) }
func lerp(a, b, t float64) float64  { return a + (b-a)*t }
func clamp(v, a, b float64) float64 { return min(max(v, a), b) }

// noise is smooth random variation in space, 0 to 1.
func noise(x, y, z float64) float64 {
	xi, yi, zi := math.Floor(x), math.Floor(y), math.Floor(z)
	u, v, w := smooth(x-xi), smooth(y-yi), smooth(z-zi)
	at := func(dx, dy, dz int) float64 { return hash(int(xi)+dx, int(yi)+dy, int(zi)+dz) }
	return lerp(
		lerp(lerp(at(0, 0, 0), at(1, 0, 0), u), lerp(at(0, 1, 0), at(1, 1, 0), u), v),
		lerp(lerp(at(0, 0, 1), at(1, 0, 1), u), lerp(at(0, 1, 1), at(1, 1, 1), u), v), w)
}

// fbm layers noise at several scales, like coastlines and clouds.
func fbm(x, y, z float64, octaves int) float64 {
	sum, amp, norm := 0.0, 1.0, 0.0
	for range octaves {
		sum += amp * noise(x, y, z)
		norm += amp
		x, y, z, amp = x*2.03+17, y*2.03+31, z*2.03+7, amp/2
	}
	return sum / norm
}
