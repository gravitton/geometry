package benchmarks

import (
	"testing"

	"github.com/setanarut/coll"
	"github.com/setanarut/v"

	"github.com/gravitton/assert"
	geom "github.com/gravitton/geometry"
)

func TestSweep(t *testing.T) {
	testImplementations(t, sweepInputs, assertTime)
}

func BenchmarkSweep(b *testing.B) {
	benchmarkImplementations(b, sweepInputs)
}

func assertTime(t *testing.T, got, want float64) {
	t.Helper()

	assert.EqualDelta(t, got, want, 1e-7, "fraction: ")
}

func sweepBoxBox() []implementation[float64] {
	static, moving, delta := collBox(wall), collBox(mover), collVector(motion)

	return []implementation[float64]{
		measured(gravittonGeometry, func() (float64, bool) {
			hit, ok := geom.Sweep(mover, motion, wall)
			return hit.Fraction, ok
		}),
		measured(setanarutColl, func() (float64, bool) {
			var hit coll.Hit
			ok := coll.BoxBoxSweep1(static, moving, delta, &hit)
			return hit.Data, ok
		}),
	}
}

func sweepCircleCircle() []implementation[float64] {
	moving, target, delta := collCircle(puck), collCircle(post), collVector(motion)

	return []implementation[float64]{
		measured(gravittonGeometry, func() (float64, bool) {
			hit, ok := geom.Sweep(puck, motion, post)
			return hit.Fraction, ok
		}),
		measured(setanarutColl, func() (float64, bool) {
			var hit coll.Hit
			ok := coll.CircleCircleSweep2(moving, target, delta, v.Vec{}, &hit)
			return hit.Data, ok
		}),
	}
}

var (
	mover  = geom.Bx(geom.Pt(0.0, 0.0), geom.Pt(2.0, 2.0))
	motion = geom.Vec(10.0, 3.0)
	wall   = geom.Bx(geom.Pt(8.0, -1.0), geom.Pt(9.0, 6.0))
	puck   = geom.Circ(geom.Pt(1.0, 1.0), 1.0)
	post   = geom.Circ(geom.Pt(9.0, 4.0), 1.0)

	sweepInputs = []input[float64]{
		{"box-wall", sweepBoxBox},
		{"circle-circle", sweepCircleCircle},
	}
)
