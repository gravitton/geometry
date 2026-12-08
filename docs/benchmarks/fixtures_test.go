package benchmarks

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/gopxl/pixel/v2"
	"github.com/jakecoffman/cp/v2"
	"github.com/setanarut/coll"
	"github.com/setanarut/v"
	"github.com/solarlune/resolv"

	geom "github.com/gravitton/geometry"
)

const (
	gravittonGeometry = "gravitton/geometry"
	gopxlPixel        = "gopxl/pixel"
	jakecoffmanCp     = "jakecoffman/cp"
	setanarutColl     = "setanarut/coll"
	solarluneResolv   = "solarlune/resolv"
)

func testImplementations[R any](t *testing.T, inputs []input[R], agrees func(t *testing.T, got, want R)) {
	for _, in := range inputs {
		t.Run(in.name, func(t *testing.T) {
			all := in.implementations()
			reference := all[0]
			want := reference.answer()
			for _, i := range all[1:] {
				t.Run(i.library+" agrees with "+reference.library, func(t *testing.T) {
					agrees(t, i.answer(), want)
				})
			}
		})
	}
}

func benchmarkImplementations[R any](b *testing.B, inputs []input[R]) {
	for _, in := range inputs {
		for _, i := range in.implementations() {
			b.Run(in.name+"/"+i.library, func(b *testing.B) {
				for b.Loop() {
					i.measure()
				}
			})
		}
	}
}

type input[R any] struct {
	name            string
	implementations func() []implementation[R]
}

type implementation[R any] struct {
	library string
	measure func()
	answer  func() R
}

func measured(library string, measure func() (float64, bool)) implementation[float64] {
	return implementation[float64]{
		library: library,
		measure: func() {
			if _, ok := measure(); ok {
				sink++
			}
		},
		answer: func() float64 {
			value, ok := measure()
			if !ok {
				return math.NaN()
			}

			return value
		},
	}
}

type (
	point = geom.Point[float64]
	box   = geom.Box[float64]
)

func regular(center point, radius, phase float64, n int) []point {
	points := make([]point, n)
	for i := range points {
		angle := phase + 2*math.Pi*float64(i)/float64(n)
		points[i] = geom.Pt(center.X+radius*math.Cos(angle), center.Y+radius*math.Sin(angle))
	}

	return points
}

func scattered(count int, extent float64) []point {
	random := rand.New(rand.NewPCG(1, 2))
	points := make([]point, count)
	for i := range points {
		points[i] = geom.Pt((random.Float64()*2-1)*extent, (random.Float64()*2-1)*extent)
	}

	return points
}

func corners(b box) []point {
	return []point{b.Min, geom.Pt(b.Max.X, b.Min.Y), b.Max, geom.Pt(b.Min.X, b.Max.Y)}
}

func pixelVector(at point) pixel.Vec {
	return pixel.V(at.X, at.Y)
}

func pixelRect(b box) pixel.Rect {
	return pixel.R(b.Min.X, b.Min.Y, b.Max.X, b.Max.Y)
}

func pixelCircle(circle geom.Circle[float64]) pixel.Circle {
	return pixel.C(pixelVector(circle.Center), circle.Radius)
}

func cpPolygon(points []point) *cp.Shape {
	vertices := make([]cp.Vector, len(points))
	for i, at := range points {
		vertices[i] = cpVector(at)
	}

	shape := cp.NewPolyShapeRaw(cp.NewStaticBody(), len(vertices), vertices, 0)
	shape.Update(cp.NewTransformIdentity())

	return shape
}

func cpCircle(circle geom.Circle[float64]) *cp.Shape {
	shape := cp.NewCircle(cp.NewStaticBody(), circle.Radius, cpVector(circle.Center))
	shape.Update(cp.NewTransformIdentity())

	return shape
}

func cpVector(at point) cp.Vector {
	return cp.Vector{X: at.X, Y: at.Y}
}

func collBox(b box) *coll.AABB {
	center, size := b.Center(), b.Size()

	return coll.NewAABB(center.X, center.Y, size.Width/2, size.Height/2)
}

func collCircle(circle geom.Circle[float64]) *coll.Circle {
	return coll.NewCircle(circle.Center.X, circle.Center.Y, circle.Radius)
}

func collVector(vector geom.Vector[float64]) v.Vec {
	return v.Vec{X: vector.X, Y: vector.Y}
}

func resolvPolygon(points []point) *resolv.ConvexPolygon {
	vectors := make([]resolv.Vector, len(points))
	for i, at := range points {
		vectors[i] = resolv.NewVector(at.X, at.Y)
	}

	return resolv.NewConvexPolygonVec(resolv.NewVector(0, 0), vectors)
}

func resolvCircle(circle geom.Circle[float64]) *resolv.Circle {
	return resolv.NewCircle(circle.Center.X, circle.Center.Y, circle.Radius)
}

var sink int
