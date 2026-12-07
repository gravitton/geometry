package geom_test

import (
	"encoding/json"
	"fmt"
	"math"
	"testing"

	"github.com/gravitton/assert"
	. "github.com/gravitton/geometry"
	"github.com/gravitton/geometry/geomtest"
)

func TestEllipse_Constructor(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ell(Pt(10, 16), Sz(12, 4), 0), Ellipse[int]{Center: Pt(10, 16), Radius: Sz(12, 4)})
	})
	t.Run("float", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ell(Pt(0.16, 204), Sz(5.1, 1.2), 0.5), Ellipse[float64]{Center: Pt(0.16, 204.0), Radius: Sz(5.1, 1.2), Angle: 0.5})
	})
	t.Run("a negative semi-axis is taken absolute", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ell(Pt(10, 16), Sz(-12, -4), 0), Ell(Pt(10, 16), Sz(12, 4), 0))
	})
}

func TestEllipse_SemiMajor(t *testing.T) {
	t.Run("the wider axis", func(t *testing.T) {
		geomtest.AssertNumber(t, Ell(Pt(0, 0), Sz(5, 3), 0).SemiMajor(), 5)
	})
	t.Run("the taller axis", func(t *testing.T) {
		geomtest.AssertNumber(t, Ell(Pt(0, 0), Sz(3, 5), 0).SemiMajor(), 5)
	})
}

func TestEllipse_SemiMinor(t *testing.T) {
	t.Run("the wider axis", func(t *testing.T) {
		geomtest.AssertNumber(t, Ell(Pt(0, 0), Sz(5, 3), 0).SemiMinor(), 3)
	})
	t.Run("the taller axis", func(t *testing.T) {
		geomtest.AssertNumber(t, Ell(Pt(0, 0), Sz(3, 5), 0).SemiMinor(), 3)
	})
}

func TestEllipse_Foci(t *testing.T) {
	t.Run("on the horizontal major axis", func(t *testing.T) {
		a, b := Ell(Pt(1.0, 2.0), Sz(5.0, 3.0), 0).Foci()

		geomtest.AssertPoint(t, a, Pt(-3.0, 2.0))
		geomtest.AssertPoint(t, b, Pt(5.0, 2.0))
	})
	t.Run("on the vertical major axis", func(t *testing.T) {
		a, b := Ell(Pt(1.0, 2.0), Sz(3.0, 5.0), 0).Foci()

		geomtest.AssertPoint(t, a, Pt(1.0, -2.0))
		geomtest.AssertPoint(t, b, Pt(1.0, 6.0))
	})
	t.Run("a circle has both at the center", func(t *testing.T) {
		a, b := Ell(Pt(1.0, 2.0), SzU(3.0), 0).Foci()

		geomtest.AssertPoint(t, a, Pt(1.0, 2.0))
		geomtest.AssertPoint(t, b, Pt(1.0, 2.0))
	})
	t.Run("turned with the ellipse", func(t *testing.T) {
		a, b := Ell(Pt(0.0, 0.0), Sz(5.0, 3.0), Pi/2).Foci()

		geomtest.AssertPoint(t, a, Pt(0.0, -4.0))
		geomtest.AssertPoint(t, b, Pt(0.0, 4.0))
	})
	t.Run("a literal negative semi-axis places them as its absolute value does", func(t *testing.T) {
		a, b := Ellipse[int]{Center: Pt(1, 2), Radius: Sz(-3, -5)}.Foci()

		geomtest.AssertPoint(t, a, Pt(1, -2))
		geomtest.AssertPoint(t, b, Pt(1, 6))
	})
}

func TestEllipse_Anchor(t *testing.T) {
	e := Ell(Pt(10.0, 10.0), Sz(5.0, 3.0), 0)

	t.Run("cardinal directions end the semi-axes", func(t *testing.T) {
		geomtest.AssertPoint(t, e.Anchor(Right), Pt(15.0, 10.0))
		geomtest.AssertPoint(t, e.Anchor(Left), Pt(5.0, 10.0))
		geomtest.AssertPoint(t, e.Anchor(Top), Pt(10.0, 7.0))
		geomtest.AssertPoint(t, e.Anchor(Bottom), Pt(10.0, 13.0))
	})
	t.Run("diagonals land on the boundary in their direction", func(t *testing.T) {
		reach := 15 / math.Sqrt(34)

		geomtest.AssertPoint(t, e.Anchor(DirectionDownRight), Pt(10+reach, 10+reach))
		geomtest.AssertPoint(t, e.Anchor(DirectionUpLeft), Pt(10-reach, 10-reach))
	})
	t.Run("a circle anchors like Circle", func(t *testing.T) {
		geomtest.AssertPoint(t, Ell(Pt(10.0, 10.0), SzU(5.0), 0).Anchor(DirectionDownRight), Circ(Pt(10.0, 10.0), 5.0).Anchor(DirectionDownRight))
	})
	t.Run("a degenerate ellipse anchors on its segment", func(t *testing.T) {
		geomtest.AssertPoint(t, Ell(Pt(10.0, 10.0), Sz(0.0, 3.0), 0).Anchor(Top), Pt(10.0, 7.0))
		geomtest.AssertPoint(t, Ell(Pt(10.0, 10.0), Sz(0.0, 3.0), 0).Anchor(DirectionDownRight), Pt(10.0, 10+3*OneOverSqrt2))
	})
	t.Run("none is the center", func(t *testing.T) {
		geomtest.AssertPoint(t, e.Anchor(DirectionNone), Pt(10.0, 10.0))
	})
	t.Run("named in the frame before the turn", func(t *testing.T) {
		geomtest.AssertPoint(t, e.Rotate(Pi/2).Anchor(Right), Pt(10.0, 15.0))
	})
}

func TestEllipse_Centroid(t *testing.T) {
	geomtest.AssertPoint(t, Ell(Pt(1, 2), Sz(10, 4), 0).Centroid(), Pt(1, 2))
}

func TestEllipse_Area(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		geomtest.AssertNumber(t, Ell(Pt(1, 2), Sz(10, 4), 0).Area(), Pi*40.0)
	})
	t.Run("float", func(t *testing.T) {
		geomtest.AssertNumber(t, Ell(Pt(0.6, -0.25), Sz(1.2, 0.5), 0).Area(), Pi*0.6)
	})
	t.Run("the turn does not change it", func(t *testing.T) {
		geomtest.AssertNumber(t, Ell(Pt(1, 2), Sz(10, 4), 1.0).Area(), Pi*40.0)
	})
}

func TestEllipse_Perimeter(t *testing.T) {
	t.Run("a circle is exact", func(t *testing.T) {
		geomtest.AssertNumber(t, Ell(Pt(1.0, 2.0), SzU(10.0), 0).Perimeter(), 2*Pi*10)
	})
	t.Run("float", func(t *testing.T) {
		// Ramanujan's second approximation, within a part in 1e9 of the true 25.527
		assert.EqualDelta(t, Ell(Pt(0.0, 0.0), Sz(5.0, 3.0), 0).Perimeter(), 25.526998, 1e-5)
	})
	t.Run("a degenerate ellipse is twice its segment", func(t *testing.T) {
		assert.EqualDelta(t, Ell(Pt(0.0, 0.0), Sz(5.0, 0.0), 0).Perimeter(), 20.0, 1e-2)
	})
	t.Run("an ellipse of no extent has no boundary", func(t *testing.T) {
		geomtest.AssertNumber(t, Ell(Pt(1.0, 2.0), Sz(0.0, 0.0), 0).Perimeter(), 0.0)
	})
}

func TestEllipse_Inertia(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		geomtest.AssertNumber(t, Ell(Pt(1, 2), Sz(10, 4), 0).Inertia(), Pi*1160.0)
	})
	t.Run("float", func(t *testing.T) {
		geomtest.AssertNumber(t, Ell(Pt(0.6, -0.25), Sz(1.2, 0.5), 0).Inertia(), Pi*0.6*1.69/4)
	})
	t.Run("the turn does not change it", func(t *testing.T) {
		geomtest.AssertNumber(t, Ell(Pt(1, 2), Sz(10, 4), 1.0).Inertia(), Pi*1160.0)
	})
	t.Run("a circle agrees with Circle", func(t *testing.T) {
		geomtest.AssertNumber(t, Ell(Pt(1.0, 2.0), SzU(10.0), 0).Inertia(), Circ(Pt(1.0, 2.0), 10.0).Inertia())
	})
	t.Run("is approached by the polygon", func(t *testing.T) {
		for _, e := range ellipseFixtures {
			assert.EqualDelta(t, e.Inertia(), e.RegularPolygon(360, OrientationPointyTop).Inertia(), e.Inertia()*1e-3, e.String())
		}
	})
}

func TestEllipse_Eccentricity(t *testing.T) {
	t.Run("a circle is not eccentric", func(t *testing.T) {
		geomtest.AssertNumber(t, Ell(Pt(0.0, 0.0), SzU(4.0), 0).Eccentricity(), 0.0)
	})
	t.Run("float", func(t *testing.T) {
		geomtest.AssertNumber(t, Ell(Pt(0.0, 0.0), Sz(5.0, 3.0), 0).Eccentricity(), 0.8)
	})
	t.Run("a degenerate ellipse is fully eccentric", func(t *testing.T) {
		geomtest.AssertNumber(t, Ell(Pt(0.0, 0.0), Sz(5.0, 0.0), 0).Eccentricity(), 1.0)
	})
	t.Run("an ellipse of no extent is a point", func(t *testing.T) {
		geomtest.AssertNumber(t, Ell(Pt(0.0, 0.0), Sz(0.0, 0.0), 0).Eccentricity(), 0.0)
	})
}

func TestEllipse_Bounds(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		geomtest.AssertBox(t, Ell(Pt(1, 2), Sz(10, 4), 0).Bounds(), BoxFromMinMax(Pt(-9, -2), Pt(11, 6)))
	})
	t.Run("float", func(t *testing.T) {
		geomtest.AssertBox(t, Ell(Pt(0.6, -0.25), Sz(1.2, 0.5), 0).Bounds(), BoxFromMinMax(Pt(-0.6, -0.75), Pt(1.8, 0.25)))
	})
	t.Run("a quarter turn transposes it", func(t *testing.T) {
		geomtest.AssertBox(t, Ell(Pt(1.0, 2.0), Sz(10.0, 4.0), Pi/2).Bounds(), BoxFromMinMax(Pt(-3.0, -8.0), Pt(5.0, 12.0)))
	})
	t.Run("a turned ellipse reaches where its tangent is axis-aligned", func(t *testing.T) {
		// not the corner of the turned box: √(w²cos² + h²sin²) either side
		geomtest.AssertBox(t, Ell(Pt(0.0, 0.0), Sz(10.0, 4.0), Pi/6).Bounds(), Rect(Pt(0.0, 0.0), Sz(2*math.Hypot(10*math.Cos(Pi/6), 4*math.Sin(Pi/6)), 2*math.Hypot(10*math.Sin(Pi/6), 4*math.Cos(Pi/6))), 0).Bounds())
	})
	t.Run("int is rounded once", func(t *testing.T) {
		geomtest.AssertBox(t, Ell(Pt(1, 2), Sz(10, 4), 0).Bounds(), Bx(Pt(-9, -2), Pt(11, 6)))
	})
	t.Run("int is rounded outward on a turned ellipse", func(t *testing.T) {
		geomtest.AssertBox(t, Ell(Pt(0, 0), Sz(1, 6), 2.56).Bounds(), Bx(Pt(-4, -6), Pt(4, 6)))
		geomtest.AssertBox(t, Ell(Pt(1, 2), Sz(10, 4), Pi/2).Bounds(), Bx(Pt(-3, -8), Pt(5, 12)))
	})
	t.Run("int holds the float bounds", func(t *testing.T) {
		for _, e := range ellipseFixtures {
			for _, angle := range []float64{0, 0.3, Pi / 2, 2.56, Pi} {
				turned := Ell(e.Center.Int(), e.Radius.Int(), angle)
				bounds, exact := turned.Bounds(), turned.Float().Bounds()

				assert.True(t, bounds.Float().Contains(exact.Min) && bounds.Float().Contains(exact.Max), turned.String())
			}
		}
	})
}

func TestEllipse_BoundingCircle(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		geomtest.AssertCircle(t, Ell(Pt(1, 2), Sz(10, 4), 0).BoundingCircle(), Circ(Pt(1, 2), 10))
	})
	t.Run("float reaches the longer semi-axis whichever it is", func(t *testing.T) {
		geomtest.AssertCircle(t, Ell(Pt(0.6, -0.25), Sz(0.5, 1.2), 0).BoundingCircle(), Circ(Pt(0.6, -0.25), 1.2))
	})
	t.Run("a turn leaves it as it is", func(t *testing.T) {
		for _, e := range ellipseFixtures {
			geomtest.AssertCircle(t, e.Rotate(Pi/5).BoundingCircle(), e.BoundingCircle(), e.String())
		}
	})
	t.Run("contains the ends of both axes", func(t *testing.T) {
		for _, e := range ellipseFixtures {
			circle := e.BoundingCircle()

			for _, direction := range CardinalDirections() {
				assert.True(t, circle.Contains(e.Anchor(direction)), fmt.Sprintf("%s → %s: ", e, direction))
			}
		}
	})
}

func TestEllipse_Translate(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ell(Pt(1, 2), Sz(10, 4), 0).Translate(Vec(3, -2)), Ell(Pt(4, 0), Sz(10, 4), 0))
	})
	t.Run("the turn is kept", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ell(Pt(1.0, 2.0), Sz(10.0, 4.0), 0.5).Translate(Vec(3.0, -2.0)), Ell(Pt(4.0, 0.0), Sz(10.0, 4.0), 0.5))
	})
}

func TestEllipse_MoveTo(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ell(Pt(1, 2), Sz(10, 4), 0).MoveTo(Pt(3, -2)), Ell(Pt(3, -2), Sz(10, 4), 0))
	})
	t.Run("the turn is kept", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ell(Pt(1.0, 2.0), Sz(10.0, 4.0), 0.5).MoveTo(Pt(3.0, -2.0)), Ell(Pt(3.0, -2.0), Sz(10.0, 4.0), 0.5))
	})
}

func TestEllipse_AlignTo(t *testing.T) {
	e := Ell(Pt(10.0, 10.0), Sz(5.0, 3.0), 0)

	t.Run("an anchor lands on the point", func(t *testing.T) {
		geomtest.AssertEllipse(t, e.AlignTo(Left, Pt(0.0, 0.0)), Ell(Pt(5.0, 0.0), Sz(5.0, 3.0), 0))
	})
	t.Run("none aligns the center", func(t *testing.T) {
		geomtest.AssertEllipse(t, e.AlignTo(DirectionNone, Pt(0.0, 0.0)), Ell(Pt(0.0, 0.0), Sz(5.0, 3.0), 0))
	})
}

func TestEllipse_Rotate(t *testing.T) {
	t.Run("turns about the center", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ell(Pt(1.0, 2.0), Sz(10.0, 4.0), 0).Rotate(Pi/2), Ell(Pt(1.0, 2.0), Sz(10.0, 4.0), Pi/2))
	})
	t.Run("normalized to a single turn", func(t *testing.T) {
		assert.Equal(t, Ell(Pt(1.0, 2.0), Sz(10.0, 4.0), Pi).Rotate(3*Pi/2).Angle, Pi/2)
	})
}

func TestEllipse_Scale(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ell(Pt(1, 2), Sz(10, 4), 0).Scale(2.5), Ell(Pt(1, 2), Sz(25, 10), 0))
	})
	t.Run("float", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ell(Pt(0.6, -0.25), Sz(1.2, 0.5), 0).Scale(2.5), Ell(Pt(0.6, -0.25), Sz(3.0, 1.25), 0))
	})
	t.Run("a negative factor scales by its absolute value", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ell(Pt(1, 2), Sz(10, 4), 0).Scale(-2), Ell(Pt(1, 2), Sz(20, 8), 0))
	})
}

func TestEllipse_ScaleXY(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ell(Pt(1, 2), Sz(10, 4), 0).ScaleXY(2, 0.5), Ell(Pt(1, 2), Sz(20, 2), 0))
	})
	t.Run("a negative factor scales by its absolute value", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ell(Pt(1, 2), Sz(10, 4), 0).ScaleXY(-2, 1), Ell(Pt(1, 2), Sz(20, 4), 0))
	})
}

func TestEllipse_Unscale(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ell(Pt(1, 2), Sz(25, 10), 0).Unscale(2.5), Ell(Pt(1, 2), Sz(10, 4), 0))
	})
	t.Run("a negative factor scales by its absolute value", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ell(Pt(1, 2), Sz(20, 8), 0).Unscale(-2), Ell(Pt(1, 2), Sz(10, 4), 0))
	})
	t.Run("a zero factor panics", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			Ell(Pt(1, 2), Sz(10, 4), 0).Unscale(0)
		}, ErrDivisionByZero)
	})
}

func TestEllipse_UnscaleXY(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ell(Pt(1, 2), Sz(20, 2), 0).UnscaleXY(2, 0.5), Ell(Pt(1, 2), Sz(10, 4), 0))
	})
	t.Run("a zero factor panics", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			Ell(Pt(1, 2), Sz(10, 4), 0).UnscaleXY(1, 0)
		}, ErrDivisionByZero)
	})
}

func TestEllipse_Resize(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ell(Pt(1, 2), Sz(10, 4), 0).Resize(Sz(3, 7)), Ell(Pt(1, 2), Sz(3, 7), 0))
	})
	t.Run("a negative semi-axis is taken absolute", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ell(Pt(1, 2), Sz(10, 4), 0).Resize(Sz(-3, 7)), Ell(Pt(1, 2), Sz(3, 7), 0))
	})
}

func TestEllipse_Transform(t *testing.T) {
	e := Ell(Pt(2.0, 3.0), Sz(4.0, 2.0), 0)

	t.Run("returns the ellipse for the identity, to the bit", func(t *testing.T) {
		assert.Equal(t, Ell(Pt(1e-17, 0.1), Sz(0.3, 0.7), 1.1).Transform(IdentityMatrix[float64]()), Ell(Pt(1e-17, 0.1), Sz(0.3, 0.7), 1.1))
	})
	t.Run("a translation keeps the semi-axes and the angle to the bit", func(t *testing.T) {
		assert.Equal(t, Ell(Pt(1e-17, 0.1), Sz(0.3, 0.7), 1.1).Transform(TranslationMatrix(0.3, -0.7)), Ell(Pt(1e-17, 0.1).Transform(TranslationMatrix(0.3, -0.7)), Sz(0.3, 0.7), 1.1))
	})
	t.Run("a uniform scale keeps the angle to the bit", func(t *testing.T) {
		assert.Equal(t, Ell(Pt(1e-17, 0.1), Sz(0.3, 0.7), 1.1).Transform(ScaleMatrix(2.0, 2.0)).Angle, 1.1)
	})
	t.Run("the identity normalizes the angle and takes the semi-axes absolute", func(t *testing.T) {
		assert.Equal(t, Ellipse[float64]{Pt(2.0, 3.0), Sz(-4.0, 2.0), 2*Pi + 1}.Transform(IdentityMatrix[float64]()), Ell(Pt(2.0, 3.0), Sz(4.0, 2.0), 1))
	})
	t.Run("a move", func(t *testing.T) {
		geomtest.AssertEllipse(t, e.Transform(TranslationMatrix(1.0, -1.0)), Ell(Pt(3.0, 2.0), Sz(4.0, 2.0), 0))
	})
	t.Run("a turn", func(t *testing.T) {
		geomtest.AssertEllipse(t, e.Transform(RotationMatrix[float64](Pi/2)), Ell(Pt(-3.0, 2.0), Sz(4.0, 2.0), Pi/2))
	})
	t.Run("a scale of the axes while aligned", func(t *testing.T) {
		geomtest.AssertEllipse(t, e.Transform(ScaleMatrix(2.0, 3.0)), Ell(Pt(4.0, 9.0), Sz(8.0, 6.0), 0))
	})
	t.Run("a reflection mirrors the angle", func(t *testing.T) {
		geomtest.AssertEllipse(t, e.Rotate(Pi/6).Transform(ReflectionMatrix[float64](AxisHorizontal)), Ell(Pt(2.0, -3.0), Sz(4.0, 2.0), -Pi/6))
	})
	t.Run("a shear is exact", func(t *testing.T) {
		assertTransformed(t, e, ShearMatrix(1.0, 0.0), "")
	})
	t.Run("a scale of the axes of a turned ellipse is exact", func(t *testing.T) {
		assertTransformed(t, e.Rotate(Pi/5), ScaleMatrix(2.0, 3.0), "")
	})
	t.Run("is the image of the ellipse under every matrix", func(t *testing.T) {
		matrices := []Matrix[float64]{
			RotationMatrix[float64](Pi / 3).Multiply(ScaleMatrix(2.0, 0.5)),
			ShearMatrix(0.5, -0.25),
			ReflectionMatrix[float64](AxisVertical),
			Mat(1.5, 0.5, 3.0, -0.25, 0.75, -2.0),
			Mat(-1.0, 2.0, 0.0, 0.5, 1.0, 1.0),
		}

		for _, ellipse := range ellipseFixtures {
			for _, m := range matrices {
				assertTransformed(t, ellipse, m, fmt.Sprintf("%s → %s: ", ellipse, m))
			}
		}
	})
}

func TestEllipse_Grow(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ell(Pt(1, 2), Sz(10, 4), 0).Grow(2), Ell(Pt(1, 2), Sz(12, 6), 0))
	})
	t.Run("clamped at zero", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ell(Pt(1, 2), Sz(10, 4), 0).Grow(-6), Ell(Pt(1, 2), Sz(4, 0), 0))
	})
}

func TestEllipse_GrowXY(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ell(Pt(1, 2), Sz(10, 4), 0).GrowXY(2, 3), Ell(Pt(1, 2), Sz(12, 7), 0))
	})
	t.Run("clamped at zero", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ell(Pt(1, 2), Sz(10, 4), 0).GrowXY(0, -6), Ell(Pt(1, 2), Sz(10, 0), 0))
	})
}

func TestEllipse_Shrink(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ell(Pt(1, 2), Sz(10, 4), 0).Shrink(2), Ell(Pt(1, 2), Sz(8, 2), 0))
	})
	t.Run("clamped at zero", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ell(Pt(1, 2), Sz(10, 4), 0).Shrink(6), Ell(Pt(1, 2), Sz(4, 0), 0))
	})
}

func TestEllipse_ShrinkXY(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ell(Pt(1, 2), Sz(10, 4), 0).ShrinkXY(2, 3), Ell(Pt(1, 2), Sz(8, 1), 0))
	})
	t.Run("clamped at zero", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ell(Pt(1, 2), Sz(10, 4), 0).ShrinkXY(0, 6), Ell(Pt(1, 2), Sz(10, 0), 0))
	})
}

func TestEllipse_Lerp(t *testing.T) {
	a, b := Ell(Pt(0.0, 0.0), Sz(10.0, 4.0), 0), Ell(Pt(4.0, 8.0), Sz(2.0, 8.0), Pi/2)

	t.Run("half way", func(t *testing.T) {
		geomtest.AssertEllipse(t, a.Lerp(b, 0.5), Ell(Pt(2.0, 4.0), Sz(6.0, 6.0), Pi/4))
	})
	t.Run("turns along the shorter arc", func(t *testing.T) {
		assert.Equal(t, Ell(Pt(0.0, 0.0), SzU(1.0), 2*Pi-0.2).Lerp(Ell(Pt(0.0, 0.0), SzU(1.0), 0.2), 0.5).Angle, 0.0)
	})
	t.Run("extrapolates past a zero semi-axis", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ell(Pt(0.0, 0.0), Sz(2.0, 2.0), 0).Lerp(Ell(Pt(0.0, 0.0), Sz(1.0, 1.0), 0), 3), Ell(Pt(0.0, 0.0), Sz(1.0, 1.0), 0))
	})
}

func TestEllipse_Canonical(t *testing.T) {
	t.Run("a well-formed ellipse is unchanged", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ell(Pt(1.0, 2.0), Sz(10.0, 4.0), 1.0).Canonical(), Ell(Pt(1.0, 2.0), Sz(10.0, 4.0), 1.0))
	})
	t.Run("a negative semi-axis is repaired", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ellipse[int]{Pt(1, 2), Sz(-10, 4), 0}.Canonical(), Ell(Pt(1, 2), Sz(10, 4), 0))
	})
	t.Run("the angle is normalized", func(t *testing.T) {
		assert.Equal(t, Ellipse[int]{Pt(1, 2), Sz(10, 4), -Pi / 2}.Canonical().Angle, 3*Pi/2)
	})
	t.Run("a residue of a turn snaps to zero", func(t *testing.T) {
		assert.True(t, Ell(Pt(1.0, 2.0), Sz(10.0, 4.0), 1e-9).Canonical().IsAligned())
	})
}

func TestEllipse_DistanceTo(t *testing.T) {
	e := Ell(Pt(0.0, 0.0), Sz(5.0, 3.0), 0)

	t.Run("zero inside", func(t *testing.T) {
		geomtest.AssertNumber(t, e.DistanceTo(Pt(1.0, 1.0)), 0.0)
	})
	t.Run("along an axis", func(t *testing.T) {
		geomtest.AssertNumber(t, e.DistanceTo(Pt(10.0, 0.0)), 5.0)
		geomtest.AssertNumber(t, e.DistanceTo(Pt(0.0, 10.0)), 7.0)
	})
	t.Run("off both axes", func(t *testing.T) {
		// the nearest point of the boundary, not the point at the same angle
		geomtest.AssertNumber(t, e.DistanceTo(Pt(8.0, 6.0)), Pt(8.0, 6.0).DistanceTo(e.Nearest(Pt(8.0, 6.0))))
	})
	t.Run("the turn is applied", func(t *testing.T) {
		geomtest.AssertNumber(t, e.Rotate(Pi/2).DistanceTo(Pt(0.0, 10.0)), 5.0)
	})
	t.Run("a degenerate ellipse measures to its segment", func(t *testing.T) {
		geomtest.AssertNumber(t, Ell(Pt(0.0, 0.0), Sz(5.0, 0.0), 0).DistanceTo(Pt(9.0, 3.0)), 5.0)
	})
}

func TestEllipse_DistanceSquaredTo(t *testing.T) {
	e := Ell(Pt(0.0, 0.0), Sz(5.0, 3.0), 0)

	t.Run("the square of the distance", func(t *testing.T) {
		geomtest.AssertNumber(t, e.DistanceSquaredTo(Pt(0.0, 10.0)), 49.0)
	})
	t.Run("a point within the tolerance of the boundary is on it", func(t *testing.T) {
		assert.Equal(t, e.DistanceSquaredTo(Pt(0.0, 3.0+Delta/2)), 0.0)
	})
	t.Run("int has no tolerance", func(t *testing.T) {
		assert.Greater(t, Ell(Pt(0, 0), Sz(5, 3), 0).DistanceSquaredTo(Pt(0, 4)), 0)
	})
}

func TestEllipse_Nearest(t *testing.T) {
	e := Ell(Pt(0.0, 0.0), Sz(5.0, 3.0), 0)

	t.Run("the foot of the perpendicular", func(t *testing.T) {
		geomtest.AssertPoint(t, e.Nearest(Pt(0.0, 10.0)), Pt(0.0, 3.0))
		geomtest.AssertPoint(t, e.Nearest(Pt(10.0, 0.0)), Pt(5.0, 0.0))
	})
	t.Run("rotated places the foot in the world", func(t *testing.T) {
		geomtest.AssertPoint(t, Ell(Pt(1.0, 2.0), Sz(5.0, 3.0), Pi/2).Nearest(Pt(1.0, 12.0)), Pt(1.0, 7.0))
	})
	t.Run("a point inside is its own nearest point", func(t *testing.T) {
		geomtest.AssertPoint(t, e.Nearest(Pt(1.0, 1.0)), Pt(1.0, 1.0))
	})
	t.Run("a point within the tolerance is kept as it is", func(t *testing.T) {
		assert.Equal(t, e.Nearest(Pt(0.0, 3.0+Delta/2)), Pt(0.0, 3.0+Delta/2))
	})
	t.Run("over the fixtures", func(t *testing.T) {
		for _, e := range ellipseFixtures {
			for _, p := range pointFixtures {
				assertNearest[float64](t, e, p)
			}
		}
	})
	t.Run("the signs of the point are kept", func(t *testing.T) {
		geomtest.AssertPoint(t, e.Nearest(Pt(-10.0, 0.0)), Pt(-5.0, 0.0))
		geomtest.AssertPoint(t, e.Nearest(Pt(0.0, -10.0)), Pt(0.0, -3.0))
	})
	t.Run("a taller ellipse swaps the axes", func(t *testing.T) {
		geomtest.AssertPoint(t, Ell(Pt(0.0, 0.0), Sz(3.0, 5.0), 0).Nearest(Pt(0.0, 10.0)), Pt(0.0, 5.0))
		geomtest.AssertPoint(t, Ell(Pt(0.0, 0.0), Sz(3.0, 5.0), 0).Nearest(Pt(10.0, 0.0)), Pt(3.0, 0.0))
	})
	t.Run("a degenerate ellipse clamps to its segment", func(t *testing.T) {
		geomtest.AssertPoint(t, Ell(Pt(0.0, 0.0), Sz(5.0, 0.0), 0).Nearest(Pt(9.0, 3.0)), Pt(5.0, 0.0))
		geomtest.AssertPoint(t, Ell(Pt(0.0, 0.0), Sz(0.0, 5.0), 0).Nearest(Pt(9.0, 3.0)), Pt(0.0, 3.0))
	})
	t.Run("a literal negative semi-axis measures as its absolute value does", func(t *testing.T) {
		geomtest.AssertPoint(t, Ellipse[int]{Center: Pt(0, 0), Radius: Sz(-5, -3)}.Nearest(Pt(8, 6)), Ell(Pt(0, 0), Sz(5, 3), 0).Nearest(Pt(8, 6)))
		geomtest.AssertPoint(t, Ellipse[int]{Center: Pt(8, 2), Radius: Sz(-1, -2), Angle: Pi}.Nearest(Pt(5, 2)), Ell(Pt(8, 2), Sz(1, 2), Pi).Nearest(Pt(5, 2)))
	})
	t.Run("it is the nearest point of a fine sampling", func(t *testing.T) {
		for _, e := range ellipseFixtures {
			for _, point := range pointFixtures {
				nearest := e.DistanceSquaredTo(point)

				for i := range 720 {
					sample := boundaryAt(e, float64(i)*Pi/360)

					assert.LessOrEqual(t, nearest, point.DistanceSquaredTo(sample)+Delta, fmt.Sprintf("%s → %s: ", e, point))
				}
			}
		}
	})
}

func TestEllipse_Support(t *testing.T) {
	t.Run("the end of a semi-axis along it", func(t *testing.T) {
		ellipse := Ell(Pt(1.0, 2.0), Sz(4.0, 2.0), 0)

		geomtest.AssertPoint(t, ellipse.Support(Vec(1.0, 0.0)), Pt(5.0, 2.0))
		geomtest.AssertPoint(t, ellipse.Support(Vec(0.0, -3.0)), Pt(1.0, 0.0))
	})
	t.Run("a turned ellipse turns the point with it", func(t *testing.T) {
		geomtest.AssertPoint(t, Ell(Pt(1.0, 2.0), Sz(4.0, 2.0), Pi/2).Support(Vec(0.0, 1.0)), Pt(1.0, 6.0))
	})
	t.Run("a circle answers as the circle", func(t *testing.T) {
		geomtest.AssertPoint(t, Ell(Pt(1.0, 2.0), SzU(5.0), 1.0).Support(Vec(3.0, 4.0)), Circ(Pt(1.0, 2.0), 5.0).Support(Vec(3.0, 4.0)))
	})
	t.Run("the tangent at the point lies across the direction", func(t *testing.T) {
		for _, ellipse := range ellipseFixtures {
			for _, direction := range vectorFixtures {
				support := ellipse.Support(direction)
				message := fmt.Sprintf("%s → %s: ", ellipse, direction)

				assert.True(t, ellipse.Contains(support), message)
				for _, other := range vectorFixtures {
					assert.True(t, LessOrEqual(ellipse.Support(other).Vector().Dot(direction), support.Vector().Dot(direction)), message)
				}
			}
		}
	})
	t.Run("a degenerate ellipse answers with an end of its segment", func(t *testing.T) {
		geomtest.AssertPoint(t, Ell(Pt(1.0, 2.0), Sz(4.0, 0.0), 0).Support(Vec(1.0, 1.0)), Pt(5.0, 2.0))
		geomtest.AssertPoint(t, Ell(Pt(1.0, 2.0), Sz(0.0, 4.0), 0).Support(Vec(1.0, -1.0)), Pt(1.0, -2.0))
	})
	t.Run("int is not rounded", func(t *testing.T) {
		geomtest.AssertPoint(t, Ell(Pt(0, 0), Sz(1, 1), 0).Support(Vec(1.0, 1.0)), Pt(math.Sqrt2/2, math.Sqrt2/2))
	})
	t.Run("allocates nothing", func(t *testing.T) {
		ellipse, direction := Ell(Pt(1, 2), Sz(4, 2), 0.3), Vec(tenth, 0.7)

		assert.Allocates(t, func() {
			sinkBool = ellipse.Support(direction).X > 0
		}, 0)
	})
}

func TestEllipse_Contains(t *testing.T) {
	e := Ell(Pt(0.0, 0.0), Sz(5.0, 3.0), 0)

	t.Run("inside", func(t *testing.T) {
		assert.True(t, e.Contains(Pt(4.0, 0.0)))
		assert.True(t, e.Contains(Pt(0.0, 2.9)))
	})
	t.Run("outside the shorter axis", func(t *testing.T) {
		assert.False(t, e.Contains(Pt(0.0, 4.0)))
		assert.False(t, e.Contains(Pt(4.0, 2.0)))
	})
	t.Run("the boundary is included", func(t *testing.T) {
		assert.True(t, e.Contains(Pt(5.0, 0.0)))
		assert.True(t, e.Contains(Pt(0.0, 3.0)))
		assert.True(t, e.Contains(Pt(5.0+Delta/2, 0.0)))
	})
	t.Run("an integer point on the boundary is contained", func(t *testing.T) {
		assert.True(t, Ell(Pt(0, 0), Sz(39, 52), 0).Contains(Pt(36, 20)))
		assert.True(t, Ell(Pt(-7, 11), Sz(52, 39), 0).Contains(Pt(13, 47)))
		assert.False(t, Ell(Pt(0, 0), Sz(39, 52), 0).Contains(Pt(36, 21)))
	})
	t.Run("every integer point on the boundary is contained", func(t *testing.T) {
		for w := 1; w <= 120; w++ {
			for h := 1; h <= 120; h++ {
				e := Ell(Pt(3, -5), Sz(w, h), 0)
				for x := 0; x <= w; x++ {
					for y := 0; y <= h; y++ {
						if x*x*h*h+y*y*w*w == w*w*h*h {
							assert.True(t, e.Contains(Pt(3+x, -5-y)))
							assert.Equal(t, 0.0, e.DistanceTo(Pt(3-x, -5+y)))
						}
					}
				}
			}
		}
	})
	t.Run("the turn is applied", func(t *testing.T) {
		assert.True(t, e.Rotate(Pi/2).Contains(Pt(0.0, 4.0)))
		assert.False(t, e.Rotate(Pi/2).Contains(Pt(4.0, 0.0)))
	})
	t.Run("a NaN coordinate ends the bisection and is not contained", func(t *testing.T) {
		assert.False(t, e.Contains(Pt(math.NaN(), 0.0)))
		assert.False(t, e.Rotate(0.3).Contains(Pt(math.Inf(1), 0.0)))
		assert.True(t, math.IsNaN(e.DistanceTo(Pt(1.0, math.NaN()))))
	})
	t.Run("a degenerate ellipse is its segment", func(t *testing.T) {
		d := Ell(Pt(0.0, 0.0), Sz(5.0, 0.0), 0)

		assert.True(t, d.Contains(Pt(3.0, 0.0)))
		assert.False(t, d.Contains(Pt(3.0, 1.0)))
		assert.False(t, d.Contains(Pt(6.0, 0.0)))
	})
}

func BenchmarkEllipse_Contains(b *testing.B) {
	e := Ell(Pt(0.0, 0.0), Sz(50.0, 30.0), Pi/6)
	inside, outside := Pt(10.0, 20.0), Pt(99.0, 99.0)

	b.Run("inside", func(b *testing.B) {
		for b.Loop() {
			sinkBool = e.Contains(inside)
		}
	})
	b.Run("outside", func(b *testing.B) {
		for b.Loop() {
			sinkBool = e.Contains(outside)
		}
	})
}

func TestEllipse_ContainsCircle(t *testing.T) {
	ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)

	t.Run("a circle well within", func(t *testing.T) {
		assert.True(t, ellipse.ContainsCircle(Circ(Pt(0.0, 0.0), 1.5)))
	})
	t.Run("a circle reaching out", func(t *testing.T) {
		assert.False(t, ellipse.ContainsCircle(Circ(Pt(3.0, 0.0), 1.5)))
	})
}

func TestEllipse_ContainsEllipse(t *testing.T) {
	ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)

	t.Run("an ellipse within, or equal", func(t *testing.T) {
		assert.True(t, ellipse.ContainsEllipse(Ell(Pt(0.0, 0.0), Sz(2.0, 1.0), 0)))
		assert.True(t, ellipse.ContainsEllipse(ellipse))
	})
	t.Run("an ellipse reaching out", func(t *testing.T) {
		assert.False(t, ellipse.ContainsEllipse(Ell(Pt(3.0, 0.0), Sz(2.0, 1.0), 0)))
	})
}

func TestEllipse_ContainsCapsule(t *testing.T) {
	ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)

	t.Run("a capsule within", func(t *testing.T) {
		assert.True(t, ellipse.ContainsCapsule(Cap(Pt(-2.0, 0.0), Pt(2.0, 0.0), 1.0)))
	})
	t.Run("a capsule reaching out at its ends", func(t *testing.T) {
		assert.False(t, ellipse.ContainsCapsule(Cap(Pt(-3.0, 0.0), Pt(3.0, 0.0), 1.5)))
	})
}

func TestEllipse_ContainsSector(t *testing.T) {
	ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)

	t.Run("a sector within", func(t *testing.T) {
		assert.True(t, ellipse.ContainsSector(Sect(Pt(0.0, 0.0), 1.5, 0, Pi/2)))
	})
	t.Run("a sector reaching out", func(t *testing.T) {
		assert.False(t, ellipse.ContainsSector(Sect(Pt(0.0, 0.0), 3.0, 0, Pi/2)))
	})
}

func TestEllipse_ContainsSegment(t *testing.T) {
	ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)

	t.Run("a segment within, its ends on the boundary counting", func(t *testing.T) {
		assert.True(t, ellipse.ContainsSegment(Seg(Pt(-4.0, 0.0), Pt(4.0, 0.0))))
	})
	t.Run("an end outside", func(t *testing.T) {
		assert.False(t, ellipse.ContainsSegment(Seg(Pt(0.0, 0.0), Pt(0.0, 3.0))))
	})
}

func TestEllipse_ContainsPolyline(t *testing.T) {
	ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)

	t.Run("a path within", func(t *testing.T) {
		assert.True(t, ellipse.ContainsPolyline(PolLn([]Point[float64]{Pt(-3.0, 0.0), Pt(0.0, 1.0), Pt(3.0, 0.0)})))
	})
	t.Run("a vertex outside", func(t *testing.T) {
		assert.False(t, ellipse.ContainsPolyline(PolLn([]Point[float64]{Pt(-3.0, 0.0), Pt(0.0, 3.0)})))
	})
	testPathAsSegment(t, ellipseFixtures, Ellipse[float64].ContainsPolyline, Ellipse[float64].ContainsSegment)
	testClosedPathAsPolygon(t, ellipseFixtures, Ellipse[float64].ContainsPolyline, Ellipse[float64].ContainsPolygon)
}

func TestEllipse_ContainsPolygon(t *testing.T) {
	ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)

	t.Run("a polygon within", func(t *testing.T) {
		assert.True(t, ellipse.ContainsPolygon(Pol([]Point[float64]{Pt(-3.0, 0.0), Pt(3.0, 0.0), Pt(0.0, 1.5)})))
	})
	t.Run("a vertex outside", func(t *testing.T) {
		assert.False(t, ellipse.ContainsPolygon(Pol([]Point[float64]{Pt(-3.0, 0.0), Pt(3.0, 0.0), Pt(0.0, 2.5)})))
	})
	t.Run("an empty polygon lies in nothing", func(t *testing.T) {
		assert.False(t, ellipse.ContainsPolygon(Pol[float64](nil)))
	})
}

func TestEllipse_ContainsRectangle(t *testing.T) {
	ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)

	t.Run("a rectangle within", func(t *testing.T) {
		assert.True(t, ellipse.ContainsRectangle(Rect(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)))
	})
	t.Run("a corner outside", func(t *testing.T) {
		assert.False(t, ellipse.ContainsRectangle(Rect(Pt(0.0, 0.0), Sz(6.0, 3.0), 0)))
	})
}

func TestEllipse_ContainsRegularPolygon(t *testing.T) {
	ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)

	t.Run("a polygon within", func(t *testing.T) {
		assert.True(t, ellipse.ContainsRegularPolygon(RegPol(Pt(0.0, 0.0), SzU(1.5), 6, 0, 0)))
	})
	t.Run("a vertex outside", func(t *testing.T) {
		assert.False(t, ellipse.ContainsRegularPolygon(RegPol(Pt(0.0, 0.0), SzU(3.0), 6, 0, 0)))
	})
	t.Run("an empty polygon lies in nothing", func(t *testing.T) {
		assert.False(t, ellipse.ContainsRegularPolygon(RegPol(Pt(0.0, 0.0), SzU(1.0), 0, 0, 0)))
	})
}

func TestEllipse_ContainsBox(t *testing.T) {
	ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)

	t.Run("a box within", func(t *testing.T) {
		assert.True(t, ellipse.ContainsBox(Bx(Pt(-2.0, -1.0), Pt(2.0, 1.0))))
	})
	t.Run("a corner outside", func(t *testing.T) {
		assert.False(t, ellipse.ContainsBox(Bx(Pt(-4.0, -2.0), Pt(4.0, 2.0))))
	})
	t.Run("int corners within", func(t *testing.T) {
		assert.True(t, Ell(Pt(0, 0), Sz(4, 2), 0).ContainsBox(Bx(Pt(-2, -1), Pt(2, 1))))
		assert.False(t, Ell(Pt(0, 0), Sz(4, 2), 0).ContainsBox(Bx(Pt(-3, -2), Pt(3, 2))))
	})
}

func TestEllipse_IntersectsCircle(t *testing.T) {
	t.Run("mirrors Circle.IntersectsEllipse", func(t *testing.T) {
		for _, e := range ellipseFixtures {
			for _, c := range circleFixtures {
				assert.Equal(t, e.IntersectsCircle(c), c.IntersectsEllipse(e), fmt.Sprintf("%s → %s: ", e, c))
			}
		}
	})
}

func TestEllipse_IntersectsEllipse(t *testing.T) {
	ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)

	t.Run("overlapping, or one within the other", func(t *testing.T) {
		assert.True(t, ellipse.IntersectsEllipse(Ell(Pt(5.0, 0.0), Sz(2.0, 1.0), 0)))
		assert.True(t, ellipse.IntersectsEllipse(Ell(Pt(0.0, 0.0), Sz(1.0, 0.5), 0)))
	})
	t.Run("apart", func(t *testing.T) {
		assert.False(t, ellipse.IntersectsEllipse(Ell(Pt(7.0, 0.0), Sz(2.0, 1.0), 0)))
	})
}

func TestEllipse_IntersectsCapsule(t *testing.T) {
	ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)

	t.Run("an axis passing over the ellipse at the radius counts", func(t *testing.T) {
		assert.True(t, ellipse.IntersectsCapsule(Cap(Pt(-6.0, 3.0), Pt(6.0, 3.0), 1.0)))
		assert.False(t, ellipse.IntersectsCapsule(Cap(Pt(-6.0, 3.5), Pt(6.0, 3.5), 1.0)))
	})
	t.Run("an end of the axis at the radius counts", func(t *testing.T) {
		assert.True(t, ellipse.IntersectsCapsule(Cap(Pt(6.0, 0.0), Pt(9.0, 0.0), 2.0)))
		assert.False(t, ellipse.IntersectsCapsule(Cap(Pt(6.5, 0.0), Pt(9.0, 0.0), 2.0)))
	})
	t.Run("an axis crossing the ellipse", func(t *testing.T) {
		assert.True(t, ellipse.IntersectsCapsule(Cap(Pt(-6.0, 0.0), Pt(6.0, 0.0), 0.5)))
	})
	t.Run("int touches on the lattice", func(t *testing.T) {
		ellipse := Ell(Pt(0, 0), Sz(4, 2), 0)

		assert.True(t, ellipse.IntersectsCapsule(Cap(Pt(-6, 3), Pt(6, 3), 1)))
		assert.False(t, ellipse.IntersectsCapsule(Cap(Pt(-6, 4), Pt(6, 4), 1)))
	})
}

func FuzzEllipse_IntersectsCapsule(f *testing.F) {
	f.Add(0.0, 0.0, 4.0, 2.0, 0.0, -6.0, 3.0, 6.0, 3.0, 1.0)
	f.Add(0.0, 0.0, 4.0, 2.0, 0.0, 6.0, 0.0, 9.0, 0.0, 2.0)
	f.Add(1.0, -2.0, 5.0, 1.5, 0.7, -3.0, 4.0, 2.0, 3.0, 0.5)
	f.Add(0.0, 0.0, 3.0, 0.0, 1.0, 2.0, 2.0, 2.0, 2.0, 1.0)

	f.Fuzz(func(t *testing.T, cx, cy, w, h, angle, ax, ay, bx, by, radius float64) {
		for _, v := range []float64{cx, cy, w, h, angle, ax, ay, bx, by, radius} {
			if math.IsNaN(v) || math.Abs(v) > 100 {
				t.Skip()
			}
		}

		const tolerance = 1e-3

		ellipse, capsule := Ell(Pt(cx, cy), Sz(w, h), angle), Cap(Pt(ax, ay), Pt(bx, by), radius)
		outline := ellipse.Polygon(tolerance)

		distance := 0.0
		if !capsule.Segment.IntersectsPolygon(outline) {
			distance = math.Inf(1)
			for edge := range outline.Edges() {
				distance = min(distance, capsule.Segment.DistanceToSegment(edge))
			}
		}

		message := fmt.Sprintf("%s → %s: %v: ", ellipse, capsule, distance)
		switch {
		case distance-tolerance > capsule.Radius+1e-9:
			assert.False(t, ellipse.IntersectsCapsule(capsule), message)
		case distance < capsule.Radius-1e-9:
			assert.True(t, ellipse.IntersectsCapsule(capsule), message)
		}
	})
}

func TestEllipse_IntersectsSector(t *testing.T) {
	ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)

	t.Run("a sector reaching into the ellipse", func(t *testing.T) {
		assert.True(t, ellipse.IntersectsSector(Sect(Pt(5.0, 0.0), 2.0, Pi/2, Pi)))
	})
	t.Run("a sector turned away", func(t *testing.T) {
		assert.False(t, ellipse.IntersectsSector(Sect(Pt(5.0, 0.0), 2.0, -Pi/2, Pi)))
	})
}

func TestEllipse_IntersectsSegment(t *testing.T) {
	ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)

	t.Run("passing through, ending inside or inside", func(t *testing.T) {
		for _, s := range []Segment[float64]{Seg(Pt(-8.0, 0.0), Pt(8.0, 0.0)), Seg(Pt(-8.0, 1.0), Pt(0.0, 1.0)), Seg(Pt(-1.0, 0.5), Pt(1.0, -0.5))} {
			assert.True(t, ellipse.IntersectsSegment(s), s.String())
		}
	})
	t.Run("apart or short of the ellipse", func(t *testing.T) {
		for _, s := range []Segment[float64]{Seg(Pt(-8.0, 3.0), Pt(8.0, 3.0)), Seg(Pt(-8.0, 0.0), Pt(-5.0, 0.0)), Seg(Pt(4.0, 2.0), Pt(6.0, 0.0))} {
			assert.False(t, ellipse.IntersectsSegment(s), s.String())
		}
	})
	t.Run("a tangent touches, within the tolerance and not past it", func(t *testing.T) {
		assert.True(t, ellipse.IntersectsSegment(Seg(Pt(-5.0, 2.0), Pt(5.0, 2.0))))
		assert.True(t, ellipse.IntersectsSegment(Seg(Pt(-5.0, 2.0+1e-12), Pt(5.0, 2.0+1e-12))))
		assert.False(t, ellipse.IntersectsSegment(Seg(Pt(-5.0, 2.0+1e-4), Pt(5.0, 2.0+1e-4))))
	})
	t.Run("a degenerate ellipse is the segment of its other axis", func(t *testing.T) {
		flat := Ell(Pt(0.0, 0.0), Sz(4.0, 0.0), 0)

		assert.True(t, flat.IntersectsSegment(Seg(Pt(0.0, -3.0), Pt(0.0, 3.0))))
		assert.True(t, flat.IntersectsSegment(Seg(Pt(-6.0, 0.0), Pt(6.0, 0.0))))
		assert.True(t, flat.IntersectsSegment(Seg(Pt(4.0+1e-12, -3.0), Pt(4.0+1e-12, 3.0))))
		assert.False(t, flat.IntersectsSegment(Seg(Pt(5.0, -3.0), Pt(5.0, 3.0))))
		assert.True(t, Ell(Pt(1.0, 1.0), Sz(0.0, 0.0), 0).IntersectsSegment(Seg(Pt(0.0, 0.0), Pt(2.0, 2.0))))
	})
	t.Run("int touches on the lattice", func(t *testing.T) {
		assert.True(t, Ell(Pt(0, 0), Sz(4, 2), 0).IntersectsSegment(Seg(Pt(-10, 2), Pt(10, 2))))
		assert.False(t, Ell(Pt(0, 0), Sz(4, 2), 0).IntersectsSegment(Seg(Pt(-10, 3), Pt(10, 3))))
	})
	t.Run("int touches on every exact tangent", func(t *testing.T) {
		for w := 1; w <= 20; w++ {
			for h := 1; h <= 20; h++ {
				for m := -10; m <= 10; m++ {
					c := int(math.Sqrt(float64(w*w*m*m + h*h)))
					if c*c != w*w*m*m+h*h {
						continue
					}

					s, e := Seg(Pt(-2*w, -2*w*m+c), Pt(2*w, 2*w*m+c)), Ell(Pt(0, 0), Sz(w, h), 0)
					assert.True(t, e.IntersectsSegment(s), fmt.Sprintf("%s → %s: ", s, e))
				}
			}
		}
	})
	t.Run("int touches the tip of a flat ellipse", func(t *testing.T) {
		assert.True(t, Ell(Pt(0, 0), Sz(3, 0), 0).IntersectsSegment(Seg(Pt(6, -3), Pt(-3, 6))))
		assert.True(t, Ell(Pt(-4, 0), Sz(3, 0), 0).IntersectsSegment(Seg(Pt(-8, -1), Pt(3, 10))))
	})
	t.Run("int turned by a quarter turn matches the transposed ellipse", func(t *testing.T) {
		for _, s := range segmentFixtures {
			s := s.Int()
			for _, e := range ellipseFixtures {
				e := e.Int()
				transposed := Ell(e.Center, Sz(e.Radius.Height, e.Radius.Width), 0)

				assert.Equal(t, Ell(e.Center, e.Radius, Pi/2).IntersectsSegment(s), transposed.IntersectsSegment(s), fmt.Sprintf("%s → %s: ", s, e))
				assert.Equal(t, Ell(e.Center, e.Radius, Pi).IntersectsSegment(s), Ell(e.Center, e.Radius, 0).IntersectsSegment(s), fmt.Sprintf("%s → %s: ", s, e))
			}
		}
		assert.True(t, Ell(Pt(1, -2), Sz(3, 3), Pi).IntersectsSegment(Seg(Pt(4, 6), Pt(4, -4))))
		assert.True(t, Ell(Pt(-3, -1), Sz(4, 1), Pi/2).IntersectsSegment(Seg(Pt(9, 3), Pt(-4, 3))))
	})
	t.Run("a NaN coordinate intersects nothing", func(t *testing.T) {
		assert.False(t, ellipse.IntersectsSegment(Seg(Pt(math.NaN(), 0.0), Pt(8.0, 0.0))))
	})
	t.Run("matches IntersectsCircle on the circle's Ellipse", func(t *testing.T) {
		for _, s := range segmentFixtures {
			for _, c := range circleFixtures {
				assert.Equal(t, c.Ellipse().IntersectsSegment(s), s.IntersectsCircle(c), fmt.Sprintf("%s → %s: ", s, c))
			}
		}
	})
	t.Run("holds wherever a point along the segment lies in the ellipse, either way round", func(t *testing.T) {
		for _, e := range ellipseFixtures {
			for _, s := range ellipseCasts() {
				message := fmt.Sprintf("%s → %s: ", s, e)
				intersects := e.IntersectsSegment(s)

				assert.Equal(t, e.IntersectsSegment(s.Reverse()), intersects, message)
				for i := range 33 {
					assert.True(t, !e.Contains(s.PointAt(float64(i)/32)) || intersects, message)
				}
			}
		}
	})
}

func TestEllipse_IntersectsRay(t *testing.T) {
	ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)

	t.Run("passing through or from inside", func(t *testing.T) {
		assert.True(t, ellipse.IntersectsRay(Ry(Pt(-8.0, 0.0), Vec(1.0, 0.0))))
		assert.True(t, ellipse.IntersectsRay(Ry(Pt(0.0, 0.0), Vec(0.0, 1.0))))
	})
	t.Run("pointing away or passing by", func(t *testing.T) {
		assert.False(t, ellipse.IntersectsRay(Ry(Pt(-8.0, 0.0), Vec(-1.0, 0.0))))
		assert.False(t, ellipse.IntersectsRay(Ry(Pt(-8.0, 3.0), Vec(1.0, 0.0))))
	})
	t.Run("int reaches a turned ellipse past its nearest whole bounds", func(t *testing.T) {
		assert.True(t, Ell(Pt(0, 0), Sz(1, 6), 2.56).IntersectsRay(Ry(Pt(3, 5), Vec(1, 0))))
	})
	t.Run("matches IntersectsCircle on the circle's Ellipse", func(t *testing.T) {
		for _, r := range rayFixtures {
			for _, c := range circleFixtures {
				assert.Equal(t, c.Ellipse().IntersectsRay(r), r.IntersectsCircle(c), fmt.Sprintf("%s → %s: ", r, c))
			}
		}
	})
}

func TestEllipse_IntersectsLine(t *testing.T) {
	ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)

	t.Run("passing through, whichever way it runs", func(t *testing.T) {
		assert.True(t, ellipse.IntersectsLine(Ln(Pt(-8.0, 0.0), Vec(1.0, 0.0))))
		assert.True(t, ellipse.IntersectsLine(Ln(Pt(-8.0, 0.0), Vec(-1.0, 0.0))))
	})
	t.Run("passing by", func(t *testing.T) {
		assert.False(t, ellipse.IntersectsLine(Ln(Pt(-8.0, 3.0), Vec(1.0, 0.0))))
	})
	t.Run("matches IntersectsCircle on the circle's Ellipse", func(t *testing.T) {
		for _, l := range lineFixtures {
			for _, c := range circleFixtures {
				assert.Equal(t, c.Ellipse().IntersectsLine(l), l.IntersectsCircle(c), fmt.Sprintf("%s → %s: ", l, c))
			}
		}
	})
}

func TestEllipse_IntersectsPolyline(t *testing.T) {
	ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)

	t.Run("a path whose last edge reaches the ellipse", func(t *testing.T) {
		assert.True(t, ellipse.IntersectsPolyline(PolLn([]Point[float64]{Pt(-6.0, 4.0), Pt(6.0, 4.0), Pt(0.0, 0.0)})))
	})
	t.Run("a closed path around the ellipse shares no point", func(t *testing.T) {
		assert.False(t, ellipse.IntersectsPolyline(Bx(Pt(-5.0, -3.0), Pt(5.0, 3.0)).Polygon().Polyline()))
	})
	testPathAsSegment(t, ellipseFixtures, Ellipse[float64].IntersectsPolyline, Ellipse[float64].IntersectsSegment)
}

func TestEllipse_IntersectsPolygon(t *testing.T) {
	ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)

	t.Run("an edge crossing the ellipse", func(t *testing.T) {
		assert.True(t, ellipse.IntersectsPolygon(Pol([]Point[float64]{Pt(3.0, -1.0), Pt(6.0, -1.0), Pt(6.0, 1.0), Pt(3.0, 1.0)})))
	})
	t.Run("one within the other", func(t *testing.T) {
		assert.True(t, ellipse.IntersectsPolygon(Pol([]Point[float64]{Pt(-5.0, -3.0), Pt(5.0, -3.0), Pt(5.0, 3.0), Pt(-5.0, 3.0)})))
		assert.True(t, ellipse.IntersectsPolygon(Pol([]Point[float64]{Pt(-1.0, -0.5), Pt(1.0, -0.5), Pt(0.0, 0.5)})))
	})
	t.Run("an ellipse in the notch of a polygon that is not convex", func(t *testing.T) {
		assert.False(t, Ell(Pt(4.5, 4.5), Sz(1.0, 0.8), 0).IntersectsPolygon(Pol(cornerVertices())))
	})
	t.Run("apart, and an empty polygon", func(t *testing.T) {
		assert.False(t, ellipse.IntersectsPolygon(Pol([]Point[float64]{Pt(5.0, -1.0), Pt(6.0, -1.0), Pt(6.0, 1.0), Pt(5.0, 1.0)})))
		assert.False(t, ellipse.IntersectsPolygon(Pol[float64](nil)))
	})
}

func TestEllipse_IntersectsRectangle(t *testing.T) {
	ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)

	t.Run("a corner within the ellipse", func(t *testing.T) {
		assert.True(t, ellipse.IntersectsRectangle(Rect(Pt(5.0, 0.0), Sz(2.0, 2.0), Pi/4)))
	})
	t.Run("apart", func(t *testing.T) {
		assert.False(t, ellipse.IntersectsRectangle(Rect(Pt(6.0, 0.0), Sz(2.0, 2.0), Pi/4)))
	})
}

func TestEllipse_IntersectsRegularPolygon(t *testing.T) {
	ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)

	t.Run("a polygon overlapping the ellipse", func(t *testing.T) {
		assert.True(t, ellipse.IntersectsRegularPolygon(RegPol(Pt(5.0, 0.0), SzU(1.5), 6, 0, 0)))
	})
	t.Run("apart, and an empty polygon", func(t *testing.T) {
		assert.False(t, ellipse.IntersectsRegularPolygon(RegPol(Pt(7.0, 0.0), SzU(1.5), 6, 0, 0)))
		assert.False(t, ellipse.IntersectsRegularPolygon(RegPol(Pt(0.0, 0.0), SzU(1.0), 0, 0, 0)))
	})
}

func TestEllipse_IntersectsBox(t *testing.T) {
	ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)

	t.Run("an edge crossing the ellipse", func(t *testing.T) {
		assert.True(t, ellipse.IntersectsBox(Bx(Pt(3.0, -1.0), Pt(5.0, 1.0))))
	})
	t.Run("one within the other", func(t *testing.T) {
		assert.True(t, ellipse.IntersectsBox(Bx(Pt(-5.0, -3.0), Pt(5.0, 3.0))))
		assert.True(t, ellipse.IntersectsBox(Bx(Pt(-1.0, -0.5), Pt(1.0, 0.5))))
	})
	t.Run("apart", func(t *testing.T) {
		assert.False(t, ellipse.IntersectsBox(Bx(Pt(4.5, -1.0), Pt(6.0, 1.0))))
	})
	t.Run("int touches on the lattice", func(t *testing.T) {
		ellipse := Ell(Pt(0, 0), Sz(4, 2), 0)

		assert.True(t, ellipse.IntersectsBox(Bx(Pt(4, -1), Pt(6, 1))))
		assert.False(t, ellipse.IntersectsBox(Bx(Pt(5, -1), Pt(6, 1))))
	})
}

func TestEllipse_IntersectionSegment(t *testing.T) {
	ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)

	t.Run("passing through gives both crossings from Start to End", func(t *testing.T) {
		geomtest.AssertVertices(t, ellipse.IntersectionSegment(Seg(Pt(-8.0, 0.0), Pt(8.0, 0.0))).AppendTo(nil), []Point[float64]{Pt(-4.0, 0.0), Pt(4.0, 0.0)})
		geomtest.AssertVertices(t, ellipse.IntersectionSegment(Seg(Pt(8.0, 1.6), Pt(-8.0, 1.6))).AppendTo(nil), []Point[float64]{Pt(2.4, 1.6), Pt(-2.4, 1.6)})
	})
	t.Run("a turned ellipse turns its crossings with it", func(t *testing.T) {
		geomtest.AssertVertices(t, Ell(Pt(1.0, 2.0), Sz(4.0, 2.0), Pi/2).IntersectionSegment(Seg(Pt(-5.0, 2.0), Pt(7.0, 2.0))).AppendTo(nil), []Point[float64]{Pt(-1.0, 2.0), Pt(3.0, 2.0)})
	})
	t.Run("an end inside gives the one crossing, and inside none", func(t *testing.T) {
		geomtest.AssertVertices(t, ellipse.IntersectionSegment(Seg(Pt(-8.0, 0.0), Pt(0.0, 0.0))).AppendTo(nil), []Point[float64]{Pt(-4.0, 0.0)})
		assert.True(t, ellipse.IntersectionSegment(Seg(Pt(-1.0, 0.5), Pt(1.0, -0.5))).IsEmpty())
	})
	t.Run("an endpoint on the boundary is one of the points", func(t *testing.T) {
		geomtest.AssertVertices(t, ellipse.IntersectionSegment(Seg(Pt(4.0, 0.0), Pt(9.0, 0.0))).AppendTo(nil), []Point[float64]{Pt(4.0, 0.0)})
		geomtest.AssertVertices(t, ellipse.IntersectionSegment(Seg(Pt(0.0, 0.0), Pt(4.0, 0.0))).AppendTo(nil), []Point[float64]{Pt(4.0, 0.0)})
		geomtest.AssertVertices(t, ellipse.IntersectionSegment(Seg(Pt(4.0, 0.0), Pt(-4.0, 0.0))).AppendTo(nil), []Point[float64]{Pt(4.0, 0.0), Pt(-4.0, 0.0)})
		geomtest.AssertVertices(t, ellipse.IntersectionSegment(Seg(Pt(-2.0, 0.0), Pt(-4.0, 0.0))).AppendTo(nil), []Point[float64]{Pt(-4.0, 0.0)})
		geomtest.AssertVertices(t, ellipse.IntersectionSegment(Seg(Pt(-8.0, 0.0), Pt(-4.0, 0.0))).AppendTo(nil), []Point[float64]{Pt(-4.0, 0.0)})
		geomtest.AssertVertices(t, ellipse.IntersectionSegment(Seg(Pt(4.0, 0.0), Pt(8.0, 0.0)).Reverse()).AppendTo(nil), []Point[float64]{Pt(4.0, 0.0)})
	})
	t.Run("a tangent is the point of contact, placed within the tolerance of the boundary", func(t *testing.T) {
		geomtest.AssertVertices(t, ellipse.IntersectionSegment(Seg(Pt(-5.0, 2.0), Pt(5.0, 2.0))).AppendTo(nil), []Point[float64]{Pt(0.0, 2.0)})
		geomtest.AssertVertices(t, ellipse.IntersectionSegment(Seg(Pt(-5.0, 2.0+1e-12), Pt(5.0, 2.0+1e-12))).AppendTo(nil), []Point[float64]{Pt(0.0, 2.0)})

		turned := Ell(Pt(0.0, 0.0), Sz(4.0, 1.0), Pi/4)
		touch := turned.Support(Vec(-1.0, 1.0))
		for _, offset := range []float64{0, 1e-12} {
			edge := Pt(touch.X-offset, touch.Y+offset)
			points := turned.IntersectionSegment(Seg(edge.Add(Vec(-3.0, -3.0)), edge.Add(Vec(3.0, 3.0))))

			assert.Equal(t, points.Count, 1)
			assert.True(t, turned.Contains(points.Items[0]), points.Items[0].String())
		}
	})
	t.Run("apart or of no length crosses nothing", func(t *testing.T) {
		assert.True(t, ellipse.IntersectionSegment(Seg(Pt(-8.0, 3.0), Pt(8.0, 3.0))).IsEmpty())
		assert.True(t, ellipse.IntersectionSegment(Seg(Pt(-8.0, 0.0), Pt(-8.0, 0.0))).IsEmpty())
		geomtest.AssertVertices(t, ellipse.IntersectionSegment(Seg(Pt(4.0, 0.0), Pt(4.0, 0.0))).AppendTo(nil), []Point[float64]{Pt(4.0, 0.0)})
	})
	t.Run("a degenerate ellipse is crossed as the segment of its other axis", func(t *testing.T) {
		flat := Ell(Pt(0.0, 0.0), Sz(4.0, 0.0), 0)

		geomtest.AssertVertices(t, flat.IntersectionSegment(Seg(Pt(0.0, -3.0), Pt(0.0, 3.0))).AppendTo(nil), []Point[float64]{Pt(0.0, 0.0)})
		geomtest.AssertVertices(t, flat.IntersectionSegment(Seg(Pt(-6.0, 0.0), Pt(6.0, 0.0))).AppendTo(nil), []Point[float64]{Pt(-4.0, 0.0), Pt(4.0, 0.0)})
		geomtest.AssertVertices(t, flat.IntersectionSegment(Seg(Pt(4.0+1e-12, -3.0), Pt(4.0+1e-12, 3.0))).AppendTo(nil), []Point[float64]{Pt(4.0, 0.0)})
		geomtest.AssertVertices(t, Ell(Pt(0.0, -4.0), Sz(2.0, 0.0), Pi/4).IntersectionSegment(Seg(Pt(2.0, -2.0), Pt(-2.0, -6.0))).AppendTo(nil), []Point[float64]{Pt(math.Sqrt2, -4+math.Sqrt2), Pt(-math.Sqrt2, -4-math.Sqrt2)})
		geomtest.AssertVertices(t, Ell(Pt(1.0, 1.0), Sz(0.0, 0.0), 0).IntersectionSegment(Seg(Pt(0.0, 0.0), Pt(2.0, 2.0))).AppendTo(nil), []Point[float64]{Pt(1.0, 1.0)})
		geomtest.AssertVertices(t, Ell(Pt(1.0, 1.0), Sz(0.0, 0.0), 0).IntersectionSegment(Seg(Pt(-1.0, 1.0), Pt(3.0, 1.0))).AppendTo(nil), []Point[float64]{Pt(1.0, 1.0)})
	})
	t.Run("a NaN coordinate crosses nothing", func(t *testing.T) {
		assert.True(t, ellipse.IntersectionSegment(Seg(Pt(math.NaN(), 0.0), Pt(8.0, 0.0))).IsEmpty())
	})
	t.Run("int rounds the crossings once", func(t *testing.T) {
		geomtest.AssertVertices(t, Ell(Pt(0, 0), Sz(4, 2), 0).IntersectionSegment(Seg(Pt(-10, 1), Pt(10, 1))).AppendTo(nil), []Point[int]{Pt(-3, 1), Pt(3, 1)})
		geomtest.AssertVertices(t, Ell(Pt(0, 0), Sz(4, 2), 0).IntersectionSegment(Seg(Pt(-10, 2), Pt(10, 2))).AppendTo(nil), []Point[int]{Pt(0, 2)})
	})
	t.Run("allocates nothing", func(t *testing.T) {
		through := Seg(Pt(-8.0, 1.0), Pt(8.0, 1.0))

		assert.Allocates(t, func() {
			sinkBool = ellipse.IntersectionSegment(through).IsEmpty()
		}, 0)
	})
	t.Run("matches IntersectionCircle on the circle's Ellipse", func(t *testing.T) {
		for _, s := range segmentFixtures {
			for _, c := range circleFixtures {
				geomtest.AssertVertices(t, c.Ellipse().IntersectionSegment(s).AppendTo(nil), s.IntersectionCircle(c).AppendTo(nil), fmt.Sprintf("%s → %s: ", s, c))
			}
		}
	})
	t.Run("every point lies on the segment and the boundary, in order and the same reversed", func(t *testing.T) {
		for _, e := range ellipseFixtures {
			for _, s := range ellipseCasts() {
				message := fmt.Sprintf("%s → %s: ", s, e)
				points := e.IntersectionSegment(s).AppendTo(nil)

				assertEllipseCrossings(t, s, points, s.IntersectsEllipse(e), e, message)
				assertReversed(t, points, e.IntersectionSegment(s.Reverse()).AppendTo(nil), message)
			}
		}
	})
}

func TestEllipse_IntersectionRay(t *testing.T) {
	ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)

	t.Run("passing through gives both crossings from Origin on", func(t *testing.T) {
		geomtest.AssertVertices(t, ellipse.IntersectionRay(Ry(Pt(8.0, 0.0), Vec(-1.0, 0.0))).AppendTo(nil), []Point[float64]{Pt(4.0, 0.0), Pt(-4.0, 0.0)})
		geomtest.AssertVertices(t, ellipse.IntersectionRay(Ry(Pt(0.0, 0.0), Vec(0.0, 1.0))).AppendTo(nil), []Point[float64]{Pt(0.0, 2.0)})
	})
	t.Run("matches IntersectionCircle on the circle's Ellipse", func(t *testing.T) {
		for _, r := range rayFixtures {
			for _, c := range circleFixtures {
				geomtest.AssertVertices(t, c.Ellipse().IntersectionRay(r).AppendTo(nil), r.IntersectionCircle(c).AppendTo(nil), fmt.Sprintf("%s → %s: ", r, c))
			}
		}
	})
	t.Run("every point lies on the ray and the boundary, and exists where IntersectsEllipse holds", func(t *testing.T) {
		for _, e := range ellipseFixtures {
			for _, r := range rayFixtures {
				assertEllipseCrossings(t, r, e.IntersectionRay(r).AppendTo(nil), r.IntersectsEllipse(e), e, fmt.Sprintf("%s → %s: ", r, e))
			}
		}
	})
}

func TestEllipse_IntersectionLine(t *testing.T) {
	ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)

	t.Run("passing through gives both crossings along the direction", func(t *testing.T) {
		geomtest.AssertVertices(t, ellipse.IntersectionLine(Ln(Pt(-8.0, 0.0), Vec(-1.0, 0.0))).AppendTo(nil), []Point[float64]{Pt(4.0, 0.0), Pt(-4.0, 0.0)})
		geomtest.AssertVertices(t, ellipse.IntersectionLine(Ln(Pt(9.0, 2.0), Vec(1.0, 0.0))).AppendTo(nil), []Point[float64]{Pt(0.0, 2.0)})
	})
	t.Run("matches IntersectionCircle on the circle's Ellipse", func(t *testing.T) {
		for _, l := range lineFixtures {
			for _, c := range circleFixtures {
				geomtest.AssertVertices(t, c.Ellipse().IntersectionLine(l).AppendTo(nil), l.IntersectionCircle(c).AppendTo(nil), fmt.Sprintf("%s → %s: ", l, c))
			}
		}
	})
	t.Run("every point lies on the line and the boundary, and exists where IntersectsEllipse holds", func(t *testing.T) {
		for _, e := range ellipseFixtures {
			for _, l := range lineFixtures {
				assertEllipseCrossings(t, l, e.IntersectionLine(l).AppendTo(nil), l.IntersectsEllipse(e), e, fmt.Sprintf("%s → %s: ", l, e))
			}
		}
	})
}

func TestEllipse_IntersectionPolyline(t *testing.T) {
	t.Run("mirrors Polyline.IntersectionEllipse", func(t *testing.T) {
		for _, e := range ellipseFixtures {
			for _, q := range polylineFixtures() {
				geomtest.AssertVertices(t, e.IntersectionPolyline(q), q.IntersectionEllipse(e), fmt.Sprintf("%s → %s: ", e, q))
			}
		}
	})
}

func TestEllipse_CollideCircle(t *testing.T) {
	testCollide(t, Ellipse[float64].CollideCircle, ellipseFixtures, circleFixtures)
}

func TestEllipse_CollideEllipse(t *testing.T) {
	testCollide(t, Ellipse[float64].CollideEllipse, ellipseFixtures, ellipseFixtures)
}

func TestEllipse_CollideCapsule(t *testing.T) {
	testCollide(t, Ellipse[float64].CollideCapsule, ellipseFixtures, capsuleFixtures)
}

func TestEllipse_CollideSector(t *testing.T) {
	testCollide(t, Ellipse[float64].CollideSector, ellipseFixtures, sectorFixtures())
}

func TestEllipse_CollideSegment(t *testing.T) {
	testCollide(t, Ellipse[float64].CollideSegment, ellipseFixtures, segmentFixtures)
}

func TestEllipse_CollidePolygon(t *testing.T) {
	testCollide(t, Ellipse[float64].CollidePolygon, ellipseFixtures, polygonFixtures())
}

func TestEllipse_CollideRectangle(t *testing.T) {
	testCollide(t, Ellipse[float64].CollideRectangle, ellipseFixtures, rectFixtures)
}

func TestEllipse_CollideRegularPolygon(t *testing.T) {
	testCollide(t, Ellipse[float64].CollideRegularPolygon, ellipseFixtures, regularPolygonFixtures)
}

func TestEllipse_CollideBox(t *testing.T) {
	testCollide(t, Ellipse[float64].CollideBox, ellipseFixtures, boxFixtures)
}

func TestEllipse_Equal(t *testing.T) {
	t.Run("equal", func(t *testing.T) {
		assert.True(t, Ell(Pt(1.0, 2.0), Sz(10.0, 4.0), 0.5).Equal(Ell(Pt(1.0, 2.0), Sz(10.0, 4.0), 0.5)))
	})
	t.Run("a full turn does not matter", func(t *testing.T) {
		assert.True(t, Ell(Pt(1.0, 2.0), Sz(10.0, 4.0), 0.5).Equal(Ell(Pt(1.0, 2.0), Sz(10.0, 4.0), 0.5+2*Pi)))
	})
	t.Run("two circles of different angles are different values", func(t *testing.T) {
		assert.False(t, Ell(Pt(1.0, 2.0), SzU(4.0), 0).Equal(Ell(Pt(1.0, 2.0), SzU(4.0), 1.0)))
	})
	t.Run("a different size", func(t *testing.T) {
		assert.False(t, Ell(Pt(1.0, 2.0), Sz(10.0, 4.0), 0).Equal(Ell(Pt(1.0, 2.0), Sz(10.0, 5.0), 0)))
	})
}

func TestEllipse_IsZero(t *testing.T) {
	t.Run("zero", func(t *testing.T) {
		assert.True(t, Ellipse[int]{}.IsZero())
	})
	t.Run("a size makes it non-zero", func(t *testing.T) {
		assert.False(t, Ell(Pt(0, 0), Sz(1, 0), 0).IsZero())
	})
	t.Run("within delta", func(t *testing.T) {
		assert.True(t, Ell(Pt(0.0, 0.0000001), Sz(0.0, 0.0), 0).IsZero())
	})
}

func TestEllipse_IsAligned(t *testing.T) {
	t.Run("aligned", func(t *testing.T) {
		assert.True(t, Ell(Pt(1.0, 2.0), Sz(10.0, 4.0), 0).IsAligned())
	})
	t.Run("turned", func(t *testing.T) {
		assert.False(t, Ell(Pt(1.0, 2.0), Sz(10.0, 4.0), 1e-9).IsAligned())
	})
}

func TestEllipse_IsCircle(t *testing.T) {
	t.Run("equal semi-axes", func(t *testing.T) {
		assert.True(t, Ell(Pt(1.0, 2.0), SzU(4.0), 1.0).IsCircle())
	})
	t.Run("different semi-axes", func(t *testing.T) {
		assert.False(t, Ell(Pt(1.0, 2.0), Sz(4.0, 3.0), 0).IsCircle())
	})
}

func TestEllipse_Circle(t *testing.T) {
	t.Run("a circle converts exactly", func(t *testing.T) {
		geomtest.AssertCircle(t, Ell(Pt(1, 2), SzU(4), 1.0).Circle(), Circ(Pt(1, 2), 4))
	})
	t.Run("an ellipse gives the circle around it", func(t *testing.T) {
		geomtest.AssertCircle(t, Ell(Pt(1, 2), Sz(4, 3), 0).Circle(), Circ(Pt(1, 2), 4))
		geomtest.AssertCircle(t, Ell(Pt(1, 2), Sz(3, 4), 1.0).Circle(), Circ(Pt(1, 2), 4))
	})
}

func TestEllipse_Polygon(t *testing.T) {
	t.Run("equal steps of the parameter from the end of the width semi-axis", func(t *testing.T) {
		geomtest.AssertPolygon(t, Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0).Polygon(1.5), Pol([]Point[float64]{Pt(4.0, 0.0), Pt(0.0, 2.0), Pt(-4.0, 0.0), Pt(0.0, -2.0)}))
		geomtest.AssertPolygon(t, Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0).Polygon(-1.5), Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0).Polygon(1.5))
	})
	t.Run("turned with the ellipse", func(t *testing.T) {
		geomtest.AssertPolygon(t, Ell(Pt(1.0, 1.0), Sz(4.0, 2.0), Pi/2).Polygon(1.5), Pol([]Point[float64]{Pt(1.0, 5.0), Pt(-1.0, 1.0), Pt(1.0, -3.0), Pt(3.0, 1.0)}))
	})
	t.Run("a circle is flattened as the circle", func(t *testing.T) {
		geomtest.AssertPolygon(t, Circ(Pt(1.0, 2.0), 5.0).Ellipse().Polygon(0.1), Circ(Pt(1.0, 2.0), 5.0).Polygon(0.1))
	})
	t.Run("never fewer than three, a thousand at most", func(t *testing.T) {
		assert.Length(t, Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0).Polygon(100).Points, 3)
		assert.Length(t, Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0).Polygon(0).Points, 1024)
	})
	t.Run("int rounds the vertices, and no extent gives the center", func(t *testing.T) {
		geomtest.AssertPolygon(t, Ell(Pt(1, 2), Sz(4, 2), 0).Polygon(1.5), Pol([]Point[int]{Pt(5, 2), Pt(1, 4), Pt(-3, 2), Pt(1, 0)}))
		geomtest.AssertPolygon(t, Ell(Pt(0, 0), Sz(1, 1), 0).Polygon(0.02), Pol([]Point[int]{Pt(1, 0), Pt(1, 1), Pt(0, 1), Pt(-1, 1), Pt(-1, 0), Pt(-1, -1), Pt(0, -1), Pt(1, -1)}))
		geomtest.AssertPolygon(t, Ell(Pt(1, 2), Sz(0, 0), 0).Polygon(1), Pol([]Point[int]{Pt(1, 2)}))
	})
	t.Run("the vertices lie on the boundary, the edges within the tolerance of it, wound as a rectangle", func(t *testing.T) {
		for _, e := range ellipseFixtures {
			for _, tolerance := range []float64{0.01, 0.25} {
				polygon := e.Polygon(tolerance)
				message := fmt.Sprintf("%s ±%v: ", e, tolerance)

				if e.Radius.Area() == 0 {
					continue
				}

				for vertex := range polygon.Vertices() {
					assert.True(t, e.Contains(vertex), message+vertex.String())
					assert.True(t, EqualDelta(boundaryGap(e, vertex), 0, 1e-9), message+vertex.String())
				}

				for edge := range polygon.Edges() {
					assert.True(t, LessOrEqual(boundaryGap(e, edge.Midpoint()), tolerance), message+edge.String())
				}

				assert.Equal(t, polygon.Winding(), WindingClockwise, message)
			}
		}
	})
}

func TestEllipse_AppendPolygon(t *testing.T) {
	t.Run("appends after the points already there", func(t *testing.T) {
		geomtest.AssertVertices(t, Ell(Pt(0, 0), Sz(4, 2), 0).AppendPolygon([]Point[int]{Pt(9, 9)}, 1.5), []Point[int]{Pt(9, 9), Pt(4, 0), Pt(0, 2), Pt(-4, 0), Pt(0, -2)})
	})
	t.Run("allocates once, and nothing into a buffer with room", func(t *testing.T) {
		ellipse := Ell(Pt(0, 0), Sz(50, 30), 0.5)
		buffer := make([]Point[int], 0, 64)

		assert.Allocates(t, func() {
			sinkPoints = ellipse.Polygon(1).Points
		}, 1)
		assert.Allocates(t, func() {
			sinkPoints = ellipse.AppendPolygon(buffer[:0], 1)
		}, 0)
	})
}

func TestEllipse_RegularPolygon(t *testing.T) {
	e := Ell(Pt(1.0, 2.0), Sz(10.0, 4.0), Pi/6)

	t.Run("the same center, semi-axes and angle", func(t *testing.T) {
		geomtest.AssertRegularPolygon(t, e.RegularPolygon(6, OrientationPointyTop), RegPol(Pt(1.0, 2.0), Sz(10.0, 4.0), 6, Pi/6, 3*Pi/2))
	})
	t.Run("the orientation places the first vertex before the stretch", func(t *testing.T) {
		geomtest.AssertRegularPolygon(t, e.RegularPolygon(6, OrientationFlatTop), RegularPolygonWithOrientation(Pt(1.0, 2.0), Sz(10.0, 4.0), 6, OrientationFlatTop).Rotate(Pi/6))
		for vertex := range Ell(Pt(1.0, 2.0), Sz(10.0, 4.0), 0).RegularPolygon(4, OrientationPointyTop).Vertices() {
			geomtest.AssertPoint(t, vertex, Pt(1.0, -2.0))

			break
		}
	})
	t.Run("an orientation that is neither panics", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			e.RegularPolygon(6, OrientationNone)
		}, ErrUnknownOrientation)
	})
	t.Run("every vertex lies on the boundary", func(t *testing.T) {
		for vertex := range e.RegularPolygon(7, OrientationPointyTop).Vertices() {
			geomtest.AssertNumber(t, e.DistanceTo(vertex), 0.0, fmt.Sprintf("%s: ", vertex))
		}
	})
	t.Run("the polygon is inside the ellipse", func(t *testing.T) {
		for edge := range e.RegularPolygon(7, OrientationPointyTop).Edges() {
			assert.True(t, e.Contains(edge.Midpoint()), fmt.Sprintf("%s: ", edge))
		}
	})
	t.Run("fewer than one vertex is empty", func(t *testing.T) {
		assert.True(t, e.RegularPolygon(0, OrientationPointyTop).IsEmpty())
	})
	t.Run("it round-trips through Ellipse", func(t *testing.T) {
		geomtest.AssertEllipse(t, e.RegularPolygon(6, OrientationFlatTop).Ellipse(), e)
	})
}

func TestEllipse_Matrix(t *testing.T) {
	t.Run("maps onto the rectangle around the ellipse", func(t *testing.T) {
		geomtest.AssertMatrix(t, Ell(Pt(1.0, 2.0), Sz(3.0, 1.0), 0).Matrix(), Mat(6.0, 0, 1, 0, 2, 2))
	})
	t.Run("turns with it", func(t *testing.T) {
		m := Ell(Pt(1.0, 2.0), Sz(3.0, 1.0), Pi/2).Matrix()

		geomtest.AssertPoint(t, Pt(0.5, 0.0).Transform(m), Pt(1.0, 5.0))
		geomtest.AssertPoint(t, Pt(0.0, 0.5).Transform(m), Pt(0.0, 2.0))
	})
	t.Run("frames the ellipse", func(t *testing.T) {
		for _, ellipse := range ellipseFixtures {
			assertFrame(t, ellipse, ellipse.Matrix(), ellipse.String())
		}
	})
}

func TestEllipse_Cast(t *testing.T) {
	e := Ell(Pt(1.5, -2.5), Sz(3.5, 1.5), 1.0)

	t.Run("matches Int and Float", func(t *testing.T) {
		geomtest.AssertEllipse(t, e.Cast[int](), e.Int())
		geomtest.AssertEllipse(t, e.Cast[float64](), e.Float())
	})
	t.Run("a type the other conversions cannot name", func(t *testing.T) {
		geomtest.AssertEllipse(t, e.Cast[int8](), Ell(Pt[int8](2, -3), Sz[int8](4, 2), 1.0))
	})
}

func TestEllipse_Int(t *testing.T) {
	t.Run("int is a no-op", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ell(Pt(1, 2), Sz(10, 4), 0).Int(), Ell(Pt(1, 2), Sz(10, 4), 0))
	})
	t.Run("float rounds and keeps the angle", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ell(Pt(0.6, -0.25), Sz(1.2, 0.5), 1.0).Int(), Ell(Pt(1, 0), Sz(1, 1), 1.0))
	})
}

func TestEllipse_Float(t *testing.T) {
	t.Run("int widens", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ell(Pt(1, 2), Sz(10, 4), 0).Float(), Ell(Pt(1.0, 2.0), Sz(10.0, 4.0), 0))
	})
	t.Run("float is a no-op", func(t *testing.T) {
		geomtest.AssertEllipse(t, Ell(Pt(0.6, -0.25), Sz(1.2, 0.5), 0).Float(), Ell(Pt(0.6, -0.25), Sz(1.2, 0.5), 0))
	})
}

func TestEllipse_String(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		assert.Equal(t, Ell(Pt(10, 16), Sz(5, 2), 0).String(), "Ell((10,16);5x2)")
	})
	t.Run("float", func(t *testing.T) {
		assert.Equal(t, Ell(Pt(100, -34.0000115), Sz(0.2, 0.1), 0).String(), "Ell((100.00,-34.00);0.20x0.10)")
	})
	t.Run("a turned ellipse carries its angle", func(t *testing.T) {
		assert.Equal(t, Ell(Pt(10, 16), Sz(5, 2), 1.5).String(), "Ell((10,16);5x2;1.50)")
	})
	t.Run("allocates the string alone", func(t *testing.T) {
		assertStringAllocation(t, Ell(Pt(10, 16), Sz(5, 2), 1.5).String)
	})
}

func TestEllipse_JSON(t *testing.T) {
	t.Run("int wire format", func(t *testing.T) {
		assert.JSON(t, Ell(Pt(10, 16), Sz(12, 4), 0), `{"x":10,"y":16,"w":12,"h":4}`)

		var e Ellipse[int]
		assert.NoError(t, json.Unmarshal([]byte(`{"x":10,"y":16,"w":12,"h":4}`), &e))
		geomtest.AssertEllipse(t, e, Ell(Pt(10, 16), Sz(12, 4), 0))
	})
	t.Run("a turned ellipse carries its angle", func(t *testing.T) {
		assert.JSON(t, Ell(Pt(10, 16), Sz(12, 4), 1.5), `{"x":10,"y":16,"w":12,"h":4,"a":1.5}`)
	})
	t.Run("round-trip", func(t *testing.T) {
		for _, ellipse := range ellipseFixtures {
			data, err := json.Marshal(ellipse)
			assert.NoError(t, err)

			var decoded Ellipse[float64]
			assert.NoError(t, json.Unmarshal(data, &decoded))
			assert.Equal(t, decoded, ellipse)
		}
	})
}

func TestEllipse_Properties(t *testing.T) {
	t.Run("area follows the semi-axes", func(t *testing.T) {
		for _, e := range ellipseFixtures {
			geomtest.AssertNumber(t, e.Area(), Pi*e.Radius.Width*e.Radius.Height, fmt.Sprintf("%s: ", e))
		}
	})
	t.Run("the perimeter is between the axes and the circle around them", func(t *testing.T) {
		// the true bounds, up to the part in a thousand Ramanujan's approximation loses
		// on the degenerate ellipse, where it is loosest
		for _, e := range ellipseFixtures {
			major := float64(e.SemiMajor())

			assert.GreaterOrEqual(t, e.Perimeter(), 4*major*(1-1e-3), fmt.Sprintf("%s: ", e))
			assert.LessOrEqual(t, e.Perimeter(), 2*Pi*major+Delta, fmt.Sprintf("%s: ", e))
		}
	})
	t.Run("every anchor is on the boundary in its direction", func(t *testing.T) {
		for _, e := range ellipseFixtures {
			for _, direction := range Directions() {
				anchor := e.Anchor(direction)

				geomtest.AssertNumber(t, e.DistanceTo(anchor), 0.0, fmt.Sprintf("%s → %s: ", e, direction))
				assert.True(t, e.Bounds().Contains(anchor), fmt.Sprintf("%s → %s: ", e, direction))
				if e.SemiMinor() > 0 {
					geomtest.AssertAngle(t, e.Center.AngleTo(anchor), e.Angle+direction.Angle(), fmt.Sprintf("%s → %s: ", e, direction))
				}
			}
		}
	})
	t.Run("the boundary is contained and its bounds hold it", func(t *testing.T) {
		for _, e := range ellipseFixtures {
			for i := range 16 {
				point := boundaryAt(e, float64(i)*Pi/8)

				assert.True(t, e.Contains(point), fmt.Sprintf("%s → %s: ", e, point))
				assert.True(t, e.Bounds().Contains(point), fmt.Sprintf("%s → %s: ", e, point))
			}
		}
	})
	t.Run("the focal distances of a boundary point sum to the major axis", func(t *testing.T) {
		for _, e := range ellipseFixtures {
			a, b := e.Foci()

			for i := range 16 {
				point := boundaryAt(e, float64(i)*Pi/8)

				geomtest.AssertNumber(t, point.DistanceTo(a)+point.DistanceTo(b), 2*float64(e.SemiMajor()), fmt.Sprintf("%s → %s: ", e, point))
			}
		}
	})
	t.Run("distance is zero exactly where contains holds", func(t *testing.T) {
		for _, e := range ellipseFixtures {
			for _, point := range pointFixtures {
				assert.Equal(t, e.DistanceTo(point) == 0, e.Contains(point), fmt.Sprintf("%s → %s: ", e, point))
			}
		}
	})
	t.Run("the turn does not change the distance to a point turned with it", func(t *testing.T) {
		for _, e := range ellipseFixtures {
			for _, point := range pointFixtures {
				turned := point.RotateAround(e.Center, Pi/3)

				geomtest.AssertNumber(t, e.Rotate(Pi/3).DistanceTo(turned), e.DistanceTo(point), fmt.Sprintf("%s → %s: ", e, point))
			}
		}
	})
	t.Run("lerp ends on the two ellipses", func(t *testing.T) {
		for _, a := range ellipseFixtures {
			for _, b := range ellipseFixtures {
				geomtest.AssertEllipse(t, a.Lerp(b, 0), a, fmt.Sprintf("%s -> %s: ", a, b))
				geomtest.AssertEllipse(t, a.Lerp(b, 1), b, fmt.Sprintf("%s -> %s: ", a, b))
			}
		}
	})
	t.Run("scale and unscale are inverse", func(t *testing.T) {
		for _, e := range ellipseFixtures {
			for _, factor := range []float64{0.5, 1, 2.5, -3} {
				geomtest.AssertEllipse(t, e.Scale(factor).Unscale(factor), e, fmt.Sprintf("%s ×%v: ", e, factor))
			}
		}
	})
	t.Run("a full turn is the same ellipse", func(t *testing.T) {
		for _, e := range ellipseFixtures {
			geomtest.AssertEllipse(t, e.Rotate(2*Pi), e, fmt.Sprintf("%s: ", e))
		}
	})
	t.Run("the identity transform leaves the ellipse", func(t *testing.T) {
		for _, e := range ellipseFixtures {
			geomtest.AssertEllipse(t, e.Transform(IdentityMatrix[float64]()), e.Canonical(), fmt.Sprintf("%s: ", e))
		}
	})
	t.Run("grow and shrink are inverse above zero", func(t *testing.T) {
		for _, e := range ellipseFixtures {
			if e.SemiMinor() < 1 {
				continue // shrink clamps to zero, so the growth is not recoverable
			}

			geomtest.AssertEllipse(t, e.Grow(1).Shrink(1), e, fmt.Sprintf("%s: ", e))
		}
	})
	t.Run("the circle around holds the boundary", func(t *testing.T) {
		for _, e := range ellipseFixtures {
			around := e.Circle()

			for i := range 16 {
				point := boundaryAt(e, float64(i)*Pi/8)

				assert.True(t, around.Contains(point), fmt.Sprintf("%s → %s: ", e, point))
			}
		}
	})
	t.Run("the polygon lies within the ellipse, on its boundary", func(t *testing.T) {
		for _, e := range ellipseFixtures {
			for _, n := range []int{3, 5, 8, 32} {
				polygon := e.RegularPolygon(n, OrientationPointyTop)

				for vertex := range polygon.Vertices() {
					geomtest.AssertNumber(t, e.DistanceTo(vertex), 0.0, fmt.Sprintf("%s ×%d → %s: ", e, n, vertex))
				}

				for edge := range polygon.Edges() {
					assert.True(t, e.Contains(edge.Midpoint()), fmt.Sprintf("%s ×%d → %s: ", e, n, edge))
				}
			}
		}
	})
	t.Run("scaling by the apothem ratio puts the polygon about the ellipse", func(t *testing.T) {
		for _, e := range ellipseFixtures {
			for _, n := range []int{3, 5, 8, 32} {
				around := e.Scale(1/math.Cos(Pi/float64(n))).RegularPolygon(n, OrientationPointyTop)

				for edge := range around.Edges() {
					geomtest.AssertNumber(t, e.DistanceTo(edge.Midpoint()), 0.0, fmt.Sprintf("%s ×%d → %s: ", e, n, edge))
				}
			}
		}
	})
	t.Run("the polygon round-trips through the ellipse", func(t *testing.T) {
		for _, e := range ellipseFixtures {
			geomtest.AssertEllipse(t, e.RegularPolygon(6, OrientationFlatTop).Ellipse(), e, fmt.Sprintf("%s: ", e))
		}
	})
	t.Run("a circle answers as the circle of the same radius", func(t *testing.T) {
		for _, c := range circleFixtures {
			e := c.Ellipse()

			for _, point := range pointFixtures {
				assert.Equal(t, e.Contains(point), c.Contains(point), fmt.Sprintf("%s → %s: ", e, point))
				geomtest.AssertNumber(t, e.DistanceTo(point), c.DistanceTo(point), fmt.Sprintf("%s → %s: ", e, point))
			}
		}
	})
}

func TestEllipse_Immutable(t *testing.T) {
	e := Ell(Pt(1, 2), Sz(10, 4), 0)

	e.Translate(Vec(3, -2))
	e.MoveTo(Pt(4, 3))
	e.Scale(2)
	e.Resize(Sz(1, 1))
	e.Grow(1)
	e.Shrink(2)
	e.Rotate(1)

	geomtest.AssertEllipse(t, e, Ell(Pt(1, 2), Sz(10, 4), 0))
}

func ExampleEll() {
	fmt.Println(Ell(Pt(10, 16), Sz(5, 2), 0))
	// Output: Ell((10,16);5x2)
}

// assertTransformed checks that the Transform of the ellipse is its image under the matrix: the
// matrix takes points around the boundary into it, and its inverse takes points around the
// boundary of the Transform back into the ellipse, so each holds the other, and the center
// lands on the center.
func assertTransformed(t *testing.T, e Ellipse[float64], m Matrix[float64], message string) {
	t.Helper()

	transformed, inverse := e.Transform(m), m.Inverse()

	geomtest.AssertPoint(t, transformed.Center, e.Center.Transform(m), message)
	for i := range 16 {
		forward := boundaryAt(e, float64(i)*Pi/8).Transform(m)
		back := boundaryAt(transformed, float64(i)*Pi/8).Transform(inverse)

		assert.True(t, transformed.Contains(forward), message+forward.String()+" into the transform: ")
		assert.True(t, e.Contains(back), message+back.String()+" back into the ellipse: ")
	}
}

// boundaryGap returns how far the point lies from the boundary of the ellipse along the ray
// from its center, which is no less than its distance to the boundary.
func boundaryGap(e Ellipse[float64], point Point[float64]) float64 {
	offset := point.Subtract(e.Center).Rotate(-e.Angle)
	scaled := Vec(offset.X/e.Radius.Width, offset.Y/e.Radius.Height)

	return math.Abs(offset.Length() * (1/scaled.Length() - 1))
}

// boundaryAt returns the point of the ellipse boundary at the parameter.
func boundaryAt(e Ellipse[float64], parameter float64) Point[float64] {
	return e.Center.Add(VectorFromAngleSize(parameter, e.Radius).Rotate(e.Angle))
}

// ellipseFixtures span the degenerate, circular, turned and off-origin cases.
var ellipseFixtures = []Ellipse[float64]{
	Ell(Pt(0.0, 0.0), Sz(0.0, 0.0), 0),
	Ell(Pt(0.0, 0.0), SzU(1.0), 0),
	Ell(Pt(1.0, 2.0), Sz(10.0, 4.0), 0),
	Ell(Pt(1.0, 2.0), Sz(10.0, 4.0), Pi/6),
	Ell(Pt(-3.5, 0.25), Sz(2.0, 7.0), Pi/2),
	Ell(Pt(12.5, -0.1), Sz(3.0, 0.0), 1.0),
}
