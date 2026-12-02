package geom_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/gravitton/assert"
	. "github.com/gravitton/geometry"
	"github.com/gravitton/geometry/geomtest"
)

func TestIsInteger(t *testing.T) {
	t.Run("integer types", func(t *testing.T) {
		assert.True(t, IsInteger[int]())
		assert.True(t, IsInteger[int8]())
		assert.True(t, IsInteger[int16]())
		assert.True(t, IsInteger[int32]())
		assert.True(t, IsInteger[int64]())
	})
	t.Run("float types", func(t *testing.T) {
		assert.False(t, IsInteger[float32]())
		assert.False(t, IsInteger[float64]())
	})
	t.Run("defined types follow their underlying kind", func(t *testing.T) {
		assert.True(t, IsInteger[namedInt]())
		assert.True(t, IsInteger[namedInt8]())
		assert.False(t, IsInteger[namedFloat32]())
		assert.False(t, IsInteger[namedFloat64]())
	})
}

func TestCast(t *testing.T) {
	t.Run("int rounds half away from zero", func(t *testing.T) {
		assertCast[int](t, 1, 1)
		assertCast[int](t, 1.2, 1)
		assertCast[int](t, 1.6, 2)
		assertCast[int](t, -0.3, 0)
		assertCast[int](t, -0.51, -1)
	})
	t.Run("float keeps the fraction", func(t *testing.T) {
		assertCast[float64](t, 1.0, 1.0)
		assertCast[float64](t, 1.6, 1.6)
		assertCast[float64](t, -15.68, -15.68)
	})
	t.Run("defined types follow their underlying kind", func(t *testing.T) {
		assertCast[namedInt](t, 1.6, 2)
		assertCast[namedInt](t, -0.51, -1)
		assertCast[namedInt8](t, 1.2, 1)
		assertCast[namedFloat64](t, 1.6, 1.6)
		assertCast[namedFloat32](t, -15.5, -15.5)
	})
	t.Run("int panics on a non-finite value", func(t *testing.T) {
		for _, value := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
			assert.PanicsWith(t, func() {
				Cast[int](value)
			}, ErrNonFinite, fmt.Sprintf("%v: ", value))
			assert.PanicsWith(t, func() {
				Cast[namedInt8](value)
			}, ErrNonFinite, fmt.Sprintf("%v: ", value))
		}
	})
	t.Run("float keeps a non-finite value", func(t *testing.T) {
		assert.True(t, math.IsNaN(float64(Cast[float64](math.NaN()))))
		assert.True(t, math.IsInf(float64(Cast[float32](math.Inf(1))), 1))
		assert.True(t, math.IsInf(float64(Cast[namedFloat64](math.Inf(-1))), -1))
	})
}

func BenchmarkCast_Int(b *testing.B) {
	for b.Loop() {
		Cast[int](1.51)
	}
}

func BenchmarkCast_Float64(b *testing.B) {
	for b.Loop() {
		Cast[float64](1.51)
	}
}

func TestInt(t *testing.T) {
	t.Run("integer converts directly", func(t *testing.T) {
		assert.Equal(t, Int(3), 3)
		assert.Equal(t, Int(namedInt8(-2)), -2)
		assert.Equal(t, Int(int64(1<<53+1)), 1<<53+1)
	})
	t.Run("float rounds half away from zero", func(t *testing.T) {
		assert.Equal(t, Int(2.5), 3)
		assert.Equal(t, Int(-2.5), -3)
		assert.Equal(t, Int(float32(1.4)), 1)
	})
}

func TestString(t *testing.T) {
	t.Run("int has no decimal point", func(t *testing.T) {
		assertString(t, 3, "3")
		assertString(t, -2, "-2")
		assertString(t, 8, "8")
	})
	t.Run("float keeps two decimals", func(t *testing.T) {
		assertString(t, 29.59, "29.59")
		assertString(t, 1.001, "1.00")
		assertString(t, 1.009, "1.01")
		assertString(t, -1.011, "-1.01")
	})
	t.Run("the format follows T, not the value", func(t *testing.T) {
		// a whole float still prints with decimals
		assertString(t, 8.0, "8.00")
		assertString(t, 8.1, "8.10")
		assertString(t, 0.0000, "0.00")
		assertString(t, math.Copysign(0, -1), "0.00")
		assertString(t, -0.004, "0.00")
		assertString(t, float32(-0.004), "0.00")
		assertString(t, -0.005, "-0.01")
		assertString(t, float32(1), "1.00")
	})
	t.Run("defined types follow their underlying kind", func(t *testing.T) {
		assertString(t, namedInt(3), "3")
		assertString(t, namedInt8(-2), "-2")
		assertString(t, namedFloat64(29.59), "29.59")
		assertString(t, namedFloat32(1.00), "1.00")
	})
	t.Run("allocates the string alone", func(t *testing.T) {
		assertStringAllocation(t, func() string {
			return String(tenth)
		})
	})
}

func TestParse(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		v, err := Parse[int]("42")
		assert.NoError(t, err)
		geomtest.AssertNumber(t, v, 42)
	})
	t.Run("every integer width", func(t *testing.T) {
		v16, err := Parse[int16]("32000")
		assert.NoError(t, err)
		geomtest.AssertNumber(t, v16, int16(32000))

		v32, err := Parse[int32]("2147483647")
		assert.NoError(t, err)
		geomtest.AssertNumber(t, v32, int32(2147483647))

		v64, err := Parse[int64]("9223372036854775807")
		assert.NoError(t, err)
		geomtest.AssertNumber(t, v64, int64(9223372036854775807))
	})
	t.Run("float", func(t *testing.T) {
		v32, err := Parse[float32]("3.14")
		assert.NoError(t, err)
		geomtest.AssertNumber(t, v32, float32(3.14))

		v64, err := Parse[float64]("23.0")
		assert.NoError(t, err)
		geomtest.AssertNumber(t, v64, 23.0)
	})
	t.Run("defined types parse like their underlying type", func(t *testing.T) {
		direction, err := Parse[Direction]("3")
		assert.NoError(t, err)
		assert.Equal(t, direction, DirectionDownLeft)

		named, err := Parse[namedFloat32]("3.14")
		assert.NoError(t, err)
		geomtest.AssertNumber(t, named, namedFloat32(3.14))
	})
	t.Run("int rejects float strings", func(t *testing.T) {
		_, err := Parse[int]("3.14")
		assert.Error(t, err)
	})
	t.Run("the range is checked against T", func(t *testing.T) {
		_, err := Parse[int8]("200")
		assert.Error(t, err)

		_, err = Parse[namedInt8]("200")
		assert.Error(t, err)

		_, err = Parse[float32]("1e39")
		assert.Error(t, err)

		v, err := Parse[float64]("1e39")
		assert.NoError(t, err)
		geomtest.AssertNumber(t, v, 1e39)
	})
	t.Run("non-numeric input", func(t *testing.T) {
		_, err := Parse[int]("abc")
		assert.Error(t, err)

		_, err = Parse[float64]("abc")
		assert.Error(t, err)
	})
	t.Run("float32 rounds once, correctly", func(t *testing.T) {
		value, err := Parse[float32]("1.000000059604644775390625000001")

		assert.NoError(t, err)
		assert.Equal(t, value, float32(1.0000001))
	})
}

// assertCast asserts that Cast of the value into T gives the expected one, T named at the call.
func assertCast[T Number](t *testing.T, value float64, expected T) {
	t.Helper()

	geomtest.AssertNumber(t, Cast[T](value), expected)
}

// assertString asserts that String prints the value as expected.
func assertString[T Number](t *testing.T, value T, expected string) {
	t.Helper()

	assert.Equal(t, String(value), expected)
}

// Named types over the constraint's underlying types: the ~ in Number admits them,
// so every type-level predicate has to recognize them as their underlying kind.
type (
	namedInt     int
	namedInt8    int8
	namedFloat32 float32
	namedFloat64 float64
)
