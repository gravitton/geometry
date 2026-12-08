package benchmarks

import (
	"testing"

	"github.com/gopxl/pixel/v2"
	"github.com/jakecoffman/cp/v2"
	"github.com/setanarut/coll"

	"github.com/gravitton/assert"
	geom "github.com/gravitton/geometry"
)

func TestHit(t *testing.T) {
	testImplementations(t, hitInputs, assertFraction)
}

func BenchmarkHit(b *testing.B) {
	benchmarkImplementations(b, hitInputs)
}

func assertFraction(t *testing.T, got, want float64) {
	t.Helper()

	assert.EqualDelta(t, got, want, 1e-12, "fraction: ")
}

func hitBox() []implementation[float64] {
	target, rect := geom.Bx(geom.Pt(-2.0, -2.0), geom.Pt(2.0, 2.0)), pixelRect(geom.Bx(geom.Pt(-2.0, -2.0), geom.Pt(2.0, 2.0)))

	return []implementation[float64]{
		measured(gravittonGeometry, func() (float64, bool) {
			hit, ok := ray.HitBox(target)
			return hit.Fraction, ok
		}),
		measured(gopxlPixel, func() (float64, bool) {
			return firstFraction(rect.IntersectionPoints(pixelRay))
		}),
		cpCast(cpPolygon(corners(target))),
	}
}

func hitCircle() []implementation[float64] {
	target := geom.Circ(geom.Pt(0.0, 0.0), 2.0)
	circle, segment, collTarget := pixelCircle(target), coll.NewSegment(ray.Start.X, ray.Start.Y, ray.End.X, ray.End.Y), collCircle(target)

	return []implementation[float64]{
		measured(gravittonGeometry, func() (float64, bool) {
			hit, ok := ray.HitCircle(target)
			return hit.Fraction, ok
		}),
		measured(gopxlPixel, func() (float64, bool) {
			return firstFraction(circle.IntersectionPoints(pixelRay))
		}),
		cpCast(cpCircle(target)),
		measured(setanarutColl, func() (float64, bool) {
			points := coll.SegmentCircleOverlap(segment, collTarget)
			if len(points) == 0 {
				return 0, false
			}
			first := min(fraction(geom.Pt(points[0].X, points[0].Y)), fraction(geom.Pt(points[len(points)-1].X, points[len(points)-1].Y)))
			return first, true
		}),
	}
}

func hitPolygon() []implementation[float64] {
	target := geom.Pol(octagon)

	return []implementation[float64]{
		measured(gravittonGeometry, func() (float64, bool) {
			hit, ok := ray.HitPolygon(target)
			return hit.Fraction, ok
		}),
		cpCast(cpPolygon(octagon)),
	}
}

func cpCast(shape *cp.Shape) implementation[float64] {
	start, end := cpVector(ray.Start), cpVector(ray.End)

	return measured(jakecoffmanCp, func() (float64, bool) {
		var info cp.SegmentQueryInfo
		ok := shape.SegmentQuery(start, end, 0, &info)
		return info.Alpha, ok
	})
}

func firstFraction(points []pixel.Vec) (float64, bool) {
	if len(points) == 0 {
		return 0, false
	}

	return fraction(geom.Pt(points[0].X, points[0].Y)), true
}

func fraction(at point) float64 {
	return at.Subtract(ray.Start).Dot(ray.Vector()) / ray.Vector().LengthSquared()
}

var (
	ray      = geom.Seg(geom.Pt(-10.0, 0.7), geom.Pt(10.0, 1.3))
	pixelRay = pixel.L(pixelVector(ray.Start), pixelVector(ray.End))

	hitInputs = []input[float64]{
		{"box", hitBox},
		{"circle", hitCircle},
		{"polygon", hitPolygon},
	}
)
