package benchmarks

import (
	"math"
	"testing"

	"github.com/jakecoffman/cp/v2"
	"github.com/setanarut/coll"
	"github.com/solarlune/resolv"

	"github.com/gravitton/assert"
	geom "github.com/gravitton/geometry"
)

func TestCollide(t *testing.T) {
	testImplementations(t, collideInputs, assertDepth)
}

func BenchmarkCollide(b *testing.B) {
	benchmarkImplementations(b, collideInputs)
}

func assertDepth(t *testing.T, got, want float64) {
	t.Helper()

	assert.EqualDelta(t, got, want, 1e-6*want, "depth: ")
}

func collideBoxBox() []implementation[float64] {
	a, b := collBox(slab), collBox(crate)

	return []implementation[float64]{
		measured(gravittonGeometry, func() (float64, bool) {
			contact, ok := slab.CollideBox(crate)
			return contact.Depth, ok
		}),
		cpCollision(cpPolygon(corners(slab)), cpPolygon(corners(crate))),
		resolvCollision(resolvPolygon(corners(slab)), resolvPolygon(corners(crate))),
		measured(setanarutColl, func() (float64, bool) {
			var hit coll.Hit
			ok := coll.BoxBoxOverlap(a, b, &hit)
			return hit.Data, ok
		}),
	}
}

func collideBoxCircle() []implementation[float64] {
	rect, circle := pixelRect(slab), pixelCircle(ball)
	a, b := collBox(slab), collCircle(ball)

	return []implementation[float64]{
		measured(gravittonGeometry, func() (float64, bool) {
			contact, ok := slab.CollideCircle(ball)
			return contact.Depth, ok
		}),
		measured(gopxlPixel, func() (float64, bool) {
			push := circle.IntersectRect(rect)
			return push.Len(), push.Len() > 0
		}),
		cpCollision(cpPolygon(corners(slab)), cpCircle(ball)),
		resolvCollision(resolvPolygon(corners(slab)), resolvCircle(ball)),
		measured(setanarutColl, func() (float64, bool) {
			var hit coll.Hit
			ok := coll.BoxCircleOverlap(a, b, &hit)
			return hit.Data, ok
		}),
	}
}

func collidePolygonCircle() []implementation[float64] {
	polygon, circle := geom.Pol(octagon), pebble

	return []implementation[float64]{
		measured(gravittonGeometry, func() (float64, bool) {
			contact, ok := polygon.CollideCircle(circle)
			return contact.Depth, ok
		}),
		cpCollision(cpPolygon(octagon), cpCircle(circle)),
		resolvCollision(resolvPolygon(octagon), resolvCircle(circle)),
	}
}

func collidePolygonPolygon() []implementation[float64] {
	a, b := geom.Pol(octagon), geom.Pol(turned)

	return []implementation[float64]{
		measured(gravittonGeometry, func() (float64, bool) {
			contact, ok := a.CollidePolygon(b)
			return contact.Depth, ok
		}),
		cpCollision(cpPolygon(octagon), cpPolygon(turned)),
		resolvCollision(resolvPolygon(octagon), resolvPolygon(turned)),
	}
}

func cpCollision(a, b *cp.Shape) implementation[float64] {
	return measured(jakecoffmanCp, func() (float64, bool) {
		set := cp.ShapesCollide(a, b)
		depth := 0.0
		for i := range set.Count {
			depth = max(depth, math.Abs(set.Points[i].Distance))
		}
		return depth, set.Count > 0
	})
}

func resolvCollision(a, b resolv.IShape) implementation[float64] {
	return measured(solarluneResolv, func() (float64, bool) {
		set := a.Intersection(b)
		return set.MTV.Magnitude(), !set.IsEmpty()
	})
}

var (
	slab    = geom.Bx(geom.Pt(0.0, 0.0), geom.Pt(4.0, 2.0))
	crate   = geom.Bx(geom.Pt(3.5, 0.5), geom.Pt(6.0, 4.0))
	ball    = geom.Circ(geom.Pt(4.5, 2.4), 1.0)
	pebble  = geom.Circ(geom.Pt(2.5, 0.5), 1.0)
	octagon = regular(geom.Pt(0.0, 0.0), 2, 0, 8)
	turned  = regular(geom.Pt(3.2, 0.4), 2, math.Pi/8, 8)

	collideInputs = []input[float64]{
		{"box-box", collideBoxBox},
		{"box-circle", collideBoxCircle},
		{"polygon-circle", collidePolygonCircle},
		{"polygon-polygon", collidePolygonPolygon},
	}
)
