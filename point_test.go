package geom_test

import (
	"cmp"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strconv"
	"testing"

	"github.com/gravitton/assert"
	. "github.com/gravitton/geometry"
	"github.com/gravitton/geometry/geomtest"
)

func TestPoint_Constructor(t *testing.T) {
	t.Run("from coordinates", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(10, 16), Point[int]{X: 10, Y: 16})
		geomtest.AssertPoint(t, Pt[float64](0.16, 204), Point[float64]{X: 0.16, Y: 204})
	})
	t.Run("zero", func(t *testing.T) {
		geomtest.AssertPoint(t, ZeroPoint[int](), Point[int]{})
		geomtest.AssertPoint(t, ZeroPoint[float64](), Point[float64]{})
	})
}

func TestParsePoint(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		point, err := ParsePoint[int]("(10,-16)")
		assert.NoError(t, err)
		geomtest.AssertPoint(t, point, Pt(10, -16))
	})
	t.Run("float", func(t *testing.T) {
		point, err := ParsePoint[float64]("(0.25,-1.50)")
		assert.NoError(t, err)
		geomtest.AssertPoint(t, point, Pt(0.25, -1.5))
	})
	t.Run("int rejects fractional values", func(t *testing.T) {
		_, err := ParsePoint[int]("(1.5,2)")
		assert.ErrorContains(t, err, "invalid x value")
	})
	t.Run("the parse error is wrapped", func(t *testing.T) {
		_, err := ParsePoint[int8]("(300,1)")
		assert.ErrorContains(t, err, "invalid x value")
		assert.ErrorIs(t, err, strconv.ErrRange)

		_, err = ParsePoint[int]("(1,b)")
		assert.ErrorContains(t, err, "invalid y value")
		assert.ErrorIs(t, err, strconv.ErrSyntax)
	})
	t.Run("malformed input", func(t *testing.T) {
		for _, s := range []string{"", "()", "(1)", "(1,2,3)", "1,2", "(1,2", "1,2)", "((1,2))", "⟨1,2⟩", "( 1,2)", "(1, 2)"} {
			_, err := ParsePoint[int](s)
			assert.Error(t, err, s)
		}
	})
	t.Run("reads back the string it printed", func(t *testing.T) {
		for _, point := range pointFixtures {
			parsed, err := ParsePoint[float64](point.String())
			assert.NoError(t, err)
			assert.Equal(t, parsed.String(), point.String())

			rounded, err := ParsePoint[int](point.Int().String())
			assert.NoError(t, err)
			assert.Equal(t, rounded.String(), point.Int().String())
		}
	})
}

func TestPoint_XY(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		x, y := Pt(10, 16).XY()
		geomtest.AssertNumber(t, x, 10)
		geomtest.AssertNumber(t, y, 16)
	})
	t.Run("float", func(t *testing.T) {
		x, y := Pt(0.6, -0.25).XY()
		geomtest.AssertNumber(t, x, 0.6)
		geomtest.AssertNumber(t, y, -0.25)
	})
}

func TestPoint_Add(t *testing.T) {
	t.Run("vector", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(1, 2).Add(Vec(3, -2)), Pt(4, 0))
		geomtest.AssertPoint(t, Pt(0.6, -0.25).Add(Vec(100.1, -0.1)), Pt(100.7, -0.35))
	})
	t.Run("coordinates", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(1, 2).AddXY(3, -2), Pt(4, 0))
		geomtest.AssertPoint(t, Pt(0.6, -0.25).AddXY(100.1, -0.1), Pt(100.7, -0.35))
	})
}

func TestPoint_Subtract(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		geomtest.AssertVector(t, Pt(1, 2).Subtract(Pt(3, -3)), Vec(-2, 5))
	})
	t.Run("float", func(t *testing.T) {
		geomtest.AssertVector(t, Pt(0.6, -0.25).Subtract(Pt(100.1, -0.1)), Vec(-99.5, -0.15))
	})
}

func TestPoint_Multiply(t *testing.T) {
	t.Run("uniform factor", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(1, 2).Multiply(3), Pt(3, 6))
		geomtest.AssertPoint(t, Pt(0.6, -0.25).Multiply(-1.5), Pt(-0.9, 0.375))
	})
	t.Run("per-axis factor", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(1, 2).MultiplyXY(3, 4), Pt(3, 8))
		geomtest.AssertPoint(t, Pt(0.6, -0.25).MultiplyXY(-1.5, 2), Pt(-0.9, -0.5))
	})
}

func TestPoint_Divide(t *testing.T) {
	t.Run("uniform factor", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(5, 10).Divide(2), Pt(3, 5)) // int: 2.5 rounds to 3
		geomtest.AssertPoint(t, Pt(0.6, -0.25).Divide(-2), Pt(-0.3, 0.125))
	})
	t.Run("per-axis factor", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(5, 10).DivideXY(3, 2), Pt(2, 5)) // int: 1.66 rounds to 2
		geomtest.AssertPoint(t, Pt(0.6, -0.25).DivideXY(-4, 0.5), Pt(-0.15, -0.5))
	})
	t.Run("zero factor panics", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			Pt(5, 10).Divide(0)
		}, ErrDivisionByZero)
		assert.PanicsWith(t, func() {
			Pt(0.6, -0.25).DivideXY(2, 0)
		}, ErrDivisionByZero)
	})
}

func TestPoint_Abs(t *testing.T) {
	t.Run("negative coordinates", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(-3, -4).Abs(), Pt(3, 4))
		geomtest.AssertPoint(t, Pt(-1.5, 2.5).Abs(), Pt(1.5, 2.5))
	})
	t.Run("non-negative coordinates unchanged", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(3, 4).Abs(), Pt(3, 4))
		geomtest.AssertPoint(t, Pt(0, 0).Abs(), Pt(0, 0))
	})
}

func TestPoint_Round(t *testing.T) {
	t.Run("float", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(1.4, 2.5).Round(), Pt(1.0, 3.0))
		geomtest.AssertPoint(t, Pt(-1.5, -2.4).Round(), Pt(-2.0, -2.0))
	})
	t.Run("int is a no-op", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(3, 4).Round(), Pt(3, 4))
	})
}

func TestPoint_Floor(t *testing.T) {
	t.Run("float", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(1.9, 2.1).Floor(), Pt(1.0, 2.0))
		geomtest.AssertPoint(t, Pt(-1.1, -2.9).Floor(), Pt(-2.0, -3.0))
	})
	t.Run("int is a no-op", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(3, 4).Floor(), Pt(3, 4))
	})
}

func TestPoint_Ceil(t *testing.T) {
	t.Run("float", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(1.1, 2.9).Ceil(), Pt(2.0, 3.0))
		geomtest.AssertPoint(t, Pt(-1.9, -2.1).Ceil(), Pt(-1.0, -2.0))
	})
	t.Run("int is a no-op", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(3, 4).Ceil(), Pt(3, 4))
	})
}

func TestPoint_Snap(t *testing.T) {
	t.Run("float", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(7.4, -3.6).Snap(2.5), Pt(7.5, -2.5))
	})
	t.Run("int", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(37, -20).Snap(16), Pt(32, -16))
	})
	t.Run("a tie rounds toward positive infinity", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(8, -8).Snap(16), Pt(16, 0))
	})
	t.Run("a zero step leaves the point", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(7.4, -3.6).Snap(0), Pt(7.4, -3.6))
	})
	t.Run("agrees with the number", func(t *testing.T) {
		for _, p := range pointFixtures {
			geomtest.AssertPoint(t, p.Snap(0.75), Pt(Snap(p.X, 0.75), Snap(p.Y, 0.75)))
		}
	})
}

func TestPoint_SnapXY(t *testing.T) {
	t.Run("a step per axis", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(37, 37).SnapXY(16, 10), Pt(32, 40))
	})
	t.Run("a zero step leaves its axis", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(7.4, 7.4).SnapXY(2.5, 0), Pt(7.5, 7.4))
		geomtest.AssertPoint(t, Pt(7.4, 7.4).SnapXY(0, 2.5), Pt(7.4, 7.5))
	})
	t.Run("equal steps are Snap", func(t *testing.T) {
		for _, p := range pointFixtures {
			geomtest.AssertPoint(t, p.SnapXY(0.75, 0.75), p.Snap(0.75))
		}
	})
}

func TestPoint_Lerp(t *testing.T) {
	t.Run("between points", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(1, 2).Lerp(Pt(3, -3), 0.3), Pt(2, 1))
		geomtest.AssertPoint(t, Pt(0.6, -0.25).Lerp(Pt(100.1, -0.1), 0.1), Pt(10.55, -0.235))
	})
	t.Run("endpoints", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(1, 2).Lerp(Pt(3, -3), 0), Pt(1, 2))
		geomtest.AssertPoint(t, Pt(1, 2).Lerp(Pt(3, -3), 1), Pt(3, -3))
	})
	t.Run("returns the ends for a t of zero and one, to the bit", func(t *testing.T) {
		assert.Equal(t, Pt(0.1, 0.7).Lerp(Pt(0.3, 1e-17), 0), Pt(0.1, 0.7))
		assert.Equal(t, Pt(0.1, 0.7).Lerp(Pt(0.3, 1e-17), 1), Pt(0.3, 1e-17))
	})
	t.Run("extrapolates outside the unit range", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(0.0, 0.0).Lerp(Pt(2.0, 2.0), 2), Pt(4.0, 4.0))
		geomtest.AssertPoint(t, Pt(0.0, 0.0).Lerp(Pt(2.0, 2.0), -1), Pt(-2.0, -2.0))
	})
}

func TestPoint_Midpoint(t *testing.T) {
	t.Run("int rounds the half away from zero", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(1, 2).Midpoint(Pt(3, -3)), Pt(2, -1))
	})
	t.Run("float", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(0.6, -0.25).Midpoint(Pt(100.1, -0.1)), Pt(50.35, -0.175))
	})
}

func TestPoint_Transform(t *testing.T) {
	t.Run("float64 matrix", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(1, 2).Transform(Mat(1.1, 2.3, 3.3, 4.4, 5.5, 6.6)), Pt(9, 22))
		geomtest.AssertPoint(t, Pt(0.6, -0.25).Transform(Mat(1.1, 2.3, 3.3, 4.4, 5.5, 6.6)), Pt(3.385, 7.865))
	})
	t.Run("rounds each product, the same bits on every architecture", func(t *testing.T) {
		assert.Equal(t, Pt(5.1, 2.3).Transform(Mat(tenth, 0.7, 0.7, 0.0, 1.0, 0.0)).X, 2.8200000000000003)
	})
	t.Run("float32 matrix", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(1, 2).Transform(Mat[float32](1, 2, 3, 4, 5, 6)), Pt(8, 20))
		geomtest.AssertPoint(t, Pt(0.6, -0.25).Transform(Mat[float32](1, 2, 3, 4, 5, 6)), Pt(3.1, 7.15))
	})
	t.Run("integer matrix converted to float", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(1, 2).Transform(Mat(1, 2, 3, 4, 5, 6).Float()), Pt(8, 20))
		geomtest.AssertPoint(t, Pt(0.6, -0.25).Transform(Mat(1, 2, 3, 4, 5, 6).Float()), Pt(3.1, 7.15))
	})
}

func TestPoint_RotateAround(t *testing.T) {
	t.Run("quarter turn about a pivot", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(3, 1).RotateAround(Pt(1, 1), Pi/2), Pt(1, 3))
		geomtest.AssertPoint(t, Pt(3, 1).RotateAround(Pt(1, 1), -Pi/2), Pt(1, -1))
	})
	t.Run("half turn mirrors through the pivot", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(3.0, 4.0).RotateAround(Pt(1.0, 1.0), Pi), Pt(-1.0, -2.0))
	})
	t.Run("the offset from the pivot is taken in float64", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt[int8](127, 0).RotateAround(Pt[int8](-1, 0), -Pi/2), Pt[int8](-1, -128))
	})
	t.Run("about itself is identity", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(3.0, 4.0).RotateAround(Pt(3.0, 4.0), 0.7), Pt(3.0, 4.0))
	})
	t.Run("returns the point for a zero angle, to the bit", func(t *testing.T) {
		assert.Equal(t, Pt(1e-17, 0.1).RotateAround(Pt(1.0, 0.3), 0), Pt(1e-17, 0.1))
	})
	t.Run("about the origin matches Vector.Rotate", func(t *testing.T) {
		for _, p := range pointFixtures {
			geomtest.AssertPoint(t, p.RotateAround(ZeroPoint[float64](), 0.7), p.Vector().Rotate(0.7).Point(), fmt.Sprintf("%s: ", p))
		}
	})
	t.Run("keeps the distance to the pivot", func(t *testing.T) {
		pivot := Pt(-2.5, 1.25)
		for _, p := range pointFixtures {
			geomtest.AssertNumber(t, p.RotateAround(pivot, 2.1).DistanceTo(pivot), p.DistanceTo(pivot), fmt.Sprintf("%s: ", p))
		}
	})
}

func TestPoint_MoveToward(t *testing.T) {
	t.Run("moves by the step along the line", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(1.0, 2.0).MoveToward(Pt(4.0, 6.0), 2.5), Pt(2.5, 4.0))
		geomtest.AssertPoint(t, Pt(1, 2).MoveToward(Pt(7, 10), 5), Pt(4, 6))
	})
	t.Run("a step reaching the target gives the target itself", func(t *testing.T) {
		assert.Equal(t, Pt(tenth, 0.7).MoveToward(Pt(3.3, 0.3), 100), Pt(3.3, 0.3))
		assert.Equal(t, Pt(1.0, 2.0).MoveToward(Pt(4.0, 6.0), 5), Pt(4.0, 6.0))
	})
	t.Run("a step of zero stays", func(t *testing.T) {
		assert.Equal(t, Pt(tenth, 0.7).MoveToward(Pt(3.3, 0.3), 0), Pt(tenth, 0.7))
	})
	t.Run("a negative step moves away and is not clamped", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(1.0, 2.0).MoveToward(Pt(4.0, 6.0), -5), Pt(-2.0, -2.0))
	})
	t.Run("a point at the target stays for any step", func(t *testing.T) {
		assert.Equal(t, Pt(1.0, 2.0).MoveToward(Pt(1.0, 2.0), 3), Pt(1.0, 2.0))
		assert.Equal(t, Pt(1.0, 2.0).MoveToward(Pt(1.0, 2.0), -3), Pt(1.0, 2.0))
	})
	t.Run("int rounds, and a step below half a unit does not move", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(0, 0).MoveToward(Pt(10, 10), 2), Pt(1, 1))
		geomtest.AssertPoint(t, Pt(0, 0).MoveToward(Pt(10, 0), 0.4), Pt(0, 0))
	})
	t.Run("the offset is taken in float64", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt[int8](-100, 0).MoveToward(Pt[int8](100, 0), 50), Pt[int8](-50, 0))
	})
	t.Run("never passes the target and arrives in steps over the fixtures", func(t *testing.T) {
		for _, from := range pointFixtures {
			for _, to := range pointFixtures {
				distance := from.DistanceTo(to)
				moved := from.MoveToward(to, distance/4)

				geomtest.AssertNumber(t, moved.DistanceTo(to), distance*3/4, fmt.Sprintf("%s → %s: ", from, to))
				geomtest.AssertNumber(t, from.DistanceTo(moved), distance/4, fmt.Sprintf("%s → %s: ", from, to))
				assert.Equal(t, moved.MoveToward(to, distance), to, fmt.Sprintf("%s → %s: ", from, to))
			}
		}
	})
}

func TestPoint_AngleTo(t *testing.T) {
	t.Run("cardinal directions", func(t *testing.T) {
		geomtest.AssertNumber(t, Pt(0, 0).AngleTo(Pt(1, 0)), ToRadians(0))
		geomtest.AssertNumber(t, Pt(0, 0).AngleTo(Pt(0, 1)), ToRadians(90))
		geomtest.AssertNumber(t, Pt(0, 0).AngleTo(Pt(-1, 0)), ToRadians(180))
		geomtest.AssertNumber(t, Pt(0, 0).AngleTo(Pt(0, -1)), ToRadians(-90))
	})
	t.Run("diagonals", func(t *testing.T) {
		geomtest.AssertNumber(t, Pt(0, 0).AngleTo(Pt(1, 1)), ToRadians(45))
		geomtest.AssertNumber(t, Pt(0, 0).AngleTo(Pt(-1, 1)), ToRadians(135))
		geomtest.AssertNumber(t, Pt(0, 0).AngleTo(Pt(-1, -1)), ToRadians(-135))
		geomtest.AssertNumber(t, Pt(0, 0).AngleTo(Pt(1, -1)), ToRadians(-45))
	})
	t.Run("off the origin", func(t *testing.T) {
		geomtest.AssertNumber(t, Pt(2, 2).AngleTo(Pt(3, 2)), ToRadians(0))
		geomtest.AssertNumber(t, Pt(0.6, -0.25).AngleTo(Pt(0.7, -0.35)), ToRadians(-45))
	})
	t.Run("a narrow integer difference wider than its range", func(t *testing.T) {
		geomtest.AssertNumber(t, Pt[int8](-100, 0).AngleTo(Pt[int8](100, 0)), 0.0)
	})
}

func TestPoint_DistanceTo(t *testing.T) {
	t.Run("float", func(t *testing.T) {
		for _, test := range distanceFixtures {
			t.Run(test.name, func(t *testing.T) {
				geomtest.AssertNumber(t, test.a.DistanceTo(test.b), test.euclidean)
			})
		}
	})
	t.Run("int", func(t *testing.T) {
		geomtest.AssertNumber(t, Pt(1, 2).DistanceTo(Pt(2, 3)), Sqrt2)
	})
	t.Run("a narrow integer difference wider than its range", func(t *testing.T) {
		geomtest.AssertNumber(t, Pt[int8](-100, 0).DistanceTo(Pt[int8](100, 0)), 200.0)
	})
}

func TestPoint_DistanceSquaredTo(t *testing.T) {
	t.Run("float", func(t *testing.T) {
		for _, test := range distanceFixtures {
			t.Run(test.name, func(t *testing.T) {
				geomtest.AssertNumber(t, test.a.DistanceSquaredTo(test.b), test.squared)
			})
		}
	})
	t.Run("int", func(t *testing.T) {
		geomtest.AssertNumber(t, Pt(1, 2).DistanceSquaredTo(Pt(2, 3)), 2)
	})
	t.Run("float32 far from the origin squares the difference unrounded, as DistanceTo does", func(t *testing.T) {
		a, b := Pt[float32](1<<24, 0), Pt[float32](-1, 0)

		assert.Equal(t, a.DistanceSquaredTo(b), float32(a.DistanceTo(b)*a.DistanceTo(b)))
	})
}

func TestPoint_ManhattanDistanceTo(t *testing.T) {
	t.Run("float", func(t *testing.T) {
		for _, test := range distanceFixtures {
			t.Run(test.name, func(t *testing.T) {
				geomtest.AssertNumber(t, test.a.ManhattanDistanceTo(test.b), test.manhattan)
			})
		}
	})
	t.Run("int", func(t *testing.T) {
		geomtest.AssertNumber(t, Pt(1, 2).ManhattanDistanceTo(Pt(2, 3)), 2)
	})
}

func TestPoint_ChebyshevDistanceTo(t *testing.T) {
	t.Run("float", func(t *testing.T) {
		for _, test := range distanceFixtures {
			t.Run(test.name, func(t *testing.T) {
				geomtest.AssertNumber(t, test.a.ChebyshevDistanceTo(test.b), test.chebyshev)
			})
		}
	})
	t.Run("int", func(t *testing.T) {
		geomtest.AssertNumber(t, Pt(1, 2).ChebyshevDistanceTo(Pt(2, 3)), 1)
	})
}

func TestPoint_OctileDistanceTo(t *testing.T) {
	t.Run("float", func(t *testing.T) {
		for _, test := range distanceFixtures {
			t.Run(test.name, func(t *testing.T) {
				geomtest.AssertNumber(t, test.a.OctileDistanceTo(test.b), test.octile)
			})
		}
	})
	t.Run("int", func(t *testing.T) {
		geomtest.AssertNumber(t, Pt(1, 2).OctileDistanceTo(Pt(2, 3)), Sqrt2)
	})
}

func TestPoint_Between(t *testing.T) {
	t.Run("inside and on the boundary", func(t *testing.T) {
		assert.True(t, Pt(1, 1).Between(Pt(0, 0), Pt(2, 2)))
		assert.True(t, Pt(0, 2).Between(Pt(0, 0), Pt(2, 2)))
		assert.True(t, Pt(2, 0).Between(Pt(0, 0), Pt(2, 2)))
	})
	t.Run("outside on either axis", func(t *testing.T) {
		assert.False(t, Pt(3, 1).Between(Pt(0, 0), Pt(2, 2)))
		assert.False(t, Pt(1, -1).Between(Pt(0, 0), Pt(2, 2)))
	})
	t.Run("corners out of order contain nothing", func(t *testing.T) {
		assert.False(t, Pt(1, 1).Between(Pt(2, 2), Pt(0, 0)))
	})
	t.Run("float is tolerant", func(t *testing.T) {
		assert.True(t, Pt(2.0+Delta/2, 1.0).Between(Pt(0.0, 0.0), Pt(2.0, 2.0)))
		assert.False(t, Pt(2.0+2*Delta, 1.0).Between(Pt(0.0, 0.0), Pt(2.0, 2.0)))
	})
	t.Run("matches Rectangle.Contains before a turn, and never rejects a contained point after one", func(t *testing.T) {
		for _, r := range rectFixtures {
			for _, p := range pointFixtures {
				bounds := r.Bounds()
				if r.IsAligned() {
					assert.Equal(t, p.Between(bounds.Min, bounds.Max), r.Contains(p), fmt.Sprintf("%s in %s: ", p, r))
				} else if r.Contains(p) {
					assert.True(t, p.Between(bounds.Min, bounds.Max), fmt.Sprintf("%s in %s: ", p, r))
				}
			}
		}
	})
	t.Run("the tolerance widens to two ulps of T far from the origin", func(t *testing.T) {
		far32, far64 := float32(1<<20), float64(1<<40)

		assert.True(t, Pt(far32+0.25, 0).Between(Pt[float32](0, 0), Pt(far32, 1)))
		assert.False(t, Pt(far32+0.375, 0).Between(Pt[float32](0, 0), Pt(far32, 1)))
		assert.True(t, Pt(far64+0x1p-11, 0).Between(Pt(0.0, 0.0), Pt(far64, 1)))
		assert.False(t, Pt(far64+3*0x1p-12, 0).Between(Pt(0.0, 0.0), Pt(far64, 1)))
	})
	t.Run("and is Epsilon near it", func(t *testing.T) {
		assert.True(t, Pt[float32](100.00009, 0).Between(Pt[float32](0, 0), Pt[float32](100, 1)))
		assert.False(t, Pt[float32](100.00012, 0).Between(Pt[float32](0, 0), Pt[float32](100, 1)))
	})
	t.Run("int stays exact at any magnitude", func(t *testing.T) {
		assert.False(t, Pt(1_000_000_000_001, 0).Between(Pt(0, 0), Pt(1_000_000_000_000, 1)))
	})
	t.Run("an infinite coordinate lies within nothing", func(t *testing.T) {
		assert.False(t, Pt(math.Inf(1), 0.0).Between(Pt(0.0, 0.0), Pt(math.Inf(1), 1.0)))
	})
}

func TestPoint_Equal(t *testing.T) {
	t.Run("same point", func(t *testing.T) {
		assert.True(t, Pt(1, 2).Equal(Pt(1, 2)))
		assert.True(t, Pt(0.6, -0.25).Equal(Pt(0.6, -0.25)))
	})
	t.Run("different point", func(t *testing.T) {
		assert.False(t, Pt(1, 2).Equal(Pt(3, -3)))
		assert.False(t, Pt(0.6, -0.25).Equal(Pt(100.1, -0.1)))
	})
	t.Run("within delta", func(t *testing.T) {
		assert.True(t, Pt(0.6, -0.25).Equal(Pt(0.6, -0.250001)))
	})
}

func TestPoint_Compare(t *testing.T) {
	t.Run("orders by x first", func(t *testing.T) {
		assert.Equal(t, Pt(1, 9).Compare(Pt(2, 0)), -1)
		assert.Equal(t, Pt(2, 0).Compare(Pt(1, 9)), 1)
	})
	t.Run("falls back to y", func(t *testing.T) {
		assert.Equal(t, Pt(1, 1).Compare(Pt(1, 2)), -1)
		assert.Equal(t, Pt(1, 2).Compare(Pt(1, 1)), 1)
	})
	t.Run("equal", func(t *testing.T) {
		assert.Equal(t, Pt(1, 2).Compare(Pt(1, 2)), 0)
		assert.Equal(t, Pt(0.6, -0.25).Compare(Pt(0.6, -0.25)), 0)
	})
	t.Run("negative coordinates", func(t *testing.T) {
		assert.Equal(t, Pt(-2, 0).Compare(Pt(-1, 0)), -1)
		assert.Equal(t, Pt(0, -2).Compare(Pt(0, -1)), -1)
	})
	t.Run("antisymmetric and transitive", func(t *testing.T) {
		points := []Point[int]{Pt(0, 0), Pt(0, 1), Pt(1, -1), Pt(1, 0), Pt(-1, 5)}
		for _, a := range points {
			for _, b := range points {
				assert.Equal(t, a.Compare(b), -b.Compare(a))

				for _, c := range points {
					if a.Compare(b) < 0 && b.Compare(c) < 0 {
						assert.Less(t, a.Compare(c), 0)
					}
				}
			}
		}
	})
	t.Run("sorts", func(t *testing.T) {
		points := []Point[int]{Pt(1, 2), Pt(-1, 0), Pt(1, -3), Pt(0, 7)}
		slices.SortFunc(points, Point[int].Compare)

		assert.Equal(t, points, []Point[int]{Pt(-1, 0), Pt(0, 7), Pt(1, -3), Pt(1, 2)})

		index, found := slices.BinarySearchFunc(points, Pt(1, -3), Point[int].Compare)
		assert.True(t, found)
		assert.Equal(t, index, 2)
	})
	t.Run("exact, unlike Equal", func(t *testing.T) {
		// within Delta, so Equal reports true while Compare still orders them
		a, b := Pt(0.0, 0.0), Pt(0.0, Delta/2)

		geomtest.AssertPoint(t, a, b)
		assert.Equal(t, a.Compare(b), -1)
	})
	t.Run("agrees with cmp.Compare at NaN, infinities and zeros", func(t *testing.T) {
		values := []float64{math.NaN(), math.Inf(-1), -1, math.Copysign(0, -1), 0, 1, math.Inf(1)}
		for _, ax := range values {
			for _, ay := range values {
				for _, bx := range values {
					for _, by := range values {
						a, b := Pt(ax, ay), Pt(bx, by)

						assert.Equal(t, a.Compare(b), compareReference(a, b), fmt.Sprintf("%s, %s: ", a, b))
					}
				}
			}
		}
	})
}

func FuzzPoint_Compare(f *testing.F) {
	f.Add(0.0, 0.0, 0.0, 0.0)
	f.Add(1.0, math.NaN(), 1.0, 2.0)
	f.Add(math.NaN(), 0.0, math.Inf(-1), 0.0)

	f.Fuzz(func(t *testing.T, ax, ay, bx, by float64) {
		a, b := Pt(ax, ay), Pt(bx, by)
		c, d := Pt(int(ax), int(ay)), Pt(int(bx), int(by))

		assert.Equal(t, a.Compare(b), compareReference(a, b), fmt.Sprintf("%s, %s: ", a, b))
		assert.Equal(t, c.Compare(d), compareReference(c, d), fmt.Sprintf("%s, %s: ", c, d))
	})
}

func TestPoint_IsZero(t *testing.T) {
	t.Run("zero point", func(t *testing.T) {
		assert.True(t, Pt(0, 0).IsZero())
		assert.True(t, ZeroPoint[int]().IsZero())

		assert.True(t, Pt(0.0, 0.0).IsZero())
		assert.True(t, ZeroPoint[float64]().IsZero())
	})
	t.Run("negative zero", func(t *testing.T) {
		// an integer -0 is the same value as 0; a float one carries a sign bit
		assert.True(t, Pt(-0, 0).IsZero())
		assert.True(t, Pt(-0, -0).IsZero())

		assert.True(t, Pt(negativeZero, 0.0).IsZero())
		assert.True(t, Pt(negativeZero, negativeZero).IsZero())
	})
	t.Run("non-zero point", func(t *testing.T) {
		assert.False(t, Pt(1, 2).IsZero())
		assert.False(t, Pt(0.6, -0.25).IsZero())
	})
	t.Run("within delta", func(t *testing.T) {
		assert.True(t, Pt(0.0, 0.000001).IsZero())
	})
}

func TestPoint_IsFinite(t *testing.T) {
	t.Run("a point of numbers", func(t *testing.T) {
		assert.True(t, Pt(1.5, -2.0).IsFinite())
		assert.True(t, Pt(math.MaxFloat64, -math.MaxFloat64).IsFinite())
	})
	t.Run("a NaN coordinate", func(t *testing.T) {
		assert.False(t, Pt(math.NaN(), 0).IsFinite())
		assert.False(t, Pt(0, math.NaN()).IsFinite())
	})
	t.Run("an infinite coordinate", func(t *testing.T) {
		assert.False(t, Pt(math.Inf(1), 0).IsFinite())
		assert.False(t, Pt(0, math.Inf(-1)).IsFinite())
	})
	t.Run("float32", func(t *testing.T) {
		assert.True(t, Pt[float32](math.MaxFloat32, -math.MaxFloat32).IsFinite())
		assert.False(t, Pt(float32(math.NaN()), 0).IsFinite())
		assert.False(t, Pt(0, float32(math.Inf(-1))).IsFinite())
	})
	t.Run("a point of integers always is", func(t *testing.T) {
		assert.True(t, Pt(math.MaxInt, math.MinInt).IsFinite())
	})
}

func TestPoint_Vector(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		geomtest.AssertVector(t, Pt(1, 2).Vector(), Vec(1, 2))
	})
	t.Run("float", func(t *testing.T) {
		geomtest.AssertVector(t, Pt(0.6, -0.25).Vector(), Vec(0.6, -0.25))
	})
}

func TestPoint_Cast(t *testing.T) {
	t.Run("float rounds half away from zero", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(0.6, -0.25).Cast[int](), Pt(1, 0))
		geomtest.AssertPoint(t, Pt(-1.5, 2.5).Cast[int](), Pt(-2, 3))
	})
	t.Run("a narrow type the other conversions cannot name", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(1.5, -2.5).Cast[int8](), Pt[int8](2, -3))
		geomtest.AssertPoint(t, Pt[int8](1, 2).Cast[float32](), Pt[float32](1, 2))
	})
	t.Run("matches Int and Float over the fixtures", func(t *testing.T) {
		for _, p := range pointFixtures {
			geomtest.AssertPoint(t, p.Cast[int](), p.Int(), p.String())
			geomtest.AssertPoint(t, p.Cast[float64](), p.Float(), p.String())
		}
	})
}

func TestPoint_Int(t *testing.T) {
	t.Run("int is a no-op", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(1, 2).Int(), Pt(1, 2))
	})
	t.Run("float rounds", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(0.6, -0.25).Int(), Pt(1, 0))
		geomtest.AssertPoint(t, Pt(-1.5, 2.5).Int(), Pt(-2, 3))
	})
	t.Run("wide integer stays exact", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt[int64](1<<53+1, -(1<<53+1)).Int(), Pt(1<<53+1, -(1<<53+1)))
	})
}

func TestPoint_Float(t *testing.T) {
	t.Run("int widens", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(1, 2).Float(), Pt(1.0, 2.0))
	})
	t.Run("float is a no-op", func(t *testing.T) {
		geomtest.AssertPoint(t, Pt(0.6, -0.25).Float(), Pt(0.6, -0.25))
	})
}

func TestPoint_String(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		assert.Equal(t, Pt(10, 16).String(), "(10,16)")
		assert.Equal(t, Pt(-4, 0).String(), "(-4,0)")
	})
	t.Run("float", func(t *testing.T) {
		assert.Equal(t, Pt(100, -34.0000115).String(), "(100.00,-34.00)")
		assert.Equal(t, Pt(1.5, -0.25).String(), "(1.50,-0.25)")
	})
	t.Run("negative zero", func(t *testing.T) {
		assert.Equal(t, Pt(-0, 0).String(), "(0,0)")
		assert.Equal(t, Pt(negativeZero, 0.0).String(), "(0.00,0.00)")
	})
	t.Run("allocates the string alone", func(t *testing.T) {
		assertStringAllocation(t, Pt(100, -34.0000115).String)
	})
}

func TestPoint_JSON(t *testing.T) {
	t.Run("int wire format", func(t *testing.T) {
		assert.JSON(t, Pt(10, 16), `{"x":10,"y":16}`)

		var p Point[int]
		assert.NoError(t, json.Unmarshal([]byte(`{"x":10,"y":16}`), &p))
		geomtest.AssertPoint(t, p, Pt(10, 16))
	})
	t.Run("float wire format", func(t *testing.T) {
		assert.JSON(t, Pt(100, -34.0000115), `{"x":100.0,"y":-34.0000115}`)

		var p Point[float64]
		assert.NoError(t, json.Unmarshal([]byte(`{"x":100.0,"y":-34.0000115}`), &p))
		geomtest.AssertPoint(t, p, Pt(100.0, -34.0000115))
	})
	t.Run("round-trip", func(t *testing.T) {
		for _, point := range pointFixtures {
			data, err := json.Marshal(point)
			assert.NoError(t, err)

			var decoded Point[float64]
			assert.NoError(t, json.Unmarshal(data, &decoded))
			assert.Equal(t, decoded, point)
		}
	})
}

func TestPoint_Properties(t *testing.T) {
	t.Run("finite until multiplied by an infinity", func(t *testing.T) {
		for _, p := range pointFixtures {
			assert.True(t, p.IsFinite(), fmt.Sprintf("%s: ", p))
			assert.False(t, p.Multiply(math.Inf(1)).IsFinite(), fmt.Sprintf("%s: ", p))
		}
	})
	t.Run("add and subtract are inverse", func(t *testing.T) {
		for _, a := range pointFixtures {
			for _, b := range pointFixtures {
				geomtest.AssertPoint(t, a.Add(b.Subtract(a)), b, fmt.Sprintf("%s → %s: ", a, b))
			}
		}
	})
	t.Run("midpoint is lerp at one half", func(t *testing.T) {
		for _, a := range pointFixtures {
			for _, b := range pointFixtures {
				geomtest.AssertPoint(t, a.Midpoint(b), a.Lerp(b, 0.5), fmt.Sprintf("%s → %s: ", a, b))
			}
		}
	})
	t.Run("distance squared is the squared distance", func(t *testing.T) {
		for _, a := range pointFixtures {
			for _, b := range pointFixtures {
				distance := a.DistanceTo(b)
				geomtest.AssertNumber(t, distance*distance, a.DistanceSquaredTo(b), fmt.Sprintf("%s → %s: ", a, b))
			}
		}
	})
	t.Run("chebyshev ≤ euclidean ≤ octile ≤ manhattan", func(t *testing.T) {
		for _, a := range pointFixtures {
			for _, b := range pointFixtures {
				chebyshev, euclidean := a.ChebyshevDistanceTo(b), a.DistanceTo(b)
				octile, manhattan := a.OctileDistanceTo(b), a.ManhattanDistanceTo(b)

				assert.LessOrEqual(t, chebyshev, euclidean+Delta, fmt.Sprintf("%s → %s: chebyshev ≤ euclidean: ", a, b))
				assert.LessOrEqual(t, euclidean, octile+Delta, fmt.Sprintf("%s → %s: euclidean ≤ octile: ", a, b))
				assert.LessOrEqual(t, octile, manhattan+Delta, fmt.Sprintf("%s → %s: octile ≤ manhattan: ", a, b))
			}
		}
	})
	t.Run("opposite angles differ by pi", func(t *testing.T) {
		for _, a := range pointFixtures {
			for _, b := range pointFixtures {
				if a.Equal(b) {
					continue
				}

				geomtest.AssertNumber(t, Abs(a.AngleTo(b)-b.AngleTo(a)), Pi, fmt.Sprintf("%s → %s: ", a, b))
			}
		}
	})
	t.Run("compare zero implies equal", func(t *testing.T) {
		for _, a := range pointFixtures {
			for _, b := range pointFixtures {
				if a.Compare(b) == 0 {
					geomtest.AssertPoint(t, a, b, fmt.Sprintf("%s → %s: ", a, b))
				}
			}
		}
	})
	t.Run("identity matrix leaves the point untouched", func(t *testing.T) {
		for _, point := range pointFixtures {
			geomtest.AssertPoint(t, point.Transform(IdentityMatrix[float64]()), point, fmt.Sprintf("%s: ", point))
		}
	})
}

func TestPoint_Immutable(t *testing.T) {
	p1 := Pt(1, 2)
	p2 := Pt(3, -3)

	p1.Transform(IdentityMatrix[float64]())
	p1.Add(Vec(3, -2))
	p1.AddXY(2, 3)
	p1.Subtract(p2)
	p1.Multiply(2)
	p1.MultiplyXY(3, 4)
	p1.Divide(5)
	p1.DivideXY(10, 100)
	p1.Abs()
	p1.Round()
	p1.Floor()
	p1.Ceil()
	p1.Midpoint(p2)
	p1.Lerp(p2, 0.1)

	geomtest.AssertPoint(t, p1, Pt(1, 2))
	geomtest.AssertPoint(t, p2, Pt(3, -3))
}

func ExamplePt() {
	fmt.Println(Pt(3, 4))
	fmt.Println(Pt(1.5, -0.25))
	// Output:
	// (3,4)
	// (1.50,-0.25)
}

func ExamplePoint_Compare() {
	points := []Point[int]{Pt(1, 2), Pt(-1, 0), Pt(1, -3)}
	slices.SortFunc(points, Point[int].Compare)

	fmt.Println(points)
	// Output: [(-1,0) (1,-3) (1,2)]
}

func ExamplePoint_DistanceTo() {
	fmt.Printf("%.2f\n", Pt(0.0, 0.0).DistanceTo(Pt(3.0, 4.0)))
	// Output: 5.00
}

func compareReference[T Number](a, b Point[T]) int {
	if c := cmp.Compare(a.X, b.X); c != 0 {
		return c
	}

	return cmp.Compare(a.Y, b.Y)
}

var (
	// distanceFixtures feeds every DistanceTo variant, which all measure the same geometry.
	distanceFixtures = []struct {
		name                                             string
		a, b                                             Point[float64]
		euclidean, squared, manhattan, chebyshev, octile float64
	}{
		{"diagonal step", Pt(1.0, 2.0), Pt(2.0, 3.0), Sqrt2, 2, 2, 1, Sqrt2},
		{"cardinal step", Pt(1.0, 2.0), Pt(4.0, 2.0), 3, 9, 3, 3, 3},
		{"knight move", Pt(0.0, 0.0), Pt(1.0, 2.0), math.Sqrt(5), 5, 3, 2, 1 + Sqrt2},
		{"fractional", Pt(0.6, -0.25), Pt(0.5, -0.35), math.Sqrt(0.02), 0.02, 0.2, 0.1, 0.1 * Sqrt2},
		{"negative direction", Pt(2.0, 3.0), Pt(1.0, 2.0), Sqrt2, 2, 2, 1, Sqrt2},
		{"same point", Pt(0.6, -0.25), Pt(0.6, -0.25), 0, 0, 0, 0, 0},
	}

	// pointFixtures span the quadrants, the axes, and the diagonal.
	pointFixtures = []Point[float64]{
		Pt(0.0, 0.0),
		Pt(1.0, 2.0),
		Pt(-3.5, 0.25),
		Pt(12.5, -0.1),
		Pt(-1.0, -1.0),
		Pt(0.6, -0.25),
		Pt(7.0, 7.0),
		Pt(-0.5, 12.75),
	}
)
