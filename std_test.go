package geom

import (
	"fmt"
	"math"
	"runtime"
	"runtime/debug"
	"testing"

	"github.com/gravitton/assert"
)

func TestHypotPort(t *testing.T) {
	for _, p := range mathComponents {
		for _, q := range mathComponents {
			assertMath(t, hypot(p, q), math.Hypot(p, q), 0, fmt.Sprintf("(%v,%v): ", p, q))
		}
	}
}

func FuzzHypotPort(f *testing.F) {
	f.Add(71.0, 74.125)
	f.Add(-53.125, -74.125)
	f.Add(1e300, 1e-300)

	f.Fuzz(func(t *testing.T, p, q float64) {
		assertMath(t, hypot(p, q), math.Hypot(p, q), 0, fmt.Sprintf("(%v,%v): ", p, q))
	})
}

func TestSincosPort(t *testing.T) {
	for _, x := range mathComponents {
		s, c := sincos(x)
		sin, cos := math.Sincos(x)
		message := fmt.Sprintf("%v: ", x)

		assertMath(t, s, sin, spread(math.Sin, x), message)
		assertMath(t, c, cos, spread(math.Cos, x), message)
	}
}

func FuzzSincosPort(f *testing.F) {
	f.Add(0.75)
	f.Add(-2e9)
	f.Add(math.Pi / 2)
	f.Add(424.11500823462205)

	f.Fuzz(func(t *testing.T, x float64) {
		s, c := sincos(x)
		sin, cos := math.Sincos(x)
		message := fmt.Sprintf("%v: ", x)

		assertMath(t, s, sin, spread(math.Sin, x), message)
		assertMath(t, c, cos, spread(math.Cos, x), message)
	})
}

func TestSinPort(t *testing.T) {
	for _, x := range mathComponents {
		assertMath(t, sin(x), math.Sin(x), spread(math.Sin, x), fmt.Sprintf("%v: ", x))
	}
}

func TestCosPort(t *testing.T) {
	for _, x := range mathComponents {
		assertMath(t, cos(x), math.Cos(x), spread(math.Cos, x), fmt.Sprintf("%v: ", x))
	}
}

func TestAtan2Port(t *testing.T) {
	for _, x := range mathComponents {
		for _, y := range mathComponents {
			assertMath(t, atan2(y, x), math.Atan2(y, x), 0, fmt.Sprintf("(%v,%v): ", x, y))
		}
	}
}

func FuzzAtan2Port(f *testing.F) {
	f.Add(9.875, -6.0)
	f.Add(-12.0, -4.875)
	f.Add(2.0, math.Inf(-1))

	f.Fuzz(func(t *testing.T, y, x float64) {
		assertMath(t, atan2(y, x), math.Atan2(y, x), 0, fmt.Sprintf("(%v,%v): ", x, y))
	})
}

func TestAcosPort(t *testing.T) {
	for _, x := range append(lattice(-1.25, 1.25, 0.015625), mathComponents...) {
		assertMath(t, acos(x), math.Acos(x), spread(math.Acos, x), fmt.Sprintf("%v: ", x))
	}
}

func FuzzAcosPort(f *testing.F) {
	f.Add(0.5)
	f.Add(0.75)
	f.Add(-0.999)
	f.Add(0.9997094671201816)

	f.Fuzz(func(t *testing.T, x float64) {
		assertMath(t, acos(x), math.Acos(x), spread(math.Acos, x), fmt.Sprintf("%v: ", x))
	})
}

func TestPowPort(t *testing.T) {
	for _, x := range powBases {
		for _, y := range powExponents {
			assertPorted(t, pow(x, y), math.Pow(x, y), spread(func(x float64) float64 {
				return math.Pow(x, y)
			}, x), fmt.Sprintf("(%v,%v): ", x, y))
		}
	}
}

func FuzzPowPort(f *testing.F) {
	f.Add(1.25, 3.0)
	f.Add(0.8, -2.5)
	f.Add(-2.0, 7.0)

	f.Fuzz(func(t *testing.T, x, y float64) {
		assertPorted(t, pow(x, y), math.Pow(x, y), spread(func(x float64) float64 {
			return math.Pow(x, y)
		}, x), fmt.Sprintf("(%v,%v): ", x, y))
	})
}

func TestExpPort(t *testing.T) {
	for _, x := range append(lattice(-750, 750, 2.875), mathComponents...) {
		assertPorted(t, exp(x), mathExp(x), spread(mathExp, x), fmt.Sprintf("%v: ", x))
	}
}

func FuzzExpPort(f *testing.F) {
	f.Add(0.75)
	f.Add(-12.5)
	f.Add(709.5)
	f.Add(-745.0)

	f.Fuzz(func(t *testing.T, x float64) {
		assertPorted(t, exp(x), mathExp(x), spread(mathExp, x), fmt.Sprintf("%v: ", x))
	})
}

func TestLogPort(t *testing.T) {
	for _, x := range append(lattice(0, 40, 0.0625), mathComponents...) {
		assertPorted(t, log(x), math.Log(x), spread(math.Log, x), fmt.Sprintf("%v: ", x))
	}
}

func FuzzLogPort(f *testing.F) {
	f.Add(0.75)
	f.Add(1e-300)
	f.Add(1.0000001)

	f.Fuzz(func(t *testing.T, x float64) {
		assertPorted(t, log(x), math.Log(x), spread(math.Log, x), fmt.Sprintf("%v: ", x))
	})
}

// assertMath checks a value of the port against the math package: bit for bit where math fuses no
// product, and where it does within two last bits of the reference widened by the spread, what the
// reference moves between neighbouring arguments. A NaN takes any NaN.
func assertMath(t *testing.T, value, reference, spread float64, message string) {
	t.Helper()

	if math.IsNaN(reference) {
		assert.True(t, math.IsNaN(value), message)

		return
	}
	if value != reference && mathFuses() {
		ulp := math.Nextafter(math.Abs(reference), math.Inf(1)) - math.Abs(reference)
		assert.LessOrEqual(t, math.Abs(value-reference), 2*ulp+spread, message)

		return
	}

	assert.Equal(t, math.Float64bits(value), math.Float64bits(reference), message)
}

// assertPorted checks a value of a port whose reference runs in assembly on amd64 or arm64, so
// matches it on no architecture bit for bit: within two last bits of the reference widened by the
// spread. A NaN takes any NaN, an infinity only itself, and a zero for a zero only its sign.
func assertPorted(t *testing.T, value, reference, spread float64, message string) {
	t.Helper()

	if math.IsNaN(reference) {
		assert.True(t, math.IsNaN(value), message)

		return
	}
	if math.IsInf(reference, 0) || reference == 0 && value == 0 {
		assert.Equal(t, math.Float64bits(value), math.Float64bits(reference), message)

		return
	}

	ulp := math.Nextafter(math.Abs(reference), math.Inf(1)) - math.Abs(reference)
	assert.LessOrEqual(t, math.Abs(value-reference), 2*ulp+spread, message)
}

// mathFuses reports whether the math package fuses products into multiply-adds in this build:
// everywhere but on amd64 below v3, read from the settings the test binary was built with.
func mathFuses() bool {
	if runtime.GOARCH != "amd64" {
		return true
	}

	info, ok := debug.ReadBuildInfo()
	if !ok {
		return true
	}
	for _, setting := range info.Settings {
		if setting.Key == "GOAMD64" {
			return setting.Value >= "v3"
		}
	}

	return false
}

// spread returns how far the function moves from x to the floats beside it, the error a fused
// product may make in it, and zero where they give NaN.
// mathExp returns math.Exp, but where the assembly of amd64 rounds x/ln2 to 1024 and gives +Inf for
// a power still below the largest float64, twice the power of x less ln2, which doubles exactly.
func mathExp(x float64) float64 {
	if power := math.Exp(x); !math.IsInf(power, 1) || x > math.Log(math.MaxFloat64) {
		return power
	}

	return 2 * math.Exp(x-math.Ln2)
}

func spread(function func(float64) float64, x float64) float64 {
	var widest float64
	for _, beside := range []float64{math.Nextafter(x, math.Inf(-1)), math.Nextafter(x, math.Inf(1))} {
		if distance := math.Abs(function(beside) - function(x)); distance > widest {
			widest = distance
		}
	}

	return widest
}

// lattice returns the values from from up to to by step, each a whole number of steps from from.
func lattice(from, to, step float64) []float64 {
	values := make([]float64, int((to-from)/step)+1)
	for i := range values {
		values[i] = from + float64(i)*step
	}

	return values
}

var (
	// mathComponents are the arguments held against the math package: a lattice with a step that is
	// no whole number, the signed zeros, the angles on either side of where the reduction changes
	// method, the subnormal and the extreme floats, the infinities and NaN.
	mathComponents = append(
		lattice(-20, 20, 0.375),
		0, math.Copysign(0, -1),
		1e5, 5e8, math.Nextafter(1<<29, 0), 1<<29, -2e9, 1e9,
		math.SmallestNonzeroFloat64, 1e-300, -1e-300, 1e300, math.MaxFloat64, -math.MaxFloat64,
		math.Inf(1), math.Inf(-1), math.NaN(),
	)

	// powBases and powExponents are the arguments held against math.Pow: the signed zeros and ones,
	// a fraction and its inverse, a negative base for whole and broken powers, the halves Pow takes
	// a root for, powers that overflow and underflow, the infinities and NaN.
	powBases     = []float64{0, math.Copysign(0, -1), 1, -1, 0.8, 1.25, 1.2, 2, -2, -0.5, 10, 1e300, 1e-300, math.Inf(1), math.Inf(-1), math.NaN()}
	powExponents = []float64{0, 1, -1, 0.5, -0.5, 2, 3, -3, 2.5, -2.5, 0.75, 1.0 / 3, 7, 1e3, -1e3, 1 << 63, 1 << 70, math.Inf(1), math.Inf(-1), math.NaN()}
)
