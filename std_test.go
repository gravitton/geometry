package geom

import (
	"fmt"
	"math"
	"runtime"
	"runtime/debug"
	"testing"

	"github.com/gravitton/assert"
)

func TestHypot(t *testing.T) {
	for _, p := range mathComponents {
		for _, q := range mathComponents {
			assertMath(t, hypot(p, q), math.Hypot(p, q), 0, fmt.Sprintf("(%v,%v): ", p, q))
		}
	}
}

func FuzzHypot(f *testing.F) {
	f.Add(71.0, 74.125)
	f.Add(-53.125, -74.125)
	f.Add(1e300, 1e-300)

	f.Fuzz(func(t *testing.T, p, q float64) {
		assertMath(t, hypot(p, q), math.Hypot(p, q), 0, fmt.Sprintf("(%v,%v): ", p, q))
	})
}

func TestSincos(t *testing.T) {
	for _, x := range mathComponents {
		s, c := sincos(x)
		sin, cos := math.Sincos(x)
		message := fmt.Sprintf("%v: ", x)

		assertMath(t, s, sin, spread(math.Sin, x), message)
		assertMath(t, c, cos, spread(math.Cos, x), message)
	}
}

func FuzzSincos(f *testing.F) {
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

func TestSin(t *testing.T) {
	for _, x := range mathComponents {
		assertMath(t, sin(x), math.Sin(x), spread(math.Sin, x), fmt.Sprintf("%v: ", x))
	}
}

func TestCos(t *testing.T) {
	for _, x := range mathComponents {
		assertMath(t, cos(x), math.Cos(x), spread(math.Cos, x), fmt.Sprintf("%v: ", x))
	}
}

func TestAtan2(t *testing.T) {
	for _, x := range mathComponents {
		for _, y := range mathComponents {
			assertMath(t, atan2(y, x), math.Atan2(y, x), 0, fmt.Sprintf("(%v,%v): ", x, y))
		}
	}
}

func FuzzAtan2(f *testing.F) {
	f.Add(9.875, -6.0)
	f.Add(-12.0, -4.875)
	f.Add(2.0, math.Inf(-1))

	f.Fuzz(func(t *testing.T, y, x float64) {
		assertMath(t, atan2(y, x), math.Atan2(y, x), 0, fmt.Sprintf("(%v,%v): ", x, y))
	})
}

func TestAcos(t *testing.T) {
	for _, x := range append(lattice(-1.25, 1.25, 0.015625), mathComponents...) {
		assertMath(t, acos(x), math.Acos(x), spread(math.Acos, x), fmt.Sprintf("%v: ", x))
	}
}

func FuzzAcos(f *testing.F) {
	f.Add(0.5)
	f.Add(0.75)
	f.Add(-0.999)
	f.Add(0.9997094671201816)

	f.Fuzz(func(t *testing.T, x float64) {
		assertMath(t, acos(x), math.Acos(x), spread(math.Acos, x), fmt.Sprintf("%v: ", x))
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

// mathComponents are the arguments held against the math package: a lattice with a step that is no
// whole number, the signed zeros, the angles on either side of where the reduction changes method,
// the subnormal and the extreme floats, the infinities and NaN.
var mathComponents = append(
	lattice(-20, 20, 0.375),
	0, math.Copysign(0, -1),
	1e5, 5e8, math.Nextafter(1<<29, 0), 1<<29, -2e9, 1e9,
	math.SmallestNonzeroFloat64, 1e-300, -1e-300, 1e300, math.MaxFloat64, -math.MaxFloat64,
	math.Inf(1), math.Inf(-1), math.NaN(),
)
