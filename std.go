// Copyright 2009 The Go Authors.
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions are
// met:
//
//    * Redistributions of source code must retain the above copyright
// notice, this list of conditions and the following disclaimer.
//    * Redistributions in binary form must reproduce the above
// copyright notice, this list of conditions and the following disclaimer
// in the documentation and/or other materials provided with the
// distribution.
//    * Neither the name of Google LLC nor the names of its
// contributors may be used to endorse or promote products derived from
// this software without specific prior written permission.
//
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
// OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

package geom

import (
	"math"
	"math/bits"
)

// hypot returns math.Hypot as the assembly of amd64 computes it, the larger of p and q times the
// root of one plus the square of their ratio; the pure Go form, which most other architectures
// run, may fuse that square into its sum.
func hypot(p, q float64) float64 {
	p, q = math.Abs(p), math.Abs(q)
	switch {
	case math.IsInf(p, 1) || math.IsInf(q, 1):
		return math.Inf(1)
	case math.IsNaN(p) || math.IsNaN(q):
		return math.NaN()
	}
	if p < q {
		p, q = q, p
	}
	if p == 0 {
		return 0
	}

	slope := q / p

	return p * math.Sqrt(1+float64(slope*slope))
}

// sincos returns math.Sincos with every product rounded before it is added.
func sincos(x float64) (float64, float64) {
	switch {
	case x == 0:
		return x, 1
	case math.IsNaN(x) || math.IsInf(x, 0):
		return math.NaN(), math.NaN()
	}

	turns, z := quadrant(math.Abs(x))
	s, c := sinKernel(z), cosKernel(z)
	switch turns {
	case 1:
		s, c = c, -s
	case 2:
		s, c = -s, -c
	case 3:
		s, c = -c, s
	}
	if x < 0 {
		return -s, c
	}

	return s, c
}

// sin returns math.Sin with every product rounded before it is added, the sine sincos returns.
func sin(x float64) float64 {
	s, _ := sincos(x)

	return s
}

// cos returns math.Cos with every product rounded before it is added, the cosine sincos returns.
func cos(x float64) float64 {
	_, c := sincos(x)

	return c
}

// quadrant returns, for a finite x of no sign, the number of quarter turns nearest it modulo four
// and what is left of x within an eighth of a turn, by π/4 split in three parts below 2²⁹ and by
// the bits of 4/π from there.
func quadrant(x float64) (int, float64) {
	if x >= 1<<29 {
		const shift, mask, bias = 52, 0x7FF, 1023

		ix := math.Float64bits(x)
		exp := int(ix>>shift&mask) - bias - shift
		ix &^= mask << shift
		ix |= 1 << shift

		digit, bitshift := uint(exp+61)/64, uint(exp+61)%64
		z0 := (fourOverPi[digit] << bitshift) | (fourOverPi[digit+1] >> (64 - bitshift))
		z1 := (fourOverPi[digit+1] << bitshift) | (fourOverPi[digit+2] >> (64 - bitshift))
		z2 := (fourOverPi[digit+2] << bitshift) | (fourOverPi[digit+3] >> (64 - bitshift))

		z2hi, _ := bits.Mul64(z2, ix)
		z1hi, z1lo := bits.Mul64(z1, ix)
		z0lo := z0 * ix
		lo, carry := bits.Add64(z1lo, z2hi, 0)
		hi, _ := bits.Add64(z0lo, z1hi, carry)

		j := hi >> 61
		hi = hi<<3 | lo>>61
		lz := uint(bits.LeadingZeros64(hi))
		e := uint64(bias - (lz + 1))
		hi = (hi << (lz + 1)) | (lo >> (64 - (lz + 1)))
		hi >>= 64 - shift
		hi |= e << shift

		z := math.Float64frombits(hi)
		if j&1 == 1 {
			j++
			z--
		}

		return int(j / 2 % 4), z * (math.Pi / 4)
	}

	const (
		pi4A = 7.85398125648498535156e-1
		pi4B = 3.77489470793079817668e-8
		pi4C = 2.69515142907905952645e-15
	)

	j := uint64(x * (4 / math.Pi))
	y := float64(j)
	if j&1 == 1 {
		j++
		y++
	}

	return int(j / 2 % 4), x - float64(y*pi4A) - float64(y*pi4B) - float64(y*pi4C)
}

// sinKernel returns the sine of z within an eighth of a turn of zero.
func sinKernel(z float64) float64 {
	zz := z * z

	return z + float64(z*zz*polynomial(zz, sinCoefficients[:]))
}

// cosKernel returns the cosine of z within an eighth of a turn of zero.
func cosKernel(z float64) float64 {
	zz := z * z

	return 1 - float64(0.5*zz) + float64(zz*zz*polynomial(zz, cosCoefficients[:]))
}

// atan2 returns math.Atan2 with every product rounded before it is added.
func atan2(y, x float64) float64 {
	switch {
	case math.IsNaN(y) || math.IsNaN(x):
		return math.NaN()
	case y == 0 && !math.Signbit(x):
		return math.Copysign(0, y)
	case y == 0:
		return math.Copysign(math.Pi, y)
	case x == 0:
		return math.Copysign(math.Pi/2, y)
	case math.IsInf(x, 1) && math.IsInf(y, 0):
		return math.Copysign(math.Pi/4, y)
	case math.IsInf(x, 1):
		return math.Copysign(0, y)
	case math.IsInf(x, -1) && math.IsInf(y, 0):
		return math.Copysign(3*math.Pi/4, y)
	case math.IsInf(x, -1):
		return math.Copysign(math.Pi, y)
	case math.IsInf(y, 0):
		return math.Copysign(math.Pi/2, y)
	}

	ratio := y / x
	angle := math.Copysign(satan(math.Abs(ratio)), ratio)
	if x < 0 {
		if angle <= 0 {
			return angle + math.Pi
		}

		return angle - math.Pi
	}

	return angle
}

// acos returns math.Acos with every product rounded before it is added, π/2 less the arcsine. A
// sine past one leaves no cosine, a NaN that runs through to the result.
func acos(x float64) float64 {
	sine := math.Abs(x)
	cosine := math.Sqrt(1 - float64(sine*sine))

	var arcsine float64
	if sine > 0.7 {
		arcsine = math.Pi/2 - satan(cosine/sine)
	} else {
		arcsine = satan(sine / cosine)
	}

	return math.Pi/2 - math.Copysign(arcsine, x)
}

// satan returns the arctangent of an x of no sign, reduced to the range of xatan.
func satan(x float64) float64 {
	const (
		moreBits = 6.123233995736765886130e-17
		tan3Pi8  = 2.41421356237309504880
	)

	if x <= 0.66 {
		return xatan(x)
	}
	if x > tan3Pi8 {
		return math.Pi/2 - xatan(1/x) + moreBits
	}

	return math.Pi/4 + xatan((x-1)/(x+1)) + 0.5*moreBits
}

// xatan returns the arctangent of an x within 0.66 of zero.
func xatan(x float64) float64 {
	z := x * x
	z = z * polynomial(z, atanNumerator[:]) / polynomial(z, atanDenominator[:])

	return float64(x*z) + x
}

// pow returns math.Pow with every product rounded before it is added: the whole part of the
// power by successive squarings of the fraction of x, the rest through exp and log.
func pow(x, y float64) float64 {
	switch {
	case y == 0 || x == 1:
		return 1
	case y == 1:
		return x
	case math.IsNaN(x) || math.IsNaN(y):
		return math.NaN()
	case x == 0:
		odd := math.Signbit(x) && isOddInteger(y)
		switch {
		case y < 0 && odd:
			return math.Inf(-1)
		case y < 0:
			return math.Inf(1)
		case odd:
			return x
		default:
			return 0
		}
	case math.IsInf(y, 0):
		switch {
		case x == -1:
			return 1
		case (math.Abs(x) < 1) == math.IsInf(y, 1):
			return 0
		default:
			return math.Inf(1)
		}
	case math.IsInf(x, -1):
		return pow(1/x, -y)
	case math.IsInf(x, 1) && y < 0:
		return 0
	case math.IsInf(x, 1):
		return math.Inf(1)
	case y == 0.5:
		return math.Sqrt(x)
	case y == -0.5:
		return 1 / math.Sqrt(x)
	}

	whole, fraction := math.Modf(math.Abs(y))
	if fraction != 0 && x < 0 {
		return math.NaN()
	}
	if whole >= 1<<63 {
		switch {
		case x == -1:
			return 1
		case (math.Abs(x) < 1) == (y > 0):
			return 0
		default:
			return math.Inf(1)
		}
	}

	mantissa, exponent := 1.0, 0
	if fraction != 0 {
		if fraction > 0.5 {
			fraction--
			whole++
		}
		mantissa = exp(fraction * log(x))
	}

	square, squareExponent := math.Frexp(x)
	for i := int64(whole); i != 0; i >>= 1 {
		if squareExponent < -1<<12 || 1<<12 < squareExponent {
			exponent += squareExponent

			break
		}
		if i&1 == 1 {
			mantissa *= square
			exponent += squareExponent
		}
		square = float64(square * square)
		squareExponent <<= 1
		if square < 0.5 {
			square += square
			squareExponent--
		}
	}

	if y < 0 {
		return math.Ldexp(1/mantissa, -exponent)
	}

	return math.Ldexp(mantissa, exponent)
}

// isOddInteger reports whether x is an odd whole number, every float past 2⁵³ being even.
func isOddInteger(x float64) bool {
	if math.Abs(x) >= 1<<53 {
		return false
	}

	whole, fraction := math.Modf(x)

	return fraction == 0 && int64(whole)&1 == 1
}

// exp returns math.Exp with every product rounded before it is added: x less the whole multiples of
// ln 2 nearest it, split in two parts for precision, raised by exponentKernel.
func exp(x float64) float64 {
	const (
		overflow  = 7.09782712893383973096e+02
		underflow = -7.45133219101941108420e+02
		nearZero  = 1.0 / (1 << 28)
	)

	switch {
	case math.IsNaN(x):
		return x
	case x > overflow:
		return math.Inf(1)
	case x < underflow:
		return 0
	case -nearZero < x && x < nearZero:
		return 1 + x
	}

	var k int
	switch {
	case x < 0:
		k = int(float64(math.Log2E*x) - 0.5)
	case x > 0:
		k = int(float64(math.Log2E*x) + 0.5)
	}

	return exponentKernel(x-float64(float64(k)*ln2High), float64(k)*ln2Low, k)
}

// exponentKernel returns the exponential of high less low, within half of ln 2 of zero, times two to
// the power k.
func exponentKernel(high, low float64, k int) float64 {
	r := high - low
	t := r * r
	c := r - float64(t*polynomial(t, expCoefficients[:]))
	y := 1 - ((low - float64(r*c)/(2-c)) - high)

	return math.Ldexp(y, k)
}

// log returns math.Log with every product rounded before it is added: the fraction of x between the
// root of a half and the root of two, by the series of the hyperbolic arctangent, plus its power of
// two times ln 2 split in two parts.
func log(x float64) float64 {
	switch {
	case math.IsNaN(x) || math.IsInf(x, 1):
		return x
	case x < 0:
		return math.NaN()
	case x == 0:
		return math.Inf(-1)
	}

	fraction, power := math.Frexp(x)
	if fraction < math.Sqrt2/2 {
		fraction *= 2
		power--
	}
	f := fraction - 1
	k := float64(power)

	s := f / (2 + f)
	s2 := s * s
	s4 := s2 * s2
	odd := float64(s2 * polynomial(s4, logOddCoefficients[:]))
	even := float64(s4 * polynomial(s4, logEvenCoefficients[:]))
	halfSquare := float64(float64(0.5*f) * f)

	return float64(k*ln2High) - ((halfSquare - (float64(s*(halfSquare+(odd+even))) + float64(k*ln2Low))) - f)
}

// polynomial returns the value at x of the polynomial of the coefficients, highest power first.
func polynomial(x float64, coefficients []float64) float64 {
	var value float64
	for _, coefficient := range coefficients {
		value = float64(value*x) + coefficient
	}

	return value
}

const (
	ln2High = 6.93147180369123816490e-01
	ln2Low  = 1.90821492927058770002e-10
)

var (
	sinCoefficients = [...]float64{
		1.58962301576546568060e-10,
		-2.50507477628578072866e-8,
		2.75573136213857245213e-6,
		-1.98412698295895385996e-4,
		8.33333333332211858878e-3,
		-1.66666666666666307295e-1,
	}
	cosCoefficients = [...]float64{
		-1.13585365213876817300e-11,
		2.08757008419747316778e-9,
		-2.75573141792967388112e-7,
		2.48015872888517045348e-5,
		-1.38888888888730564116e-3,
		4.16666666666665929218e-2,
	}
	expCoefficients = [...]float64{
		4.13813679705723846039e-08,
		-1.65339022054652515390e-06,
		6.61375632143793436117e-05,
		-2.77777777770155933842e-03,
		1.66666666666666657415e-01,
	}
	logOddCoefficients = [...]float64{
		1.479819860511658591e-01,
		1.818357216161805012e-01,
		2.857142874366239149e-01,
		6.666666666666735130e-01,
	}
	logEvenCoefficients = [...]float64{
		1.531383769920937332e-01,
		2.222219843214978396e-01,
		3.999999999940941908e-01,
	}
	atanNumerator = [...]float64{
		-8.750608600031904122785e-01,
		-1.615753718733365076637e+01,
		-7.500855792314704667340e+01,
		-1.228866684490136173410e+02,
		-6.485021904942025371773e+01,
	}
	atanDenominator = [...]float64{
		1,
		+2.485846490142306297962e+01,
		+1.650270098316988542046e+02,
		+4.328810604912902668951e+02,
		+4.853903996359136964868e+02,
		+1.945506571482613964425e+02,
	}
	fourOverPi = [...]uint64{
		0x0000000000000001,
		0x45f306dc9c882a53,
		0xf84eafa3ea69bb81,
		0xb6c52b3278872083,
		0xfca2c757bd778ac3,
		0x6e48dc74849ba5c0,
		0x0c925dd413a32439,
		0xfc3bd63962534e7d,
		0xd1046bea5d768909,
		0xd338e04d68befc82,
		0x7323ac7306a673e9,
		0x3908bf177bf25076,
		0x3ff12fffbc0b301f,
		0xde5e2316b414da3e,
		0xda6cfd9e4f96136e,
		0x9e8c7ecd3cbfd45a,
		0xea4f758fd7cbe2f6,
		0x7a0e73ef14a525d4,
		0xd7f6bf623f1aba10,
		0xac06608df8f6d757,
	}
)
