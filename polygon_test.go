package geom_test

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/gravitton/assert"
	. "github.com/gravitton/geometry"
	"github.com/gravitton/geometry/geomtest"
)

func TestPolygon_Constructor(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		geomtest.AssertPolygon(t, Pol(squareVertices()), Polygon[int]{Points: squareVertices()})
	})
	t.Run("float", func(t *testing.T) {
		geomtest.AssertPolygon(t, Pol(triangleVertices()), Polygon[float64]{Points: triangleVertices()})
	})
}

func TestStar(t *testing.T) {
	t.Run("alternates the tips and the notches from the angle", func(t *testing.T) {
		star := Star(Pt(10.0, 20.0), 4, 2, 2, 0)

		geomtest.AssertPolygon(t, star, Pol([]Point[float64]{{14, 20}, {10, 22}, {6, 20}, {10, 18}}))
	})
	t.Run("the angle turns the first tip", func(t *testing.T) {
		star := Star(Pt(0.0, 0.0), 10, 5, 5, -math.Pi/2)

		assert.Length(t, star.Points, 10)
		geomtest.AssertPoint(t, star.Points[0], Pt(0.0, -10.0))
		geomtest.AssertPoint(t, star.Points[5], Pt(0.0, 5.0))
	})
	t.Run("winds clockwise about its center", func(t *testing.T) {
		star := Star(Pt(3.0, -7.0), 10, 4, 7, 0.3)

		assert.Equal(t, star.Winding(), WindingClockwise)
		assert.False(t, star.IsConvex())
		geomtest.AssertPoint(t, star.Centroid(), Pt(3.0, -7.0))
		assert.EqualDelta(t, star.Area(), 7*10*4*math.Sin(math.Pi/7), 1e-9)
	})
	t.Run("int rounds the vertices", func(t *testing.T) {
		star := Star(Pt(0, 0), 10, 4, 3, 0)

		geomtest.AssertPolygon(t, star, Pol([]Point[int]{{10, 0}, {2, 3}, {-5, 9}, {-4, 0}, {-5, -9}, {2, -3}}))
	})
	t.Run("takes the radii absolute", func(t *testing.T) {
		geomtest.AssertPolygon(t, Star(Pt(1.0, 2.0), -4, -2, 5, 1), Star(Pt(1.0, 2.0), 4, 2, 5, 1))
	})
	t.Run("equal radii give a regular outline", func(t *testing.T) {
		geomtest.AssertPolygon(t, Star(Pt(1.0, 2.0), 4, 4, 3, 0.5), RegPol(Pt(1.0, 2.0), SzU(4.0), 6, 0.5, 0).Polygon())
	})
	t.Run("no tips give the empty polygon", func(t *testing.T) {
		assert.Nil(t, Star(Pt(1.0, 2.0), 4, 2, 0, 0).Points)
		assert.Nil(t, Star(Pt(1.0, 2.0), 4, 2, -3, 0).Points)
	})
	t.Run("a non-finite angle of an integer star panics", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			Star(Pt(0, 0), 4, 2, 5, math.NaN())
		}, ErrNonFinite)
		assert.PanicsWith(t, func() {
			Star(Pt(0, 0), 4, 2, 5, math.Inf(1))
		}, ErrNonFinite)
	})
	t.Run("rounds each product, the same bits on every architecture", func(t *testing.T) {
		assert.Equal(t, Star(Pt(0.0, 0.0), 4, 2, 6, 0.2).Points[6], Pt(-3.9202663113649665, -0.7946773231802451))
	})
	t.Run("allocates the points alone", func(t *testing.T) {
		assert.Allocates(t, func() {
			sinkFloatPoints = Star(Pt(1.0, 2.0), 4, 2, 5, 0).Points
		}, 1)
	})
}

func TestPolygon_Vertices(t *testing.T) {
	t.Run("iterates the points in order", func(t *testing.T) {
		geomtest.AssertVertices(t, slices.Collect(Pol(squareVertices()).Vertices()), squareVertices())
	})
	t.Run("nil and empty yield nothing", func(t *testing.T) {
		assert.Nil(t, slices.Collect(Pol[int](nil).Vertices()))
		assert.Nil(t, slices.Collect(Pol([]Point[int]{}).Vertices()))
	})
	t.Run("ranging allocates nothing", func(t *testing.T) {
		for _, p := range polygonFixtures() {
			assert.Allocates(t, func() {
				for vertex := range p.Vertices() {
					sinkBool = vertex.IsZero()
				}
			}, 0, fmt.Sprintf("%s: ", p))
		}
	})
}

func TestPolygon_Edges(t *testing.T) {
	t.Run("closes back to the first vertex", func(t *testing.T) {
		edges := slices.Collect(Pol(squareVertices()).Edges())

		assert.Length(t, edges, 4)
		geomtest.AssertSegment(t, edges[0], Seg(Pt(0, 0), Pt(2, 0)))
		geomtest.AssertSegment(t, edges[3], Seg(Pt(0, 2), Pt(0, 0)))
	})
	t.Run("single vertex is one zero-length edge", func(t *testing.T) {
		edges := slices.Collect(Pol([]Point[int]{Pt(1, 1)}).Edges())

		assert.Length(t, edges, 1)
		geomtest.AssertSegment(t, edges[0], Seg(Pt(1, 1), Pt(1, 1)))
	})
	t.Run("nil and empty yield nothing", func(t *testing.T) {
		assert.Nil(t, slices.Collect(Pol[int](nil).Edges()))
		assert.Nil(t, slices.Collect(Pol([]Point[int]{}).Edges()))
	})
	t.Run("stops where the caller breaks", func(t *testing.T) {
		for edge := range Pol(squareVertices()).Edges() {
			geomtest.AssertSegment(t, edge, Seg(Pt(0, 0), Pt(2, 0)))

			break
		}
	})
	t.Run("ranging allocates nothing", func(t *testing.T) {
		for _, p := range polygonFixtures() {
			assert.Allocates(t, func() {
				for edge := range p.Edges() {
					sinkBool = edge.IsZero()
				}
			}, 0, fmt.Sprintf("%s: ", p))
		}
	})
}

func TestPolygon_Centroid(t *testing.T) {
	t.Run("int rounds the average", func(t *testing.T) {
		geomtest.AssertPoint(t, Pol(squareVertices()).Centroid(), Pt(1, 1))
		geomtest.AssertPoint(t, Pol([]Point[int]{Pt(-1, -2), Pt(0, 0), Pt(0, 0)}).Centroid(), Pt(0, -1))
	})
	t.Run("narrow integers do not overflow the sum", func(t *testing.T) {
		geomtest.AssertPoint(t, Pol([]Point[int8]{Pt[int8](100, 100), Pt[int8](100, 100), Pt[int8](100, 100)}).Centroid(), Pt[int8](100, 100))
	})
	t.Run("float", func(t *testing.T) {
		geomtest.AssertPoint(t, Pol(triangleVertices()).Centroid(), Pt(1.5, 0.5))
	})
	t.Run("a vertex on an edge does not move the centroid", func(t *testing.T) {
		subdivided := Pol([]Point[float64]{Pt(0.0, 0.0), Pt(1.0, 0.0), Pt(2.0, 0.0), Pt(2.0, 2.0), Pt(0.0, 2.0)})

		geomtest.AssertPoint(t, subdivided.Centroid(), Pt(1.0, 1.0))
	})
	t.Run("winding does not matter", func(t *testing.T) {
		reversed := Pol([]Point[float64]{Pt(0.0, 2.0), Pt(2.0, 2.0), Pt(2.0, 0.0), Pt(1.0, 0.0), Pt(0.0, 0.0)})

		geomtest.AssertPoint(t, reversed.Centroid(), Pt(1.0, 1.0))
	})
	t.Run("degenerate float vertices are their own center exactly", func(t *testing.T) {
		repeated := Pol([]Point[float64]{Pt(13.5, 1.9), Pt(13.5, 1.9)})

		assert.Equal(t, repeated.Centroid(), Pt(13.5, 1.9))
	})
	t.Run("collinear falls back to the vertex average", func(t *testing.T) {
		geomtest.AssertPoint(t, Pol([]Point[float64]{Pt(0.0, 0.0), Pt(1.0, 1.0), Pt(3.0, 3.0)}).Centroid(), Pt(4.0/3, 4.0/3))
		geomtest.AssertPoint(t, Pol([]Point[int]{Pt(0, 0), Pt(4, 0)}).Centroid(), Pt(2, 0))
	})
	t.Run("empty is the zero point", func(t *testing.T) {
		geomtest.AssertPoint(t, Pol([]Point[int]{}).Centroid(), Pt(0, 0))
		geomtest.AssertPoint(t, Polygon[float64]{}.Centroid(), Pt(0.0, 0.0))
	})
	t.Run("float vertices on a line, each rounded off it, fall back to the vertex average", func(t *testing.T) {
		geomtest.AssertPoint(t, Pol(alongLine()).Centroid(), Pt(1.05, 2.2))
	})
	t.Run("lobes cancelling exactly fall back to the vertex average", func(t *testing.T) {
		geomtest.AssertPoint(t, Pol([]Point[float64]{Pt(0.0, 0.0), Pt(2.0, 2.0), Pt(2.0, 0.0), Pt(0.0, 2.0)}).Centroid(), Pt(1.0, 1.0))
	})
}

func TestPolygon_Area(t *testing.T) {
	t.Run("square", func(t *testing.T) {
		geomtest.AssertNumber(t, Pol(squareVertices()).Area(), 4.0)
	})
	t.Run("winding does not matter", func(t *testing.T) {
		reversed := Pol([]Point[int]{Pt(0, 2), Pt(2, 2), Pt(2, 0), Pt(0, 0)})

		geomtest.AssertNumber(t, reversed.Area(), 4.0)
	})
	t.Run("lattice triangle encloses half units", func(t *testing.T) {
		geomtest.AssertNumber(t, Pol([]Point[int]{Pt(0, 0), Pt(1, 0), Pt(0, 1)}).Area(), 0.5)
	})
	t.Run("float", func(t *testing.T) {
		geomtest.AssertNumber(t, Pol(triangleVertices()).Area(), 0.75)
	})
	t.Run("degenerate is zero", func(t *testing.T) {
		geomtest.AssertNumber(t, Pol([]Point[int]{}).Area(), 0.0)
		geomtest.AssertNumber(t, Pol([]Point[int]{Pt(1, 1), Pt(4, 4)}).Area(), 0.0)
	})
	t.Run("degenerate float is exactly zero", func(t *testing.T) {
		assert.Equal(t, Pol([]Point[float64]{Pt(13.5, 1.9), Pt(13.5, 1.9)}).Area(), 0.0)
		assert.Equal(t, Pol([]Point[float64]{Pt(0.1, 0.2), Pt(0.3, 0.6), Pt(0.1, 0.2)}).Area(), 0.0)
	})
	t.Run("far from the origin keeps the area", func(t *testing.T) {
		square := Pol(squareVertices()).Float()

		geomtest.AssertNumber(t, square.Translate(Vec(1e9, 1e9)).Area(), square.Area())
		geomtest.AssertNumber(t, Pol(triangleVertices()).Translate(Vec(1e9, -1e9)).Area(), Pol(triangleVertices()).Area())
	})
	t.Run("float vertices on a line, each rounded off it, enclose none", func(t *testing.T) {
		assert.Equal(t, Pol(alongLine()).Area(), 0.0)
	})
}

func TestPolygon_Perimeter(t *testing.T) {
	t.Run("square", func(t *testing.T) {
		geomtest.AssertNumber(t, Pol(squareVertices()).Perimeter(), 8.0)
	})
	t.Run("right triangle", func(t *testing.T) {
		geomtest.AssertNumber(t, Pol([]Point[int]{Pt(0, 0), Pt(3, 0), Pt(0, 4)}).Perimeter(), 12.0)
	})
	t.Run("two vertices count the segment twice", func(t *testing.T) {
		geomtest.AssertNumber(t, Pol([]Point[int]{Pt(0, 0), Pt(3, 4)}).Perimeter(), 10.0)
	})
	t.Run("empty is zero", func(t *testing.T) {
		geomtest.AssertNumber(t, Polygon[float64]{}.Perimeter(), 0.0)
	})
}

func TestPolygon_Inertia(t *testing.T) {
	t.Run("square", func(t *testing.T) {
		geomtest.AssertNumber(t, Pol(squareVertices()).Inertia(), 8.0/3)
	})
	t.Run("winding does not matter", func(t *testing.T) {
		reversed := Pol([]Point[int]{Pt(0, 2), Pt(2, 2), Pt(2, 0), Pt(0, 0)})

		geomtest.AssertNumber(t, reversed.Inertia(), 8.0/3)
	})
	t.Run("is taken about the centroid wherever the polygon lies", func(t *testing.T) {
		square := Pol(squareVertices())

		geomtest.AssertNumber(t, square.Translate(Vec(100, -250)).Inertia(), square.Inertia())
		geomtest.AssertNumber(t, Pol(triangleVertices()).Translate(Vec(100.0, -250.0)).Inertia(), Pol(triangleVertices()).Inertia())
	})
	t.Run("a triangle has the moment of its sides, A(a²+b²+c²)/36", func(t *testing.T) {
		for _, p := range polygonFixtures() {
			if len(p.Points) != 3 {
				continue
			}

			var sides float64
			for edge := range p.Edges() {
				sides += edge.Vector().LengthSquared()
			}

			geomtest.AssertNumber(t, p.Inertia(), p.Area()*sides/36, p.String())
		}
	})
	t.Run("degenerate is zero", func(t *testing.T) {
		geomtest.AssertNumber(t, Pol([]Point[int]{}).Inertia(), 0.0)
		geomtest.AssertNumber(t, Pol([]Point[int]{Pt(1, 1), Pt(4, 4)}).Inertia(), 0.0)
		geomtest.AssertNumber(t, Pol([]Point[float64]{Pt(0.0, 0.0), Pt(1.0, 1.0), Pt(3.0, 3.0)}).Inertia(), 0.0)
	})
	t.Run("float vertices on a line, each rounded off it, have no moment", func(t *testing.T) {
		assert.Equal(t, Pol(alongLine()).Inertia(), 0.0)
		assert.Equal(t, Pol([]Point[float64]{Pt(0.0, 0.0), Pt(2.0, 2.0), Pt(2.0, 0.0), Pt(0.0, 2.0)}).Inertia(), 0.0)
	})
}

func TestPolygon_Winding(t *testing.T) {
	square := Pol(squareVertices())

	t.Run("the winding of a rectangle is clockwise", func(t *testing.T) {
		assert.Equal(t, square.Winding(), WindingClockwise)
	})
	t.Run("the reverse is counterclockwise", func(t *testing.T) {
		assert.Equal(t, Pol([]Point[int]{Pt(0, 2), Pt(2, 2), Pt(2, 0), Pt(0, 0)}).Winding(), WindingCounterClockwise)
	})
	t.Run("no area has no winding", func(t *testing.T) {
		assert.Equal(t, Polygon[int]{}.Winding(), WindingNone)
		assert.Equal(t, Pol([]Point[int]{Pt(0, 0), Pt(1, 1), Pt(2, 2)}).Winding(), WindingNone)
	})
	t.Run("lobes of equal area either way have no winding", func(t *testing.T) {
		assert.Equal(t, Pol([]Point[int]{Pt(0, 0), Pt(2, 2), Pt(2, 0), Pt(0, 2)}).Winding(), WindingNone)
	})
	t.Run("allocates nothing", func(t *testing.T) {
		assert.Allocates(t, func() {
			sinkBool = square.Winding().IsNone()
		}, 0)
	})
	t.Run("float vertices on a line, each rounded off it, have no winding", func(t *testing.T) {
		assert.Equal(t, Pol(alongLine()).Winding(), WindingNone)
	})
}

func TestPolygon_Bounds(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		geomtest.AssertBox(t, Pol(squareVertices()).Bounds(), BoxFromMinMax(Pt(0, 0), Pt(2, 2)))
	})
	t.Run("float", func(t *testing.T) {
		geomtest.AssertBox(t, Pol(triangleVertices()).Bounds(), BoxFromMinMax(Pt(0.0, 0.0), Pt(2.5, 1.0)))
	})
	t.Run("vertex order does not matter", func(t *testing.T) {
		geomtest.AssertBox(t, Pol([]Point[int]{Pt(3, -1), Pt(-2, 4), Pt(0, 0)}).Bounds(), BoxFromMinMax(Pt(-2, -1), Pt(3, 4)))
	})
	t.Run("empty is the zero rectangle", func(t *testing.T) {
		geomtest.AssertBox(t, Polygon[int]{}.Bounds(), Box[int]{})
	})
}

func TestPolygon_BoundingCircle(t *testing.T) {
	t.Run("int rounds the radius up", func(t *testing.T) {
		geomtest.AssertCircle(t, Pol(squareVertices()).BoundingCircle(), Circ(Pt(1, 1), 2))
	})
	t.Run("int reaches the farthest vertex from the rounded centroid", func(t *testing.T) {
		geomtest.AssertCircle(t, Pol([]Point[int]{Pt(0, 0), Pt(3, 0), Pt(3, 3), Pt(0, 3)}).BoundingCircle(), Circ(Pt(2, 2), 3))
	})
	t.Run("float is about the centroid through the farthest vertex", func(t *testing.T) {
		geomtest.AssertCircle(t, Pol([]Point[float64]{Pt(0.0, 0.0), Pt(6.0, 0.0), Pt(3.0, 9.0)}).BoundingCircle(), Circ(Pt(3.0, 3.0), 6.0))
	})
	t.Run("one vertex is a circle of no radius", func(t *testing.T) {
		geomtest.AssertCircle(t, Pol([]Point[int]{Pt(3, 4)}).BoundingCircle(), Circ(Pt(3, 4), 0))
		geomtest.AssertCircle(t, Pol([]Point[int]{Pt(3, 4), Pt(3, 4), Pt(3, 4)}).BoundingCircle(), Circ(Pt(3, 4), 0))
	})
	t.Run("vertices on one line are about their mean", func(t *testing.T) {
		geomtest.AssertCircle(t, Pol([]Point[int]{Pt(2, 2), Pt(0, 0), Pt(6, 6), Pt(4, 4)}).BoundingCircle(), Circ(Pt(3, 3), 5))
	})
	t.Run("empty is the zero circle", func(t *testing.T) {
		geomtest.AssertCircle(t, Polygon[int]{}.BoundingCircle(), Circle[int]{})
	})
	t.Run("a NaN vertex leaves no circle", func(t *testing.T) {
		for i := range 4 {
			vertices := []Point[float64]{Pt(0.0, 0.0), Pt(4.0, 0.0), Pt(2.0, 4.0), Pt(1.0, 1.0)}
			vertices[i].X = math.NaN()

			assert.True(t, math.IsNaN(Pol(vertices).BoundingCircle().Radius), fmt.Sprintf("#%d: ", i))
		}
	})
	t.Run("allocates nothing", func(t *testing.T) {
		polygon := Pol(notchedVertices())

		assert.Allocates(t, func() {
			sinkBool = polygon.BoundingCircle().IsZero()
		}, 0)
	})
	t.Run("stays the same as the polygon turns", func(t *testing.T) {
		for _, p := range outlineFixtures() {
			geomtest.AssertNumber(t, p.Rotate(Pi/5).BoundingCircle().Radius, p.BoundingCircle().Radius, p.String())
		}
	})
	t.Run("contains every vertex, from whichever vertex the outline starts", func(t *testing.T) {
		for _, p := range outlineFixtures() {
			for i := range p.Points {
				turned := Pol(append(slices.Clone(p.Points[i:]), p.Points[:i]...))
				circle := turned.BoundingCircle()

				assertBoundingCircle(t, circle, turned.Vertices(), turned.String())
				geomtest.AssertCircle(t, circle, p.BoundingCircle(), turned.String())
			}
		}
	})
	t.Run("contains every vertex rounded to int, near the origin and far from it", func(t *testing.T) {
		for _, p := range outlineFixtures() {
			for _, offset := range []Vector[int]{Vec(0, 0), Vec(1<<26, -1<<25)} {
				polygon := p.Transform(narrowMatrix).Int().Translate(offset)

				assertBoundingCircle(t, polygon.BoundingCircle(), polygon.Vertices(), polygon.String())
			}
		}
	})
	t.Run("far from the origin the float32 circle contains every vertex", func(t *testing.T) {
		for _, offset := range farOffsets {
			for _, p := range outlineFixtures() {
				polygon := p.Cast[float32]().Translate(offset)

				assertBoundingCircle(t, polygon.BoundingCircle(), polygon.Vertices(), polygon.String())
			}
		}
	})
}

func BenchmarkPolygon_BoundingCircle(b *testing.B) {
	polygon := benchPolygon()

	for b.Loop() {
		sinkBool = polygon.BoundingCircle().IsZero()
	}
}

func TestPolygon_Translate(t *testing.T) {
	geomtest.AssertPolygon(t, Pol(squareVertices()).Translate(Vec(1, -1)), Pol([]Point[int]{
		Pt(1, -1),
		Pt(3, -1),
		Pt(3, 1),
		Pt(1, 1),
	}))
}

func TestPolygon_MoveTo(t *testing.T) {
	geomtest.AssertPolygon(t, Pol(squareVertices()).MoveTo(Pt(10, 10)), Pol([]Point[int]{
		Pt(9, 9),
		Pt(11, 9),
		Pt(11, 11),
		Pt(9, 11),
	}))

	t.Run("int lands on the point when the average crosses zero", func(t *testing.T) {
		moved := Pol([]Point[int]{Pt(-1, 0), Pt(0, 0), Pt(0, 0)}).MoveTo(Pt(1, 0))

		geomtest.AssertPoint(t, moved.Centroid(), Pt(1, 0))
	})
	t.Run("int misses by one when a half average changes sign", func(t *testing.T) {
		moved := Pol([]Point[int]{Pt(-1, 0), Pt(0, 0)}).MoveTo(Pt(0, 0))

		geomtest.AssertPoint(t, moved.Centroid(), Pt(1, 0))
	})
}

func TestPolygon_Rotate(t *testing.T) {
	t.Run("quarter turn about the centroid", func(t *testing.T) {
		geomtest.AssertPolygon(t, Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(4, 2), Pt(0, 2)}).Rotate(Pi/2), Pol([]Point[int]{
			Pt(3, -1),
			Pt(3, 3),
			Pt(1, 3),
			Pt(1, -1),
		}))
	})
	t.Run("float keeps the centroid, area and perimeter", func(t *testing.T) {
		p := Pol(triangleVertices())
		rotated := p.Rotate(0.7)

		geomtest.AssertPoint(t, rotated.Centroid(), p.Centroid())
		geomtest.AssertNumber(t, rotated.Area(), p.Area())
		geomtest.AssertNumber(t, rotated.Perimeter(), p.Perimeter())
	})
	t.Run("a full turn is identity", func(t *testing.T) {
		for _, p := range polygonFixtures() {
			geomtest.AssertPolygon(t, p.Rotate(2*Pi), p, fmt.Sprintf("%s: ", p))
		}
	})
	t.Run("returns the polygon for a zero angle, to the bit", func(t *testing.T) {
		assert.Equal(t, Pol([]Point[float64]{Pt(1e-17, 0.1), Pt(1.0, 0.3), Pt(0.7, 1e-17)}).Rotate(0), Pol([]Point[float64]{Pt(1e-17, 0.1), Pt(1.0, 0.3), Pt(0.7, 1e-17)}))
	})
	t.Run("nil stays nil", func(t *testing.T) {
		assert.Zero(t, Pol[int](nil).Rotate(1))
	})
}

func TestPolygon_Scale(t *testing.T) {
	t.Run("uniform factor", func(t *testing.T) {
		geomtest.AssertPolygon(t, Pol(squareVertices()).Scale(2), Pol([]Point[int]{
			Pt(-1, -1),
			Pt(3, -1),
			Pt(3, 3),
			Pt(-1, 3),
		}))
	})
	t.Run("per-axis factor", func(t *testing.T) {
		geomtest.AssertPolygon(t, Pol(triangleVertices()).ScaleXY(0.5, 2.5), Pol([]Point[float64]{
			Pt(0.75, -0.75),
			Pt(2.0, 0.5),
			Pt(1.75, 1.75),
		}))
	})
	t.Run("returns the polygon for a unit factor, to the bit", func(t *testing.T) {
		assert.Equal(t, Pol([]Point[float64]{Pt(1e-17, 0.1), Pt(1.0, 0.3), Pt(0.7, 1e-17)}).Scale(1), Pol([]Point[float64]{Pt(1e-17, 0.1), Pt(1.0, 0.3), Pt(0.7, 1e-17)}))
		assert.Equal(t, Pol([]Point[float64]{Pt(1e-17, 0.1), Pt(1.0, 0.3), Pt(0.7, 1e-17)}).ScaleXY(1, 1), Pol([]Point[float64]{Pt(1e-17, 0.1), Pt(1.0, 0.3), Pt(0.7, 1e-17)}))
	})
}

func TestPolygon_Unscale(t *testing.T) {
	t.Run("uniform factor", func(t *testing.T) {
		geomtest.AssertPolygon(t, Pol(squareVertices()).Scale(2).Unscale(2), Pol(squareVertices()))
		geomtest.AssertPolygon(t, Pol([]Point[float64]{Pt(0.0, 0.0), Pt(4.0, 0.0), Pt(4.0, 4.0), Pt(0.0, 4.0)}).Unscale(2), Pol([]Point[float64]{Pt(1.0, 1.0), Pt(3.0, 1.0), Pt(3.0, 3.0), Pt(1.0, 3.0)}))
	})
	t.Run("per-axis factor", func(t *testing.T) {
		geomtest.AssertPolygon(t, Pol(triangleVertices()).ScaleXY(0.5, 2.5).UnscaleXY(0.5, 2.5), Pol(triangleVertices()))
	})
	t.Run("returns the polygon for a unit factor, to the bit", func(t *testing.T) {
		assert.Equal(t, Pol([]Point[float64]{Pt(1e-17, 0.1), Pt(1.0, 0.3), Pt(0.7, 1e-17)}).Unscale(1), Pol([]Point[float64]{Pt(1e-17, 0.1), Pt(1.0, 0.3), Pt(0.7, 1e-17)}))
		assert.Equal(t, Pol([]Point[float64]{Pt(1e-17, 0.1), Pt(1.0, 0.3), Pt(0.7, 1e-17)}).UnscaleXY(1, 1), Pol([]Point[float64]{Pt(1e-17, 0.1), Pt(1.0, 0.3), Pt(0.7, 1e-17)}))
	})
	t.Run("nil stays nil", func(t *testing.T) {
		assert.Zero(t, Pol[int](nil).Unscale(2))
		assert.Zero(t, Pol[int](nil).UnscaleXY(2, 3))
	})
	t.Run("zero factor panics", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			Pol(squareVertices()).Unscale(0)
		}, ErrDivisionByZero)
		assert.PanicsWith(t, func() {
			Pol(squareVertices()).UnscaleXY(0, 2)
		}, ErrDivisionByZero)
	})
}

func TestPolygon_Transform(t *testing.T) {
	t.Run("applies the matrix to every vertex", func(t *testing.T) {
		matrix := Mat(1.1, 2.3, 3.3, 4.4, 5.5, 6.6)
		square := Pol(squareVertices())

		geomtest.AssertPolygon(t, square.Transform(matrix), Pol([]Point[int]{Pt(3, 7), Pt(6, 15), Pt(10, 26), Pt(8, 18)}))
	})
	t.Run("nil stays nil", func(t *testing.T) {
		assert.Zero(t, Pol[int](nil).Transform(IdentityMatrix[float64]()))
	})
}

func TestPolygon_Grow(t *testing.T) {
	square := Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(4, 4), Pt(0, 4)})
	angle := Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(4, 2), Pt(2, 2), Pt(2, 4), Pt(0, 4)})

	t.Run("moves every edge out and keeps the corners sharp", func(t *testing.T) {
		geomtest.AssertPolygon(t, square.Grow(1), Pol([]Point[int]{Pt(-1, -1), Pt(5, -1), Pt(5, 5), Pt(-1, 5)}))
	})
	t.Run("either winding grows outward", func(t *testing.T) {
		grown := Pol([]Point[float64]{Pt(2.0, 6.0), Pt(6.0, 2.0), Pt(2.0, -2.0)}).Grow(1)

		geomtest.AssertPolygon(t, grown, Pol([]Point[float64]{Pt(1.0, 7+Sqrt2), Pt(6+Sqrt2, 2.0), Pt(1.0, -3-Sqrt2)}))
	})
	t.Run("a vertex on an edge moves with it and a repeated one is dropped", func(t *testing.T) {
		grown := Pol([]Point[int]{Pt(0, 0), Pt(0, 0), Pt(2, 0), Pt(4, 0), Pt(4, 4), Pt(0, 4)}).Grow(1)

		geomtest.AssertPolygon(t, grown, Pol([]Point[int]{Pt(-1, -1), Pt(2, -1), Pt(5, -1), Pt(5, 5), Pt(-1, 5)}))
	})
	t.Run("a negative amount shrinks", func(t *testing.T) {
		geomtest.AssertPolygon(t, square.Grow(-1), square.Shrink(1))
		geomtest.AssertPolygon(t, angle.Grow(-1), angle.Shrink(1))
	})
	t.Run("a polygon that is not convex moves the edges of its notch out too", func(t *testing.T) {
		geomtest.AssertPolygon(t, angle.Grow(1), Pol([]Point[int]{Pt(-1, -1), Pt(5, -1), Pt(5, 3), Pt(3, 3), Pt(3, 5), Pt(-1, 5)}))
		geomtest.AssertPolygon(t, Pol([]Point[int]{Pt(0, 4), Pt(2, 4), Pt(2, 2), Pt(4, 2), Pt(4, 0), Pt(0, 0)}).Grow(1), Pol([]Point[int]{Pt(-1, 5), Pt(3, 5), Pt(3, 3), Pt(5, 3), Pt(5, -1), Pt(-1, -1)}))
	})
	t.Run("a corner turning straight back stays where it is", func(t *testing.T) {
		stretch := Pol([]Point[int]{Pt(0, 0), Pt(4, 0)})

		geomtest.AssertPolygon(t, stretch.Grow(1), stretch)
		geomtest.AssertPolygon(t, stretch.Shrink(1), stretch)
	})
	t.Run("a polygon with no edge stays as it is", func(t *testing.T) {
		point := Pol([]Point[int]{Pt(1, 1), Pt(1, 1)})

		assert.Nil(t, Polygon[int]{}.Grow(1).Points)
		geomtest.AssertPolygon(t, point.Grow(1), point)
		geomtest.AssertPolygon(t, point.Shrink(1), point)
	})
	t.Run("allocates the result alone", func(t *testing.T) {
		assert.Allocates(t, func() {
			sinkPoints = square.Grow(1).Points
		}, 1)
	})
	t.Run("over the fixtures every edge of a convex polygon lies the amount farther out", func(t *testing.T) {
		for _, p := range polygonFixtures() {
			grown := p.Grow(0.5)

			assert.Equal(t, grown.IsEmpty(), p.IsEmpty(), p.String())
			if !p.IsConvex() {
				continue
			}

			assert.True(t, grown.IsConvex(), p.String())
			assert.True(t, grown.ContainsPolygon(p), p.String())
			for edge := range grown.Edges() {
				geomtest.AssertNumber(t, math.Sqrt(min(edge.Line().DistanceSquaredTo(p.Points[0]), edge.Line().DistanceSquaredTo(p.Points[1]), edge.Line().DistanceSquaredTo(p.Points[2]))), 0.5, p.String())
			}
		}
	})
}

func TestPolygon_AppendGrow(t *testing.T) {
	square := Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(4, 4), Pt(0, 4)})

	t.Run("appends the grown polygon after the points in dst", func(t *testing.T) {
		geomtest.AssertVertices(t, square.AppendGrow([]Point[int]{Pt(9, 9)}, 1), []Point[int]{Pt(9, 9), Pt(-1, -1), Pt(5, -1), Pt(5, 5), Pt(-1, 5)})
		geomtest.AssertVertices(t, square.AppendGrow([]Point[int]{Pt(9, 9)}, -1), []Point[int]{Pt(9, 9), Pt(1, 3), Pt(1, 1), Pt(3, 1), Pt(3, 3)})
	})
	t.Run("an empty polygon leaves dst as it is", func(t *testing.T) {
		geomtest.AssertVertices(t, Polygon[int]{}.AppendGrow([]Point[int]{Pt(9, 9)}, 1), []Point[int]{Pt(9, 9)})
	})
	t.Run("a buffer with room for every vertex allocates nothing", func(t *testing.T) {
		buffer := make([]Point[int], 0, len(square.Points))

		assert.Allocates(t, func() {
			sinkPoints = square.AppendGrow(buffer[:0], 1)
		}, 0)
	})
	t.Run("matches Grow after the points in dst", func(t *testing.T) {
		for _, p := range polygonFixtures() {
			geomtest.AssertVertices(t, p.AppendGrow(bufferWith(prefixPoint), 0.5), append([]Point[float64]{prefixPoint}, p.Grow(0.5).Points...), fmt.Sprintf("%s: ", p))
		}
	})
}

func TestPolygon_Shrink(t *testing.T) {
	square := Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(4, 4), Pt(0, 4)})

	t.Run("moves every edge in", func(t *testing.T) {
		geomtest.AssertPolygon(t, square.Shrink(1), Pol([]Point[int]{Pt(1, 3), Pt(1, 1), Pt(3, 1), Pt(3, 3)}))
	})
	t.Run("a polygon wound the other way shrinks alike", func(t *testing.T) {
		geomtest.AssertBox(t, Pol([]Point[int]{Pt(0, 4), Pt(4, 4), Pt(4, 0), Pt(0, 0)}).Shrink(1).Bounds(), square.Shrink(1).Bounds())
	})
	t.Run("drops an edge the others close over", func(t *testing.T) {
		shrunk := Pol([]Point[float64]{Pt(0.0, 0.0), Pt(8.0, 0.0), Pt(8.0, 2.0), Pt(4.0, 3.0), Pt(0.0, 2.0)}).Shrink(1.2)

		assert.Equal(t, len(shrunk.Points), 3)
	})
	t.Run("to its middle is a point and past it empty", func(t *testing.T) {
		geomtest.AssertPolygon(t, square.Shrink(2), Pol([]Point[int]{Pt(2, 2)}))
		assert.Nil(t, square.Shrink(3).Points)
	})
	t.Run("a polygon that is not convex moves the edges of its notch in too", func(t *testing.T) {
		angle := Pol([]Point[float64]{Pt(0.0, 0.0), Pt(4.0, 0.0), Pt(4.0, 2.0), Pt(2.0, 2.0), Pt(2.0, 4.0), Pt(0.0, 4.0)})

		geomtest.AssertPolygon(t, angle.Shrink(0.5), Pol([]Point[float64]{Pt(0.5, 0.5), Pt(3.5, 0.5), Pt(3.5, 1.5), Pt(1.5, 1.5), Pt(1.5, 3.5), Pt(0.5, 3.5)}))
	})
	t.Run("over the fixtures growing a shrunk polygon gives it back", func(t *testing.T) {
		for _, p := range polygonFixtures() {
			shrunk := p.Shrink(0.25)
			if !p.IsConvex() {
				assert.Equal(t, shrunk.IsEmpty(), p.IsEmpty(), p.String())

				continue
			}

			assert.True(t, p.ContainsPolygon(shrunk), p.String())

			back := shrunk.Grow(0.25)
			assert.Equal(t, len(back.Points), len(p.Points), p.String())
			for _, vertex := range back.Points {
				assert.True(t, slices.ContainsFunc(p.Points, vertex.Equal), p.String()+vertex.String())
			}
		}
	})
}

func TestPolygon_AppendShrink(t *testing.T) {
	square := Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(4, 4), Pt(0, 4)})

	t.Run("appends the shrunk polygon after the points in dst", func(t *testing.T) {
		geomtest.AssertVertices(t, square.AppendShrink([]Point[int]{Pt(9, 9)}, 1), []Point[int]{Pt(9, 9), Pt(1, 3), Pt(1, 1), Pt(3, 1), Pt(3, 3)})
	})
	t.Run("a polygon shrunk away leaves dst as it is", func(t *testing.T) {
		geomtest.AssertVertices(t, square.AppendShrink([]Point[int]{Pt(9, 9)}, 3), []Point[int]{Pt(9, 9)})
		assert.Nil(t, square.AppendShrink(nil, 3))
	})
	t.Run("a buffer with room for the cuts allocates nothing", func(t *testing.T) {
		buffer, floats := make([]Point[int], 0, 2*len(square.Points)+2), make([]Point[float64], 0, 2*len(square.Points)+2)
		floatSquare := square.Float()

		assert.Allocates(t, func() {
			sinkPoints = square.AppendShrink(buffer[:0], 1)
		}, 0)
		assert.Allocates(t, func() {
			sinkFloatPoints = floatSquare.AppendShrink(floats[:0], 1)
		}, 0)
	})
	t.Run("matches Shrink after the points in dst", func(t *testing.T) {
		for _, p := range polygonFixtures() {
			geomtest.AssertVertices(t, p.AppendShrink(bufferWith(prefixPoint), 0.25), append([]Point[float64]{prefixPoint}, p.Shrink(0.25).Points...), fmt.Sprintf("%s: ", p))
		}
	})
}

func TestPolygon_Lerp(t *testing.T) {
	a := Pol([]Point[float64]{Pt(0.0, 0.0), Pt(2.0, 0.0), Pt(2.0, 2.0), Pt(0.0, 2.0)})
	b := Pol([]Point[float64]{Pt(10.0, 0.0), Pt(14.0, 0.0), Pt(14.0, 8.0), Pt(10.0, 8.0)})

	t.Run("moves every vertex towards its pair", func(t *testing.T) {
		geomtest.AssertPolygon(t, a.Lerp(b, 0.5), Pol([]Point[float64]{Pt(5.0, 0.0), Pt(8.0, 0.0), Pt(8.0, 5.0), Pt(5.0, 5.0)}))
	})
	t.Run("the ends are the polygons themselves", func(t *testing.T) {
		geomtest.AssertPolygon(t, a.Lerp(b, 0), a)
		geomtest.AssertPolygon(t, a.Lerp(b, 1), b)
	})
	t.Run("extrapolates outside the unit range", func(t *testing.T) {
		geomtest.AssertPolygon(t, a.Lerp(b, 2), Pol([]Point[float64]{Pt(20.0, 0.0), Pt(26.0, 0.0), Pt(26.0, 14.0), Pt(20.0, 14.0)}))
	})
	t.Run("int rounds", func(t *testing.T) {
		geomtest.AssertPolygon(t, Pol(squareVertices()).Lerp(Pol([]Point[int]{Pt(5, 5), Pt(7, 5), Pt(7, 7), Pt(5, 7)}), 0.5), Pol([]Point[int]{Pt(3, 3), Pt(5, 3), Pt(5, 5), Pt(3, 5)}))
	})
	t.Run("nil stays nil", func(t *testing.T) {
		assert.Zero(t, Pol[int](nil).Lerp(Pol[int](nil), 0.5))
	})
	t.Run("a different vertex count panics", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			a.Lerp(Pol(triangleVertices()), 0.5)
		}, ErrCountMismatch)
	})
	t.Run("towards a translation is a part of it over the fixtures", func(t *testing.T) {
		for _, polygon := range polygonFixtures() {
			for _, vector := range vectorFixtures {
				moved := polygon.Translate(vector)

				geomtest.AssertPolygon(t, polygon.Lerp(moved, 0), polygon, fmt.Sprintf("%s → %s: ", polygon, vector))
				geomtest.AssertPolygon(t, polygon.Lerp(moved, 1), moved, fmt.Sprintf("%s → %s: ", polygon, vector))
				geomtest.AssertPolygon(t, polygon.Lerp(moved, 0.25), polygon.Translate(vector.Multiply(0.25)), fmt.Sprintf("%s → %s: ", polygon, vector))
			}
		}
	})
}

func TestPolygon_Reverse(t *testing.T) {
	t.Run("the vertices in the opposite order", func(t *testing.T) {
		geomtest.AssertPolygon(t, Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(4, 3)}).Reverse(), Pol([]Point[int]{Pt(4, 3), Pt(4, 0), Pt(0, 0)}))
	})
	t.Run("the other winding over the same area", func(t *testing.T) {
		for _, polygon := range polygonFixtures() {
			reversed := polygon.Reverse()

			geomtest.AssertNumber(t, reversed.Area(), polygon.Area(), polygon.String())
			geomtest.AssertPolygon(t, reversed.Reverse(), polygon)

			switch polygon.Winding() {
			case WindingClockwise:
				assert.Equal(t, reversed.Winding(), WindingCounterClockwise, polygon.String())
			case WindingCounterClockwise:
				assert.Equal(t, reversed.Winding(), WindingClockwise, polygon.String())
			default:
				assert.Equal(t, reversed.Winding(), WindingNone, polygon.String())
			}
		}
	})
	t.Run("the receiver keeps its order", func(t *testing.T) {
		polygon := Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(4, 3)})
		polygon.Reverse()

		geomtest.AssertPolygon(t, polygon, Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(4, 3)}))
	})
	t.Run("nil stays nil", func(t *testing.T) {
		assert.True(t, Polygon[int]{}.Reverse().IsZero())
		assert.False(t, Pol([]Point[int]{}).Reverse().IsZero())
	})
}

func TestPolygon_ConvexHull(t *testing.T) {
	dart := Pol([]Point[int]{Pt(0, 0), Pt(4, 2), Pt(0, 4), Pt(1, 2)})

	t.Run("drops the vertices inside and on the edges", func(t *testing.T) {
		scattered := Pol([]Point[int]{Pt(1, 1), Pt(0, 0), Pt(0, 1), Pt(2, 2), Pt(2, 0), Pt(0, 2), Pt(1, 0)})

		geomtest.AssertPolygon(t, scattered.ConvexHull(), Pol(squareVertices()))
	})
	t.Run("drops the vertices of a concavity", func(t *testing.T) {
		geomtest.AssertPolygon(t, dart.ConvexHull(), Pol([]Point[int]{Pt(0, 0), Pt(4, 2), Pt(0, 4)}))
	})
	t.Run("winds clockwise from the least vertex whatever the input winding", func(t *testing.T) {
		geomtest.AssertPolygon(t, Pol([]Point[int]{Pt(0, 2), Pt(2, 2), Pt(2, 0), Pt(0, 0)}).ConvexHull(), Pol(squareVertices()))
	})
	t.Run("collinear vertices give the two ends", func(t *testing.T) {
		geomtest.AssertPolygon(t, Pol([]Point[int]{Pt(0, 0), Pt(2, 2), Pt(1, 1), Pt(3, 3)}).ConvexHull(), Pol([]Point[int]{Pt(0, 0), Pt(3, 3)}))
	})
	t.Run("repeated vertices count once", func(t *testing.T) {
		geomtest.AssertPolygon(t, Pol([]Point[int]{Pt(1, 1), Pt(1, 1), Pt(1, 1)}).ConvexHull(), Pol([]Point[int]{Pt(1, 1)}))
		geomtest.AssertPolygon(t, Pol([]Point[int]{Pt(0, 0), Pt(2, 0), Pt(2, 0), Pt(0, 2), Pt(0, 0)}).ConvexHull(), Pol([]Point[int]{Pt(0, 0), Pt(2, 0), Pt(0, 2)}))
	})
	t.Run("keeps the greatest vertex past a nearly collinear float one", func(t *testing.T) {
		greatest := Pt(9.56410038149687, 1.6192331065898036)
		polygon := Pol([]Point[float64]{Pt(1.8290617591677738, 0.38844609966781296), greatest, Pt(3.493374376436207, 0.6532688684743018), Pt(2.9945811908958953, 8.451049574284257)})

		assert.Contains(t, polygon.ConvexHull().Points, greatest)
	})
	t.Run("keeps the greatest vertex of float vertices on one line", func(t *testing.T) {
		greatest := Pt(9.982548412928722, 1.300433240992127)
		polygon := Pol([]Point[float64]{greatest, Pt(3.149295923379525, 9.697346924799326), Pt(5.057133205943216, 7.3529369957154), Pt(3.8964651210546473, 8.77920212191478)})

		assert.Contains(t, polygon.ConvexHull().Points, greatest)
	})
	t.Run("keeps the greatest of three nearly collinear float vertices", func(t *testing.T) {
		greatest := Pt(301.08430596042734, 591.3784032439396)
		polygon := Pol([]Point[float64]{Pt(299.17200602842644, 591.2542325488599), Pt(299.5567848299204, 591.2792172546762), greatest})

		assert.Contains(t, polygon.ConvexHull().Points, greatest)
	})
	t.Run("an empty polygon gives an empty one", func(t *testing.T) {
		assert.Zero(t, Polygon[int]{}.ConvexHull())
	})
	t.Run("allocates once", func(t *testing.T) {
		assert.Allocates(t, func() {
			sinkPoints = dart.ConvexHull().Points
		}, 1)
	})
	t.Run("over the fixtures", func(t *testing.T) {
		for _, p := range outlineFixtures() {
			hull := p.ConvexHull()
			message := fmt.Sprintf("%s → %s: ", p, hull)

			for _, vertex := range p.Points {
				assert.True(t, hull.Contains(vertex), message)
			}
			for _, vertex := range hull.Points {
				assert.Contains(t, p.Points, vertex, message)
			}
			geomtest.AssertPolygon(t, hull.ConvexHull(), hull, message)
			if len(hull.Points) >= 3 {
				assert.True(t, hull.IsConvex(), message)
				assert.Equal(t, hull.Winding(), WindingClockwise, message)
			}
		}
	})
}

func BenchmarkPolygon_ConvexHull(b *testing.B) {
	polygon := benchPolygon()

	for b.Loop() {
		sinkBool = polygon.ConvexHull().IsEmpty()
	}
}

func FuzzPolygon_ConvexHull(f *testing.F) {
	f.Add(1.8290617591677738, 0.38844609966781296, 9.56410038149687, 1.6192331065898036, 2.9945811908958953, 8.451049574284257, 0.2)
	f.Add(0.0, 0.0, 4.0, 2.0, 0.0, 4.0, 0.5)
	f.Add(0.0, 0.0, 1.0, 1.0, 2.0, 2.0, 0.7)

	f.Fuzz(func(t *testing.T, x1, y1, x2, y2, x3, y3, along float64) {
		for _, v := range []float64{x1, y1, x2, y2, x3, y3, along} {
			if math.IsNaN(v) || math.Abs(v) > 1e3 {
				t.Skip()
			}
		}

		a, b, c := Pt(x1, y1), Pt(x2, y2), Pt(x3, y3)
		polygon := Pol([]Point[float64]{a, b, a.Lerp(b, along), c, b.Lerp(c, along)})
		hull := polygon.ConvexHull()
		message := fmt.Sprintf("%s → %s: ", polygon, hull)

		for _, vertex := range polygon.Points {
			assert.True(t, hull.Contains(vertex), message)
		}
		assert.Contains(t, hull.Points, slices.MinFunc(polygon.Points, Point[float64].Compare), message)
		assert.Contains(t, hull.Points, slices.MaxFunc(polygon.Points, Point[float64].Compare), message)
		geomtest.AssertPolygon(t, hull.ConvexHull(), hull, message)
	})
}

func TestPolygon_AppendConvexHull(t *testing.T) {
	dart := Pol([]Point[int]{Pt(0, 0), Pt(4, 2), Pt(0, 4), Pt(1, 2)})

	t.Run("appends the hull after the points in dst", func(t *testing.T) {
		geomtest.AssertVertices(t, dart.AppendConvexHull([]Point[int]{Pt(9, 9)}), []Point[int]{Pt(9, 9), Pt(0, 0), Pt(4, 2), Pt(0, 4)})
	})
	t.Run("an empty polygon leaves dst as it is", func(t *testing.T) {
		geomtest.AssertVertices(t, Polygon[int]{}.AppendConvexHull([]Point[int]{Pt(9, 9)}), []Point[int]{Pt(9, 9)})
		assert.Nil(t, Polygon[int]{}.AppendConvexHull(nil))
	})
	t.Run("a buffer with room for every vertex allocates nothing", func(t *testing.T) {
		buffer := make([]Point[int], 0, len(dart.Points))

		assert.Allocates(t, func() {
			sinkPoints = dart.AppendConvexHull(buffer[:0])
		}, 0)
	})
	t.Run("matches ConvexHull after the points in dst", func(t *testing.T) {
		for _, p := range outlineFixtures() {
			geomtest.AssertVertices(t, p.AppendConvexHull(bufferWith(prefixPoint)), append([]Point[float64]{prefixPoint}, p.ConvexHull().Points...), fmt.Sprintf("%s: ", p))
		}
	})
}

func TestPolygon_Simplify(t *testing.T) {
	t.Run("drops a vertex on the line between its neighbors", func(t *testing.T) {
		geomtest.AssertPolygon(t, Pol([]Point[int]{Pt(0, 0), Pt(1, 0), Pt(2, 0), Pt(2, 2), Pt(0, 2)}).Simplify(0), Pol(squareVertices()))
	})
	t.Run("drops a repeated vertex", func(t *testing.T) {
		geomtest.AssertPolygon(t, Pol([]Point[int]{Pt(0, 0), Pt(2, 0), Pt(2, 0), Pt(2, 2), Pt(0, 2)}).Simplify(0), Pol(squareVertices()))
	})
	t.Run("keeps a spike reaching beyond the edge that would replace it", func(t *testing.T) {
		spike := Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(2, 0), Pt(2, 2)})

		geomtest.AssertPolygon(t, spike.Simplify(0), spike)
	})
	t.Run("drops a fold running back along the edge that replaces it", func(t *testing.T) {
		folded := Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(2, 0), Pt(6, 0), Pt(6, 6), Pt(0, 6)})

		geomtest.AssertPolygon(t, folded.Simplify(0), Pol([]Point[int]{Pt(0, 0), Pt(6, 0), Pt(6, 6), Pt(0, 6)}))
	})
	t.Run("drops a vertex within the tolerance", func(t *testing.T) {
		bumped := Pol([]Point[int]{Pt(0, 0), Pt(5, 1), Pt(10, 0), Pt(10, 10), Pt(0, 10)})

		geomtest.AssertPolygon(t, bumped.Simplify(1), Pol([]Point[int]{Pt(0, 0), Pt(10, 0), Pt(10, 10), Pt(0, 10)}))
		geomtest.AssertPolygon(t, bumped.Simplify(0.5), bumped)
	})
	t.Run("drops a run of vertices within the tolerance of the edge replacing them", func(t *testing.T) {
		wavy := Pol([]Point[int]{Pt(0, 0), Pt(10, 2), Pt(14, -1), Pt(20, 0), Pt(20, 20), Pt(0, 20)})

		geomtest.AssertPolygon(t, wavy.Simplify(2.2), Pol([]Point[int]{Pt(0, 0), Pt(20, 0), Pt(20, 20), Pt(0, 20)}))
	})
	t.Run("drops the vertices where the outline closes", func(t *testing.T) {
		geomtest.AssertPolygon(t, Pol([]Point[int]{Pt(1, 0), Pt(2, 0), Pt(2, 2), Pt(0, 2), Pt(0, 0)}).Simplify(0), Pol([]Point[int]{Pt(2, 0), Pt(2, 2), Pt(0, 2), Pt(0, 0)}))
		geomtest.AssertPolygon(t, Pol([]Point[int]{Pt(0, 0), Pt(2, 0), Pt(2, 2), Pt(0, 2), Pt(0, 1)}).Simplify(0), Pol(squareVertices()))
	})
	t.Run("collinear vertices give the two ends", func(t *testing.T) {
		geomtest.AssertPolygon(t, Pol([]Point[int]{Pt(0, 0), Pt(1, 1), Pt(2, 2), Pt(3, 3)}).Simplify(0), Pol([]Point[int]{Pt(0, 0), Pt(3, 3)}))
	})
	t.Run("an outline within the tolerance of one vertex keeps it alone", func(t *testing.T) {
		geomtest.AssertPolygon(t, Pol([]Point[int]{Pt(0, 0), Pt(1, 0), Pt(0, 1)}).Simplify(2), Pol([]Point[int]{Pt(0, 0)}))
		geomtest.AssertPolygon(t, Pol([]Point[int]{Pt(1, 1), Pt(1, 1), Pt(1, 1)}).Simplify(0), Pol([]Point[int]{Pt(1, 1)}))
	})
	t.Run("a negative tolerance is taken absolute", func(t *testing.T) {
		bumped := Pol([]Point[int]{Pt(0, 0), Pt(5, 1), Pt(10, 0), Pt(10, 10), Pt(0, 10)})

		geomtest.AssertPolygon(t, bumped.Simplify(-1), bumped.Simplify(1))
	})
	t.Run("float drops within Epsilon at zero tolerance", func(t *testing.T) {
		nearly := Pol([]Point[float64]{Pt(0.0, 0.0), Pt(1.0, Delta/2), Pt(2.0, 0.0), Pt(2.0, 2.0), Pt(0.0, 2.0)})

		geomtest.AssertPolygon(t, nearly.Simplify(0), Pol([]Point[float64]{Pt(0.0, 0.0), Pt(2.0, 0.0), Pt(2.0, 2.0), Pt(0.0, 2.0)}))
	})
	t.Run("keeps the vertex a curve strays farthest by, and drops those within the edges to it", func(t *testing.T) {
		arc := Pol([]Point[int]{Pt(0, 0), Pt(4, 1), Pt(8, 2), Pt(12, 2), Pt(16, 1), Pt(20, 0), Pt(20, 10), Pt(0, 10)})

		geomtest.AssertPolygon(t, arc.Simplify(1.5), Pol([]Point[int]{Pt(0, 0), Pt(8, 2), Pt(20, 0), Pt(20, 10), Pt(0, 10)}))
		geomtest.AssertPolygon(t, arc.Simplify(2), Pol([]Point[int]{Pt(0, 0), Pt(20, 0), Pt(20, 10), Pt(0, 10)}))
	})
	t.Run("keeps the polygon's order, from the first kept vertex", func(t *testing.T) {
		turned := Pol([]Point[int]{Pt(2, 2), Pt(0, 2), Pt(0, 1), Pt(0, 0), Pt(2, 0)})

		geomtest.AssertPolygon(t, turned.Simplify(0), Pol([]Point[int]{Pt(2, 2), Pt(0, 2), Pt(0, 0), Pt(2, 0)}))
	})
	t.Run("an empty polygon gives an empty one", func(t *testing.T) {
		assert.Zero(t, Polygon[int]{}.Simplify(1))
	})
	t.Run("a NaN tolerance or vertex ends the walk", func(t *testing.T) {
		triangle := Pol([]Point[float64]{Pt(0.0, 0.0), Pt(1.0, 1.0), Pt(2.0, 0.0)})

		geomtest.AssertPolygon(t, triangle.Simplify(math.NaN()), triangle)
		assert.False(t, Pol([]Point[float64]{Pt(0.0, 0.0), Pt(math.NaN(), 1.0), Pt(2.0, 0.0)}).Simplify(0.5).IsEmpty())
		assert.False(t, Pol([]Point[float64]{Pt(0.0, 0.0), Pt(math.Inf(1), 1.0), Pt(2.0, 0.0)}).Simplify(1).IsEmpty())
	})
	t.Run("allocates once", func(t *testing.T) {
		square := Pol([]Point[int]{Pt(0, 0), Pt(1, 0), Pt(2, 0), Pt(2, 2), Pt(0, 2)})

		assert.Allocates(t, func() {
			sinkPoints = square.Simplify(0).Points
		}, 1)
	})
	t.Run("over the fixtures", func(t *testing.T) {
		for _, p := range outlineFixtures() {
			for _, tolerance := range []float64{0, 0.5, 2} {
				simplified := p.Simplify(tolerance)
				message := fmt.Sprintf("%s ~%v → %s: ", p, tolerance, simplified)

				geomtest.AssertPolygon(t, simplified.Simplify(tolerance), simplified, message)
				for _, vertex := range p.Points {
					assert.True(t, slices.ContainsFunc(slices.Collect(simplified.Edges()), func(edge Segment[float64]) bool {
						return edge.DistanceSquaredTo(vertex) <= (tolerance+Delta)*(tolerance+Delta)
					}), message+vertex.String()+" within the tolerance: ")
				}
				assert.Equal(t, simplified.IsEmpty(), p.IsEmpty(), message)

				i := 0
				for _, vertex := range simplified.Points {
					for i < len(p.Points) && p.Points[i] != vertex {
						i++
					}

					assert.Less(t, i, len(p.Points), message+vertex.String()+" in order: ")
					i++
				}
			}

			geomtest.AssertNumber(t, p.Simplify(0).Area(), p.Area(), fmt.Sprintf("%s: ", p))
		}
	})
}

func TestPolygon_AppendSimplify(t *testing.T) {
	turned := Pol([]Point[int]{Pt(2, 2), Pt(0, 2), Pt(0, 1), Pt(0, 0), Pt(2, 0)})

	t.Run("appends the kept vertices in the polygon's order after the points in dst", func(t *testing.T) {
		geomtest.AssertVertices(t, turned.AppendSimplify([]Point[int]{Pt(9, 9)}, 0), []Point[int]{Pt(9, 9), Pt(2, 2), Pt(0, 2), Pt(0, 0), Pt(2, 0)})
	})
	t.Run("an empty polygon leaves dst as it is", func(t *testing.T) {
		geomtest.AssertVertices(t, Polygon[int]{}.AppendSimplify([]Point[int]{Pt(9, 9)}, 1), []Point[int]{Pt(9, 9)})
		assert.Nil(t, Polygon[int]{}.AppendSimplify(nil, 1))
	})
	t.Run("a buffer with room for every vertex allocates nothing", func(t *testing.T) {
		buffer := make([]Point[int], 0, len(turned.Points))

		assert.Allocates(t, func() {
			sinkPoints = turned.AppendSimplify(buffer[:0], 0)
		}, 0)
	})
	t.Run("matches Simplify after the points in dst", func(t *testing.T) {
		for _, p := range outlineFixtures() {
			for _, tolerance := range []float64{0, 0.5, 2} {
				geomtest.AssertVertices(t, p.AppendSimplify(bufferWith(prefixPoint), tolerance), append([]Point[float64]{prefixPoint}, p.Simplify(tolerance).Points...), fmt.Sprintf("%s ~%v: ", p, tolerance))
			}
		}
	})
}

func TestPolygon_Triangulate(t *testing.T) {
	t.Run("a convex polygon is fanned from its first vertex, wound as it is", func(t *testing.T) {
		assert.Equal(t, Pol(squareVertices()).Triangulate(), []int{0, 1, 2, 0, 2, 3})
		assert.Equal(t, Pol(reverse(squareVertices())).Triangulate(), []int{0, 1, 2, 0, 2, 3})
	})
	t.Run("a notch is not filled in", func(t *testing.T) {
		notched := Pol(notchedVertices())
		triangles := notched.Triangulate()

		assert.Length(t, triangles, 3*(len(notched.Points)-2))
		assertTriangles(t, notched, triangles, "")
	})
	t.Run("a vertex the outline goes straight on or turns back at gives no triangle", func(t *testing.T) {
		straight := Pol([]Point[int]{Pt(0, 0), Pt(2, 0), Pt(4, 0), Pt(4, 4), Pt(0, 4)})
		repeated := Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(4, 0), Pt(4, 4), Pt(0, 4)})
		spike := Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(4, 4), Pt(4, 6), Pt(4, 4), Pt(0, 4)})
		dented := Pol([]Point[int]{Pt(0, 0), Pt(2, 0), Pt(4, 0), Pt(4, 4), Pt(2, 2), Pt(0, 4)})

		assert.Equal(t, straight.Triangulate(), []int{0, 2, 3, 0, 3, 4})
		assert.Equal(t, repeated.Triangulate(), []int{0, 2, 3, 0, 3, 4})
		assert.Equal(t, spike.Triangulate(), []int{5, 0, 1, 4, 5, 1})
		for _, p := range []Polygon[int]{straight, repeated, spike, dented} {
			assertTriangles(t, p, p.Triangulate(), fmt.Sprintf("%s: ", p))
		}
	})
	t.Run("a vertex the diagonal of an ear passes through blocks it", func(t *testing.T) {
		dart := Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(2, 1), Pt(4, 4), Pt(0, 4)})
		triangles := dart.Triangulate()

		assert.Length(t, triangles, 9)
		assertTriangles(t, dart, triangles, "")
	})
	t.Run("fewer than three vertices or no area gives nil", func(t *testing.T) {
		assert.Nil(t, Polygon[int]{}.Triangulate())
		assert.Nil(t, Pol([]Point[int]{Pt(0, 0), Pt(2, 2)}).Triangulate())
		assert.Nil(t, Pol([]Point[int]{Pt(0, 0), Pt(1, 1), Pt(2, 2)}).Triangulate())
	})
	t.Run("a self-intersecting polygon stops where no ear is left", func(t *testing.T) {
		bowtie := Pol([]Point[int]{Pt(0, 0), Pt(6, 6), Pt(6, 0), Pt(0, 2)})

		assert.Less(t, len(bowtie.Triangulate()), 3*(len(bowtie.Points)-2))
	})
	t.Run("a NaN vertex ends the clipping", func(t *testing.T) {
		polygon := Pol([]Point[float64]{Pt(0.0, 0.0), Pt(4.0, 0.0), Pt(math.NaN(), 2.0), Pt(4.0, 4.0), Pt(0.0, 4.0)})

		assert.Less(t, len(polygon.Triangulate()), 3*(len(polygon.Points)-2))
	})
	t.Run("allocates once", func(t *testing.T) {
		notched := Pol(notchedVertices())

		assert.Allocates(t, func() {
			sinkInts = notched.Triangulate()
		}, 1)
	})
	t.Run("over the fixtures the triangles fill the polygon", func(t *testing.T) {
		for _, p := range append(outlineFixtures(), Pol(notchedVertices()).Float(), Pol(reverse(notchedVertices())).Float(), benchPolygon()) {
			assertTriangles(t, p, p.Triangulate(), fmt.Sprintf("%s: ", p))
		}
	})
}

func BenchmarkPolygon_Triangulate(b *testing.B) {
	polygon := benchPolygon()

	for b.Loop() {
		sinkInts = polygon.Triangulate()
	}
}

func TestPolygon_AppendTriangulate(t *testing.T) {
	notched := Pol(notchedVertices())

	t.Run("appends the triangles after the indices in dst", func(t *testing.T) {
		assert.Equal(t, Pol(squareVertices()).AppendTriangulate([]int{9}), []int{9, 0, 1, 2, 0, 2, 3})
	})
	t.Run("fewer than three vertices leaves dst as it is", func(t *testing.T) {
		assert.Equal(t, Polygon[int]{}.AppendTriangulate([]int{9}), []int{9})
	})
	t.Run("a buffer with room for three indices per vertex past the second allocates nothing", func(t *testing.T) {
		buffer := make([]int, 0, 3*(len(notched.Points)-2))

		assert.Allocates(t, func() {
			sinkInts = notched.AppendTriangulate(buffer[:0])
		}, 0)
	})
	t.Run("matches Triangulate after the indices in dst", func(t *testing.T) {
		for _, p := range append(outlineFixtures(), Pol(notchedVertices()).Float()) {
			assert.Equal(t, p.AppendTriangulate([]int{9}), append([]int{9}, p.Triangulate()...), fmt.Sprintf("%s: ", p))
		}
	})
}

func TestPolygon_DistanceTo(t *testing.T) {
	square := Pol(squareVertices())

	t.Run("beside an edge measures to the edge", func(t *testing.T) {
		geomtest.AssertNumber(t, square.DistanceTo(Pt(5, 1)), 3.0)
		geomtest.AssertNumber(t, square.DistanceTo(Pt(1, -2)), 2.0)
	})
	t.Run("beyond a vertex measures to the vertex", func(t *testing.T) {
		geomtest.AssertNumber(t, square.DistanceTo(Pt(5, 6)), 5.0)
	})
	t.Run("inside and on the boundary are zero", func(t *testing.T) {
		assert.Equal(t, square.DistanceTo(Pt(1, 1)), 0.0)
		assert.Equal(t, square.DistanceTo(Pt(2, 1)), 0.0)
	})
	t.Run("a concave notch measures to the notch edges", func(t *testing.T) {
		notched := Pol([]Point[float64]{Pt(0.0, 0.0), Pt(4.0, 0.0), Pt(4.0, 4.0), Pt(2.0, 2.0), Pt(0.0, 4.0)})

		geomtest.AssertNumber(t, notched.DistanceTo(Pt(2.0, 4.0)), Sqrt2)
	})
	t.Run("an empty polygon is infinitely far", func(t *testing.T) {
		assert.True(t, math.IsInf(Pol[int](nil).DistanceTo(Pt(0, 0)), 1))
	})
	t.Run("zero exactly where Contains holds", func(t *testing.T) {
		for _, polygon := range polygonFixtures() {
			for _, p := range pointFixtures {
				assert.Equal(t, polygon.DistanceTo(p) == 0, polygon.Contains(p), fmt.Sprintf("%s → %s: ", polygon, p))
			}
		}
	})
}

func BenchmarkPolygon_DistanceTo(b *testing.B) {
	polygon := benchPolygon()
	point := Pt(150.0, 150.0)

	for b.Loop() {
		_ = polygon.DistanceTo(point)
	}
}

func TestPolygon_DistanceSquaredTo(t *testing.T) {
	square := Pol(squareVertices())

	t.Run("is the square of DistanceTo", func(t *testing.T) {
		geomtest.AssertNumber(t, square.DistanceSquaredTo(Pt(5, 6)), 25.0)
		geomtest.AssertNumber(t, square.DistanceSquaredTo(Pt(5, 1)), 9.0)
		assert.Equal(t, square.DistanceSquaredTo(Pt(1, 1)), 0.0)
	})
	t.Run("stays fractional for an integer T", func(t *testing.T) {
		geomtest.AssertNumber(t, Pol([]Point[int]{Pt(0, 0), Pt(2, 1)}).DistanceSquaredTo(Pt(0, 1)), 0.8)
	})
	t.Run("agrees with DistanceTo", func(t *testing.T) {
		for _, polygon := range polygonFixtures() {
			for _, p := range pointFixtures {
				geomtest.AssertNumber(t, polygon.DistanceSquaredTo(p), polygon.DistanceTo(p)*polygon.DistanceTo(p), fmt.Sprintf("%s → %s: ", polygon, p))
			}
		}
	})
}

func TestPolygon_Nearest(t *testing.T) {
	square := Pol(squareVertices())

	t.Run("the foot on the nearest edge", func(t *testing.T) {
		geomtest.AssertPoint(t, square.Nearest(Pt(5, 1)), Pt(2, 1))
		geomtest.AssertPoint(t, square.Nearest(Pt(5, 6)), Pt(2, 2))
	})
	t.Run("a point inside is its own nearest point", func(t *testing.T) {
		geomtest.AssertPoint(t, square.Nearest(Pt(1, 1)), Pt(1, 1))
	})
	t.Run("an empty polygon returns the zero point", func(t *testing.T) {
		geomtest.AssertPoint(t, Polygon[int]{}.Nearest(Pt(3, 4)), Pt(0, 0))
	})
	t.Run("over the fixtures", func(t *testing.T) {
		for _, polygon := range polygonFixtures() {
			for _, p := range pointFixtures {
				assertNearest[float64](t, polygon, p)
			}
		}
	})
}

func TestPolygon_Support(t *testing.T) {
	t.Run("the vertex reaching farthest", func(t *testing.T) {
		polygon := Pol(squareVertices())

		geomtest.AssertPoint(t, polygon.Support(Vec(1.0, 1.0)), Pt(2.0, 2.0))
		geomtest.AssertPoint(t, polygon.Support(Vec(-1.0, -1.0)), Pt(0.0, 0.0))
	})
	t.Run("a notched polygon answers as its hull", func(t *testing.T) {
		polygon := Pol(notchedVertices())

		for _, direction := range vectorFixtures {
			geomtest.AssertNumber(t, polygon.Support(direction).Vector().Dot(direction), polygon.ConvexHull().Support(direction).Vector().Dot(direction), direction.String()+": ")
		}
	})
	t.Run("an empty polygon gives the zero point", func(t *testing.T) {
		geomtest.AssertPoint(t, Polygon[int]{}.Support(Vec(1.0, 1.0)), Pt(0.0, 0.0))
	})
	t.Run("a NaN direction gives the zero point", func(t *testing.T) {
		geomtest.AssertPoint(t, Pol(squareVertices()).Support(Vec(math.NaN(), 1.0)), Pt(0.0, 0.0))
	})
	t.Run("allocates nothing", func(t *testing.T) {
		polygon, direction := Pol(squareVertices()), Vec(tenth, 0.7)

		assert.Allocates(t, func() {
			sinkBool = polygon.Support(direction).X > 0
		}, 0)
	})
}

func TestPolygon_Contains(t *testing.T) {
	square := Pol(squareVertices())

	t.Run("inside", func(t *testing.T) {
		assert.True(t, square.Contains(Pt(1, 1)))
	})
	t.Run("outside on every side", func(t *testing.T) {
		assert.False(t, square.Contains(Pt(-1, 1)))
		assert.False(t, square.Contains(Pt(3, 1)))
		assert.False(t, square.Contains(Pt(1, -1)))
		assert.False(t, square.Contains(Pt(1, 3)))
	})
	t.Run("boundary and vertices are included", func(t *testing.T) {
		assert.True(t, square.Contains(Pt(2, 1)))
		assert.True(t, square.Contains(Pt(0, 0)))
		assert.True(t, square.Contains(Pt(2, 2)))
	})
	t.Run("outside the extent is rejected on the point's own row", func(t *testing.T) {
		assert.False(t, square.Contains(Pt(-1, 0)))
		assert.False(t, square.Contains(Pt(3, 2)))
	})
	t.Run("edges running down and up count alike", func(t *testing.T) {
		clockwise := Pol([]Point[float64]{Pt(0.0, 0.0), Pt(2.0, 0.0), Pt(2.0, 2.0), Pt(0.0, 2.0)})
		counter := Pol([]Point[float64]{Pt(0.0, 2.0), Pt(2.0, 2.0), Pt(2.0, 0.0), Pt(0.0, 0.0)})

		for _, point := range []Point[float64]{Pt(1.0, 1.0), Pt(0.5, 1.5), Pt(1.9, 0.1)} {
			assert.True(t, clockwise.Contains(point), point.String())
			assert.True(t, counter.Contains(point), point.String())
		}
	})
	t.Run("ray through a vertex is counted once", func(t *testing.T) {
		diamond := Pol([]Point[int]{Pt(0, -2), Pt(2, 0), Pt(0, 2), Pt(-2, 0)})

		assert.True(t, diamond.Contains(Pt(-1, 0)))
		assert.False(t, diamond.Contains(Pt(-3, 0)))
		assert.False(t, diamond.Contains(Pt(3, 0)))
	})
	t.Run("concave notch is outside", func(t *testing.T) {
		notched := Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(4, 4), Pt(2, 1), Pt(0, 4)})

		assert.True(t, notched.Contains(Pt(1, 1)))
		assert.False(t, notched.Contains(Pt(2, 3)))
	})
	t.Run("float is tolerant at the boundary", func(t *testing.T) {
		triangle := Pol(triangleVertices())

		assert.True(t, triangle.Contains(Pt(2.0, 0.5)))
		assert.True(t, triangle.Contains(Pt(1.25, 0.25-Delta/2)))
		assert.False(t, triangle.Contains(Pt(1.25, 0.25-2*Delta)))
	})
	t.Run("degenerate polygons contain only their points", func(t *testing.T) {
		assert.False(t, Pol([]Point[int]{}).Contains(Pt(0, 0)))
		assert.True(t, Pol([]Point[int]{Pt(1, 1)}).Contains(Pt(1, 1)))
		assert.True(t, Pol([]Point[int]{Pt(0, 0), Pt(4, 0)}).Contains(Pt(2, 0)))
		assert.False(t, Pol([]Point[int]{Pt(0, 0), Pt(4, 0)}).Contains(Pt(2, 1)))
	})
}

func BenchmarkPolygon_Contains(b *testing.B) {
	polygon := benchPolygon()
	inside, outside, far := Pt(10.0, 20.0), Pt(99.0, 99.0), Pt(500.0, 500.0)

	b.Run("inside", func(b *testing.B) {
		for b.Loop() {
			sinkBool = polygon.Contains(inside)
		}
	})
	b.Run("outside within the extent", func(b *testing.B) {
		for b.Loop() {
			sinkBool = polygon.Contains(outside)
		}
	})
	b.Run("outside the extent", func(b *testing.B) {
		for b.Loop() {
			sinkBool = polygon.Contains(far)
		}
	})
}

func TestPolygon_ContainsCircle(t *testing.T) {
	notched := Pol(notchedVertices())

	t.Run("touching the sides and a reflex vertex from inside counts", func(t *testing.T) {
		assert.True(t, notched.ContainsCircle(Circ(Pt(4, 1), 1)))
		assert.True(t, notched.ContainsCircle(Circ(Pt(1, 4), 1)))
	})
	t.Run("reaching into the notch or past a side", func(t *testing.T) {
		assert.False(t, notched.Float().ContainsCircle(Circ(Pt(4.0, 1.0), 1.1)))
		assert.False(t, notched.ContainsCircle(Circ(Pt(4, 1), 2)))
	})
	t.Run("an empty polygon encloses nothing", func(t *testing.T) {
		assert.False(t, Pol[int](nil).ContainsCircle(Circ(Pt(0, 0), 0)))
	})
}

func TestPolygon_ContainsEllipse(t *testing.T) {
	ellipse := Ell(Pt(0.0, 0.0), Sz(2.0, 1.0), 0)

	t.Run("an ellipse touching every side from within counts, in either winding", func(t *testing.T) {
		square := []Point[float64]{Pt(-2.0, -1.0), Pt(2.0, -1.0), Pt(2.0, 1.0), Pt(-2.0, 1.0)}

		assert.True(t, Pol(square).ContainsEllipse(ellipse))
		assert.True(t, Pol(square).Reverse().ContainsEllipse(ellipse))
	})
	t.Run("an ellipse reaching out", func(t *testing.T) {
		assert.False(t, Pol([]Point[float64]{Pt(-2.0, -1.0), Pt(1.9, -1.0), Pt(1.9, 1.0), Pt(-2.0, 1.0)}).ContainsEllipse(ellipse))
	})
	t.Run("a repeated vertex bounds nothing", func(t *testing.T) {
		assert.True(t, Pol([]Point[float64]{Pt(-3.0, -2.0), Pt(3.0, -2.0), Pt(3.0, -2.0), Pt(3.0, 2.0), Pt(-3.0, 2.0)}).ContainsEllipse(ellipse))
	})
	t.Run("an ellipse in an arm of a polygon that is not convex", func(t *testing.T) {
		corner := Pol(cornerVertices())

		assert.True(t, corner.ContainsEllipse(Ell(Pt(1.0, 4.0), Sz(0.8, 1.5), 0)))
		assert.False(t, corner.ContainsEllipse(Ell(Pt(3.0, 3.0), Sz(1.5, 1.5), 0)))
	})
	t.Run("an empty polygon holds nothing", func(t *testing.T) {
		assert.False(t, Pol[float64](nil).ContainsEllipse(ellipse))
	})
	t.Run("int holds an ellipse touching every side", func(t *testing.T) {
		square := Pol([]Point[int]{Pt(-4, -2), Pt(4, -2), Pt(4, 2), Pt(-4, 2)})

		assert.True(t, square.ContainsEllipse(Ell(Pt(0, 0), Sz(4, 2), 0)))
		assert.False(t, square.ContainsEllipse(Ell(Pt(1, 0), Sz(4, 2), 0)))
	})
}

func TestPolygon_ContainsCapsule(t *testing.T) {
	corner := Pol(cornerVertices())

	t.Run("touching the edges from inside counts", func(t *testing.T) {
		assert.True(t, corner.ContainsCapsule(Cap(Pt(1.0, 1.0), Pt(5.0, 1.0), 1.0)))
		assert.True(t, corner.ContainsCapsule(Cap(Pt(1.0, 1.0), Pt(1.0, 5.0), 1.0)))
	})
	t.Run("a radius reaching past an edge", func(t *testing.T) {
		assert.False(t, corner.ContainsCapsule(Cap(Pt(1.0, 1.0), Pt(5.0, 1.0), 1.5)))
	})
	t.Run("a segment leaving through the notch", func(t *testing.T) {
		assert.False(t, corner.ContainsCapsule(Cap(Pt(5.0, 1.0), Pt(1.0, 5.0), 0.5)))
	})
	t.Run("a capsule of no radius is its segment", func(t *testing.T) {
		assert.True(t, corner.ContainsCapsule(Cap(Pt(0.0, 0.0), Pt(6.0, 0.0), 0.0)))
	})
	t.Run("an empty polygon encloses nothing", func(t *testing.T) {
		assert.False(t, Pol[float64](nil).ContainsCapsule(Cap(Pt(1.0, 1.0), Pt(1.0, 1.0), 0.0)))
	})
}

func TestPolygon_ContainsSector(t *testing.T) {
	t.Run("a sector within it, touching its edges from inside", func(t *testing.T) {
		assert.True(t, Pol([]Point[float64]{Pt(0.0, 0.0), Pt(6.0, 0.0), Pt(6.0, 6.0), Pt(0.0, 6.0)}).ContainsSector(quarterSector()))
		assert.True(t, Pol([]Point[float64]{Pt(0.0, 0.0), Pt(5.0, 0.0), Pt(5.0, 5.0), Pt(0.0, 5.0)}).ContainsSector(quarterSector()))
	})
	t.Run("an edge cutting the arc off, and a sector turned out of a corner", func(t *testing.T) {
		assert.False(t, Pol([]Point[float64]{Pt(0.0, 0.0), Pt(5.0, 0.0), Pt(0.0, 5.0)}).ContainsSector(quarterSector()))
		assert.False(t, Pol([]Point[float64]{Pt(0.0, 0.0), Pt(6.0, 0.0), Pt(6.0, 6.0), Pt(0.0, 6.0)}).ContainsSector(Sect(Pt(0.0, 0.0), 5.0, Pi, Pi/2)))
		assert.False(t, Pol([]Point[float64]{Pt(1.0, 1.0), Pt(6.0, 1.0), Pt(6.0, 6.0), Pt(1.0, 6.0)}).ContainsSector(quarterSector()))
	})
	t.Run("a polygon that is not convex reaching into the notch of a sector past half a turn, and past it", func(t *testing.T) {
		assert.True(t, Pol([]Point[float64]{Pt(-6.0, -6.0), Pt(6.0, -6.0), Pt(3.0, 0.0), Pt(6.0, 6.0), Pt(-6.0, 6.0)}).ContainsSector(notchedSector()))
		assert.False(t, Pol([]Point[float64]{Pt(-6.0, -6.0), Pt(6.0, -6.0), Pt(-1.0, 0.0), Pt(6.0, 6.0), Pt(-6.0, 6.0)}).ContainsSector(notchedSector()))
	})
	t.Run("an empty polygon encloses nothing", func(t *testing.T) {
		assert.False(t, Pol([]Point[float64]{}).ContainsSector(quarterSector()))
	})
	t.Run("int", func(t *testing.T) {
		assert.True(t, Pol([]Point[int]{Pt(0, 0), Pt(5, 0), Pt(5, 5), Pt(0, 5)}).ContainsSector(Sect(Pt(0, 0), 5, 0, Pi/2)))
		assert.False(t, Pol([]Point[int]{Pt(0, 0), Pt(5, 0), Pt(0, 5)}).ContainsSector(Sect(Pt(0, 0), 5, 0, Pi/2)))
	})
	t.Run("int tests the arc ends before they are rounded", func(t *testing.T) {
		square := Pol([]Point[int]{Pt(0, 0), Pt(10, 0), Pt(10, 10), Pt(0, 10)})

		assert.False(t, square.ContainsSector(Sect(Pt(0, 5), 1, 1.6, 0.3)))
		assert.True(t, square.ContainsSector(Sect(Pt(5, 5), 1, 1.6, 0.3)))
	})
}

func TestPolygon_ContainsSegment(t *testing.T) {
	backward := notchedVertices()
	slices.Reverse(backward)
	notched, reversed := Pol(notchedVertices()), Pol(backward)

	t.Run("inside and along an edge", func(t *testing.T) {
		assert.True(t, notched.ContainsSegment(Seg(Pt(1, 1), Pt(7, 1))))
		assert.True(t, notched.ContainsSegment(Seg(Pt(0, 0), Pt(8, 0))))
	})
	t.Run("an endpoint in the notch", func(t *testing.T) {
		assert.False(t, notched.ContainsSegment(Seg(Pt(1, 7), Pt(4, 7))))
	})
	t.Run("crossing the edges of the notch", func(t *testing.T) {
		assert.False(t, notched.ContainsSegment(Seg(Pt(1, 5), Pt(7, 5))))
	})
	t.Run("leaving through two reflex vertices without crossing an edge", func(t *testing.T) {
		assert.False(t, notched.ContainsSegment(Seg(Pt(1, 4), Pt(7, 4))))
		assert.False(t, reversed.ContainsSegment(Seg(Pt(1, 4), Pt(7, 4))))
	})
	t.Run("a chord across the notch, touching an edge at each end", func(t *testing.T) {
		assert.False(t, notched.ContainsSegment(Seg(Pt(3, 3), Pt(5, 3))))
		assert.False(t, reversed.ContainsSegment(Seg(Pt(3, 3), Pt(5, 3))))
	})
	t.Run("passing a reflex vertex without leaving", func(t *testing.T) {
		assert.True(t, notched.ContainsSegment(Seg(Pt(1, 2), Pt(7, 2))))
		assert.True(t, reversed.ContainsSegment(Seg(Pt(1, 2), Pt(7, 2))))
	})
	t.Run("ending on a reflex vertex", func(t *testing.T) {
		assert.True(t, notched.ContainsSegment(Seg(Pt(1, 4), Pt(2, 4))))
		assert.True(t, notched.ContainsSegment(Seg(Pt(4, 0), Pt(4, 2))))
	})
	t.Run("an empty polygon encloses nothing", func(t *testing.T) {
		assert.False(t, Pol[int](nil).ContainsSegment(Seg(Pt(0, 0), Pt(0, 0))))
	})
	t.Run("every point of an enclosed segment is contained", func(t *testing.T) {
		for _, p := range append(outlineFixtures(), notched.Float()) {
			for _, s := range segmentFixtures {
				if !p.ContainsSegment(s) {
					continue
				}

				for i := range 9 {
					assert.True(t, p.Contains(s.PointAt(float64(i)/8)), fmt.Sprintf("%s → %s: ", p, s))
				}
			}
		}
	})
	t.Run("a repeated reflex vertex keeps both its sides", func(t *testing.T) {
		through := Seg(Pt(1, 3), Pt(3, 1))

		for _, vertices := range [][]Point[int]{
			{Pt(0, 0), Pt(4, 0), Pt(4, 2), Pt(2, 2), Pt(2, 2), Pt(2, 4), Pt(0, 4)},
			{Pt(2, 2), Pt(2, 4), Pt(0, 4), Pt(0, 0), Pt(4, 0), Pt(4, 2), Pt(2, 2)},
		} {
			assert.True(t, Pol(vertices).ContainsSegment(through), fmt.Sprintf("%s: ", Pol(vertices)))
		}
	})
}

func TestPolygon_ContainsPolyline(t *testing.T) {
	notched := Pol(notchedVertices())

	t.Run("a path around the notch", func(t *testing.T) {
		assert.True(t, notched.ContainsPolyline(PolLn([]Point[int]{Pt(1, 7), Pt(1, 1), Pt(7, 1), Pt(7, 7)})))
	})
	t.Run("a path with an edge across the notch between vertices within", func(t *testing.T) {
		assert.False(t, notched.ContainsPolyline(PolLn([]Point[int]{Pt(1, 1), Pt(1, 7), Pt(7, 7)})))
	})
	testPathAsSegment(t, polygonFixtures(), Polygon[float64].ContainsPolyline, Polygon[float64].ContainsSegment)
	testClosedPathAsPolygon(t, polygonFixtures(), Polygon[float64].ContainsPolyline, Polygon[float64].ContainsPolygon)
}

func TestPolygon_ContainsPolygon(t *testing.T) {
	notched := Pol(notchedVertices())

	t.Run("inside and across the notch", func(t *testing.T) {
		assert.True(t, notched.ContainsPolygon(Pol([]Point[int]{Pt(1, 1), Pt(7, 1), Pt(4, 0)})))
		assert.False(t, notched.ContainsPolygon(Pol([]Point[int]{Pt(1, 3), Pt(7, 3), Pt(4, 1)})))
	})
	t.Run("an empty polygon on either side encloses nothing", func(t *testing.T) {
		assert.False(t, notched.ContainsPolygon(Pol[int](nil)))
		assert.False(t, Pol[int](nil).ContainsPolygon(notched))
	})
	t.Run("a polygon with repeated vertices encloses itself", func(t *testing.T) {
		for _, vertices := range [][]Point[int]{
			{Pt(0, 0), Pt(4, 0), Pt(4, 2), Pt(2, 2), Pt(2, 2), Pt(2, 4), Pt(0, 4)},
			{Pt(0, 0), Pt(4, 0), Pt(4, 2), Pt(2, 2), Pt(2, 4), Pt(0, 4), Pt(0, 0)},
		} {
			assert.True(t, Pol(vertices).ContainsPolygon(Pol(vertices)), fmt.Sprintf("%s: ", Pol(vertices)))
		}
	})
}

func TestPolygon_ContainsRectangle(t *testing.T) {
	notched := Pol(notchedVertices())

	t.Run("an edge along the bottom vertex of the notch stays inside", func(t *testing.T) {
		assert.True(t, notched.ContainsRectangle(Rect(Pt(4, 1), Sz(6, 2), 0)))
		assert.False(t, notched.ContainsRectangle(Rect(Pt(4, 2), Sz(6, 2), 0)))
	})
}

func TestPolygon_ContainsRegularPolygon(t *testing.T) {
	notched := Pol(notchedVertices())

	t.Run("beside the notch and reaching into it", func(t *testing.T) {
		assert.True(t, notched.ContainsRegularPolygon(RegPol(Pt(2, 2), Sz(1, 1), 4, 0, 0)))
		assert.False(t, notched.ContainsRegularPolygon(RegPol(Pt(4, 2), Sz(2, 2), 4, 0, 0)))
	})
	t.Run("an empty polygon is enclosed by nothing", func(t *testing.T) {
		assert.False(t, notched.ContainsRegularPolygon(RegPol(Pt(2, 2), Sz(1, 1), 0, 0, 0)))
	})
	t.Run("allocates nothing", func(t *testing.T) {
		inside := RegPol(Pt(2, 2), Sz(1, 1), 6, Pi/5, 0)

		assert.Allocates(t, func() {
			sinkBool = notched.ContainsRegularPolygon(inside)
		}, 0)
	})
}

func TestPolygon_ContainsBox(t *testing.T) {
	notched := Pol(notchedVertices())

	t.Run("below the notch and across it", func(t *testing.T) {
		assert.True(t, notched.ContainsBox(BoxFromMinMax(Pt(1, 0), Pt(7, 2))))
		assert.False(t, notched.ContainsBox(BoxFromMinMax(Pt(1, 1), Pt(7, 3))))
	})
}

func TestPolygon_IntersectsCircle(t *testing.T) {
	t.Run("mirrors Circle.IntersectsPolygon", func(t *testing.T) {
		for _, p := range polygonFixtures() {
			for _, c := range circleFixtures {
				assert.Equal(t, p.IntersectsCircle(c), c.IntersectsPolygon(p), fmt.Sprintf("%s → %s: ", p, c))
			}
		}
	})
}

func TestPolygon_IntersectsEllipse(t *testing.T) {
	t.Run("mirrors Ellipse.IntersectsPolygon", func(t *testing.T) {
		for _, p := range polygonFixtures() {
			for _, e := range ellipseFixtures {
				assert.Equal(t, p.IntersectsEllipse(e), e.IntersectsPolygon(p), fmt.Sprintf("%s → %s: ", p, e))
			}
		}
	})
}

func TestPolygon_IntersectsCapsule(t *testing.T) {
	t.Run("mirrors Capsule.IntersectsPolygon", func(t *testing.T) {
		for _, shape := range polygonFixtures() {
			for _, c := range capsuleFixtures {
				assert.Equal(t, shape.IntersectsCapsule(c), c.IntersectsPolygon(shape), fmt.Sprintf("%s → %s: ", shape, c))
			}
		}
	})
}

func TestPolygon_IntersectsSegment(t *testing.T) {
	t.Run("mirrors Segment.IntersectsPolygon", func(t *testing.T) {
		for _, p := range polygonFixtures() {
			for _, s := range segmentFixtures {
				assert.Equal(t, p.IntersectsSegment(s), s.IntersectsPolygon(p), fmt.Sprintf("%s → %s: ", p, s))
			}
		}
	})
}

func TestPolygon_IntersectsRay(t *testing.T) {
	t.Run("mirrors Ray.IntersectsPolygon", func(t *testing.T) {
		for _, p := range polygonFixtures() {
			for _, r := range rayFixtures {
				assert.Equal(t, p.IntersectsRay(r), r.IntersectsPolygon(p), fmt.Sprintf("%s → %s: ", p, r))
			}
		}
	})
}

func TestPolygon_IntersectsLine(t *testing.T) {
	t.Run("mirrors Line.IntersectsPolygon", func(t *testing.T) {
		for _, p := range polygonFixtures() {
			for _, l := range lineFixtures {
				assert.Equal(t, p.IntersectsLine(l), l.IntersectsPolygon(p), fmt.Sprintf("%s → %s: ", p, l))
			}
		}
	})
}

func TestPolygon_IntersectsPolyline(t *testing.T) {
	t.Run("mirrors Polyline.IntersectsPolygon", func(t *testing.T) {
		for _, p := range polygonFixtures() {
			for _, q := range polylineFixtures() {
				assert.Equal(t, p.IntersectsPolyline(q), q.IntersectsPolygon(p), fmt.Sprintf("%s → %s: ", p, q))
			}
		}
	})
}

func TestPolygon_IntersectsPolygon(t *testing.T) {
	square := Pol(squareVertices())

	t.Run("overlapping", func(t *testing.T) {
		assert.True(t, square.IntersectsPolygon(square.Translate(Vec(1, 1))))
	})
	t.Run("apart", func(t *testing.T) {
		assert.False(t, square.IntersectsPolygon(square.Translate(Vec(3, 0))))
	})
	t.Run("a shared edge counts", func(t *testing.T) {
		assert.True(t, square.IntersectsPolygon(square.Translate(Vec(2, 0))))
	})
	t.Run("one contained in the other", func(t *testing.T) {
		assert.True(t, square.IntersectsPolygon(Pol([]Point[int]{Pt(1, 1), Pt(1, 1)})))
		assert.True(t, Pol([]Point[int]{Pt(1, 1), Pt(1, 1)}).IntersectsPolygon(square))
	})
	t.Run("edges crossing without a vertex inside", func(t *testing.T) {
		cross := Pol([]Point[int]{Pt(-1, 1), Pt(3, 1), Pt(3, 1), Pt(-1, 1)})
		plus := Pol([]Point[int]{Pt(1, -1), Pt(1, 3), Pt(1, 3), Pt(1, -1)})

		assert.True(t, cross.IntersectsPolygon(plus))
	})
	t.Run("an empty polygon intersects nothing", func(t *testing.T) {
		assert.False(t, square.IntersectsPolygon(Pol[int](nil)))
		assert.False(t, Pol[int](nil).IntersectsPolygon(square))
	})
	t.Run("symmetric", func(t *testing.T) {
		for _, a := range polygonFixtures() {
			for _, b := range polygonFixtures() {
				assert.Equal(t, a.IntersectsPolygon(b), b.IntersectsPolygon(a), fmt.Sprintf("%s → %s: ", a, b))
			}
		}
	})
}

func BenchmarkPolygon_IntersectsPolygon(b *testing.B) {
	polygon := benchPolygon()
	overlapping := polygon.Translate(Vec(150.0, 0.0))
	apartWithinBounds := polygon.Translate(Vec(150.0, 150.0))
	apart := polygon.Translate(Vec(300.0, 0.0))

	b.Run("overlapping", func(b *testing.B) {
		for b.Loop() {
			sinkBool = polygon.IntersectsPolygon(overlapping)
		}
	})
	b.Run("apart within overlapping bounds", func(b *testing.B) {
		for b.Loop() {
			sinkBool = polygon.IntersectsPolygon(apartWithinBounds)
		}
	})
	b.Run("apart", func(b *testing.B) {
		for b.Loop() {
			sinkBool = polygon.IntersectsPolygon(apart)
		}
	})
}

func TestPolygon_IntersectsRectangle(t *testing.T) {
	square := Pol(squareVertices())

	t.Run("overlapping", func(t *testing.T) {
		assert.True(t, square.IntersectsRectangle(Rect(Pt(2, 2), Sz(2, 2), 0)))
	})
	t.Run("apart", func(t *testing.T) {
		assert.False(t, square.IntersectsRectangle(Rect(Pt(4, 4), Sz(2, 2), 0)))
	})
	t.Run("one contained in the other", func(t *testing.T) {
		assert.True(t, square.IntersectsRectangle(Rect(Pt(1, 1), Sz(20, 20), 0)))
		assert.True(t, square.IntersectsRectangle(Rect(Pt(1, 1), Sz(1, 1), 0)))
	})
	t.Run("edges crossing without a corner inside", func(t *testing.T) {
		assert.True(t, square.IntersectsRectangle(Rect(Pt(1, 1), Sz(6, 1), 0)))
	})
	t.Run("an empty polygon intersects nothing", func(t *testing.T) {
		assert.False(t, Pol[int](nil).IntersectsRectangle(Rect(Pt(1, 1), Sz(2, 2), 0)))
	})
	t.Run("matches the rectangle as a polygon", func(t *testing.T) {
		for _, p := range polygonFixtures() {
			for _, r := range rectFixtures {
				assert.Equal(t, p.IntersectsRectangle(r), p.IntersectsPolygon(r.Polygon()), fmt.Sprintf("%s → %s: ", p, r))
			}
		}
	})
}

func TestPolygon_IntersectsRegularPolygon(t *testing.T) {
	square := Pol(squareVertices())

	t.Run("overlapping", func(t *testing.T) {
		assert.True(t, square.IntersectsRegularPolygon(RegPol(Pt(2, 2), Sz(2, 2), 4, 0, 0)))
	})
	t.Run("apart", func(t *testing.T) {
		assert.False(t, square.IntersectsRegularPolygon(RegPol(Pt(5, 5), Sz(2, 2), 4, 0, 0)))
	})
	t.Run("apart within overlapping bounds", func(t *testing.T) {
		assert.False(t, square.IntersectsRegularPolygon(RegPol(Pt(4, 4), Sz(2, 2), 4, 0, 0)))
	})
	t.Run("one contained in the other", func(t *testing.T) {
		assert.True(t, square.IntersectsRegularPolygon(RegPol(Pt(1, 1), Sz(20, 20), 6, 0, 0)))
		assert.True(t, square.IntersectsRegularPolygon(RegPol(Pt(1, 1), Sz(1, 1), 3, 0, 0)))
	})
	t.Run("edges crossing without a vertex inside", func(t *testing.T) {
		assert.True(t, square.IntersectsRegularPolygon(RegPol(Pt(1, 1), Sz(1, 20), 4, 0, 0)))
	})
	t.Run("an empty polygon on either side intersects nothing", func(t *testing.T) {
		assert.False(t, Pol[int](nil).IntersectsRegularPolygon(RegPol(Pt(1, 1), Sz(2, 2), 4, 0, 0)))
		assert.False(t, square.IntersectsRegularPolygon(RegPol(Pt(1, 1), Sz(2, 2), 0, 0, 0)))
	})
	t.Run("matches the polygon of the vertices", func(t *testing.T) {
		for _, p := range polygonFixtures() {
			for _, rp := range regularPolygonFixtures {
				assert.Equal(t, p.IntersectsRegularPolygon(rp), p.IntersectsPolygon(rp.Polygon()), fmt.Sprintf("%s → %s: ", p, rp))
			}
		}
	})
}

func TestPolygon_IntersectsBox(t *testing.T) {
	square := Pol(squareVertices())

	t.Run("overlapping", func(t *testing.T) {
		assert.True(t, square.IntersectsBox(BoxFromMinMax(Pt(1, 1), Pt(3, 3))))
	})
	t.Run("apart", func(t *testing.T) {
		assert.False(t, square.IntersectsBox(BoxFromMinMax(Pt(3, 3), Pt(5, 5))))
	})
	t.Run("one contained in the other", func(t *testing.T) {
		assert.True(t, square.IntersectsBox(BoxFromMinMax(Pt(-9, -9), Pt(11, 11))))
	})
	t.Run("an empty polygon intersects nothing", func(t *testing.T) {
		assert.False(t, Pol[int](nil).IntersectsBox(BoxFromMinMax(Pt(0, 0), Pt(2, 2))))
	})
	t.Run("matches the box as a polygon", func(t *testing.T) {
		for _, p := range polygonFixtures() {
			for _, b := range boxFixtures {
				assert.Equal(t, p.IntersectsBox(b), p.IntersectsPolygon(b.Rectangle().Polygon()), fmt.Sprintf("%s → %s: ", p, b))
			}
		}
	})
}

func TestPolygon_IntersectionSegment(t *testing.T) {
	t.Run("matches Segment.IntersectionPolygon", func(t *testing.T) {
		for _, p := range polygonFixtures() {
			for _, s := range segmentFixtures {
				geomtest.AssertVertices(t, p.IntersectionSegment(s), s.IntersectionPolygon(p), fmt.Sprintf("%s → %s: ", p, s))
			}
		}
	})
}

func TestPolygon_IntersectionRay(t *testing.T) {
	t.Run("matches Ray.IntersectionPolygon", func(t *testing.T) {
		for _, p := range polygonFixtures() {
			for _, r := range rayFixtures {
				geomtest.AssertVertices(t, p.IntersectionRay(r), r.IntersectionPolygon(p), fmt.Sprintf("%s → %s: ", p, r))
			}
		}
	})
}

func TestPolygon_IntersectionLine(t *testing.T) {
	t.Run("matches Line.IntersectionPolygon", func(t *testing.T) {
		for _, p := range polygonFixtures() {
			for _, l := range lineFixtures {
				geomtest.AssertVertices(t, p.IntersectionLine(l), l.IntersectionPolygon(p), fmt.Sprintf("%s → %s: ", p, l))
			}
		}
	})
}

func TestPolygon_IntersectionPolyline(t *testing.T) {
	t.Run("mirrors Polyline.IntersectionPolygon", func(t *testing.T) {
		for _, p := range polygonFixtures() {
			for _, q := range polylineFixtures() {
				geomtest.AssertVertices(t, p.IntersectionPolyline(q), q.IntersectionPolygon(p), fmt.Sprintf("%s → %s: ", p, q))
			}
		}
	})
}

func TestPolygon_CollideCircle(t *testing.T) {
	t.Run("reaching half a unit into the circle it parts along X, at one point", func(t *testing.T) {
		contact, ok := Pol([]Point[float64]{Pt(-1.0, -1.0), Pt(1.0, -1.0), Pt(1.0, 1.0), Pt(-1.0, 1.0)}).CollideCircle(Circ(Pt(2.5, 0.0), 2.0))

		assert.True(t, ok)
		geomtest.AssertVector(t, contact.Normal, Vec(-1.0, 0.0))
		geomtest.AssertNumber(t, contact.Depth, 0.5)
		assertContactPoints(t, contact, Pt(0.5, 0.0))
	})
	testCollide(t, Polygon[float64].CollideCircle, polygonFixtures(), circleFixtures)
	testCollideExact(t, polygonFixtures(), circleFixtures)
}

func TestPolygon_CollideEllipse(t *testing.T) {
	testCollide(t, Polygon[float64].CollideEllipse, polygonFixtures(), ellipseFixtures)
}

func TestPolygon_CollideCapsule(t *testing.T) {
	t.Run("reaching half a unit into the capsule it parts along X, at the ends of the side they share as the supports find them", func(t *testing.T) {
		contact, ok := Pol([]Point[float64]{Pt(-1.0, -1.0), Pt(1.0, -1.0), Pt(1.0, 1.0), Pt(-1.0, 1.0)}).CollideCapsule(Cap(Pt(2.5, -3.0), Pt(2.5, 3.0), 2.0))

		assert.True(t, ok)
		geomtest.AssertVector(t, contact.Normal, Vec(-1.0, 0.0))
		geomtest.AssertNumber(t, contact.Depth, 0.5)
		assert.Equal(t, contact.Points.Count, 2)
		for point := range contact.Points.All() {
			assert.Less(t, math.Min(point.DistanceTo(Pt(0.5, -1.0)), point.DistanceTo(Pt(0.5, 1.0))), 1e-5, point.String()+": ")
		}
	})
	testCollide(t, Polygon[float64].CollideCapsule, polygonFixtures(), capsuleFixtures)
}

func TestPolygon_CollideSector(t *testing.T) {
	t.Run("reaching half a unit into the sector it parts along X, at the ends of the side they share", func(t *testing.T) {
		contact, ok := Pol([]Point[float64]{Pt(-1.0, -1.0), Pt(1.0, -1.0), Pt(1.0, 1.0), Pt(-1.0, 1.0)}).CollideSector(Sect(Pt(0.5, 0.0), 3.0, -Pi/2, Pi))

		assert.True(t, ok)
		geomtest.AssertVector(t, contact.Normal, Vec(-1.0, 0.0))
		geomtest.AssertNumber(t, contact.Depth, 0.5)
		assertContactPoints(t, contact, Pt(0.5, -1.0), Pt(0.5, 1.0))
	})
	testCollide(t, Polygon[float64].CollideSector, polygonFixtures(), sectorFixtures())
}

func TestPolygon_CollideSegment(t *testing.T) {
	t.Run("reaching half a unit into the segment it parts along X, at the ends of the side they share", func(t *testing.T) {
		contact, ok := Pol([]Point[float64]{Pt(-1.0, -1.0), Pt(1.0, -1.0), Pt(1.0, 1.0), Pt(-1.0, 1.0)}).CollideSegment(Seg(Pt(0.5, -3.0), Pt(0.5, 3.0)))

		assert.True(t, ok)
		geomtest.AssertVector(t, contact.Normal, Vec(-1.0, 0.0))
		geomtest.AssertNumber(t, contact.Depth, 0.5)
		assertContactPoints(t, contact, Pt(0.5, -1.0), Pt(0.5, 1.0))
	})
	testCollide(t, Polygon[float64].CollideSegment, polygonFixtures(), segmentFixtures)
}

func TestPolygon_CollidePolygon(t *testing.T) {
	t.Run("reaching half a unit into the polygon it parts along X, at the ends of the side they share", func(t *testing.T) {
		contact, ok := Pol([]Point[float64]{Pt(-1.0, -1.0), Pt(1.0, -1.0), Pt(1.0, 1.0), Pt(-1.0, 1.0)}).CollidePolygon(Pol([]Point[float64]{Pt(0.5, -3.0), Pt(4.0, -3.0), Pt(4.0, 3.0), Pt(0.5, 3.0)}))

		assert.True(t, ok)
		geomtest.AssertVector(t, contact.Normal, Vec(-1.0, 0.0))
		geomtest.AssertNumber(t, contact.Depth, 0.5)
		assertContactPoints(t, contact, Pt(0.5, -1.0), Pt(0.5, 1.0))
	})
	testCollide(t, Polygon[float64].CollidePolygon, polygonFixtures(), polygonFixtures())
}

func TestPolygon_CollideRectangle(t *testing.T) {
	t.Run("reaching half a unit into the rectangle it parts along X, at the ends of the side they share", func(t *testing.T) {
		contact, ok := Pol([]Point[float64]{Pt(-1.0, -1.0), Pt(1.0, -1.0), Pt(1.0, 1.0), Pt(-1.0, 1.0)}).CollideRectangle(Rect(Pt(2.25, 0.0), Sz(3.5, 6.0), 0))

		assert.True(t, ok)
		geomtest.AssertVector(t, contact.Normal, Vec(-1.0, 0.0))
		geomtest.AssertNumber(t, contact.Depth, 0.5)
		assertContactPoints(t, contact, Pt(0.5, -1.0), Pt(0.5, 1.0))
	})
	testCollide(t, Polygon[float64].CollideRectangle, polygonFixtures(), rectFixtures)
}

func TestPolygon_CollideRegularPolygon(t *testing.T) {
	t.Run("reaching half a unit into the regular polygon it parts along X, at the ends of the side they share", func(t *testing.T) {
		contact, ok := Pol([]Point[float64]{Pt(-1.0, -1.0), Pt(1.0, -1.0), Pt(1.0, 1.0), Pt(-1.0, 1.0)}).CollideRegularPolygon(RegPol(Pt(3.5, 0.0), Sz(3*math.Sqrt2, 3*math.Sqrt2), 4, 0, Pi/4))

		assert.True(t, ok)
		geomtest.AssertVector(t, contact.Normal, Vec(-1.0, 0.0))
		geomtest.AssertNumber(t, contact.Depth, 0.5)
		assertContactPoints(t, contact, Pt(0.5, -1.0), Pt(0.5, 1.0))
	})
	testCollide(t, Polygon[float64].CollideRegularPolygon, polygonFixtures(), regularPolygonFixtures)
}

func TestPolygon_CollideBox(t *testing.T) {
	t.Run("reaching half a unit into the box it parts along X, at the ends of the side they share", func(t *testing.T) {
		contact, ok := Pol([]Point[float64]{Pt(-1.0, -1.0), Pt(1.0, -1.0), Pt(1.0, 1.0), Pt(-1.0, 1.0)}).CollideBox(BoxFromMinMax(Pt(0.5, -3.0), Pt(4.0, 3.0)))

		assert.True(t, ok)
		geomtest.AssertVector(t, contact.Normal, Vec(-1.0, 0.0))
		geomtest.AssertNumber(t, contact.Depth, 0.5)
		assertContactPoints(t, contact, Pt(0.5, -1.0), Pt(0.5, 1.0))
	})
	testCollide(t, Polygon[float64].CollideBox, polygonFixtures(), boxFixtures)
}

func TestPolygon_ClipPolygon(t *testing.T) {
	square := Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(4, 4), Pt(0, 4)})
	notched := Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(4, 4), Pt(2, 1), Pt(0, 4)})
	triangle := Pol([]Point[int]{Pt(2, -2), Pt(6, 2), Pt(2, 6)})

	t.Run("is the part within both, in the winding of the polygon", func(t *testing.T) {
		part, ok := square.ClipPolygon(triangle)

		assert.True(t, ok)
		geomtest.AssertPolygon(t, part, Pol([]Point[int]{Pt(2, 0), Pt(4, 0), Pt(4, 4), Pt(2, 4)}))
	})
	t.Run("a region wound the other way cuts alike", func(t *testing.T) {
		part, ok := square.ClipPolygon(Pol([]Point[int]{Pt(2, 6), Pt(6, 2), Pt(2, -2)}))

		assert.True(t, ok)
		geomtest.AssertPolygon(t, part, Pol([]Point[int]{Pt(2, 0), Pt(4, 0), Pt(4, 4), Pt(2, 4)}))
	})
	t.Run("the concave one is cut, whichever asks", func(t *testing.T) {
		expected := Pol([]Point[int]{Pt(2, 0), Pt(4, 0), Pt(4, 4), Pt(2, 1)})

		part, ok := notched.ClipPolygon(triangle)

		assert.True(t, ok)
		geomtest.AssertPolygon(t, part, expected)

		part, ok = triangle.ClipPolygon(notched)

		assert.True(t, ok)
		geomtest.AssertPolygon(t, part, expected)
	})
	t.Run("two concave polygons have no part", func(t *testing.T) {
		part, ok := notched.ClipPolygon(notched)

		assert.False(t, ok)
		assert.Nil(t, part.Points)
	})
	t.Run("a region with a repeated vertex cuts by its other edges", func(t *testing.T) {
		part, ok := square.ClipPolygon(Pol([]Point[int]{Pt(2, -2), Pt(2, -2), Pt(6, 2), Pt(2, 6)}))

		assert.True(t, ok)
		geomtest.AssertPolygon(t, part, Pol([]Point[int]{Pt(2, 0), Pt(4, 0), Pt(4, 4), Pt(2, 4)}))
	})
	t.Run("an int polygon at a sharp corner is rounded once, the same from either side", func(t *testing.T) {
		a := Pol([]Point[int]{Pt(19, 27), Pt(19, 26), Pt(26, 6), Pt(29, 28)})
		b := Pol([]Point[int]{Pt(2, 5), Pt(3, 1), Pt(25, 22)})
		ab, _ := a.ClipPolygon(b)
		ba, _ := b.ClipPolygon(a)

		geomtest.AssertVertices(t, ab.Points, []Point[int]{Pt(21, 19), Pt(22, 19), Pt(25, 22)})
		geomtest.AssertVertices(t, ba.Points, ab.Points)
		for _, vertex := range ab.Points {
			assert.LessOrEqual(t, Distance[int](Circ(vertex, 0), a), 0.5, vertex.String()+": ")
			assert.LessOrEqual(t, Distance[int](Circ(vertex, 0), b), 0.5, vertex.String()+": ")
		}
	})
	t.Run("polygons apart have no part", func(t *testing.T) {
		_, ok := square.ClipPolygon(Pol([]Point[int]{Pt(10, 10), Pt(12, 10), Pt(12, 12)}))

		assert.False(t, ok)
	})
	t.Run("over the fixtures", func(t *testing.T) {
		for _, p := range polygonFixtures() {
			for _, region := range polygonFixtures() {
				part, ok := p.ClipPolygon(region)
				message := fmt.Sprintf("%s → %s: ", p, region)

				assertPolygonClipped(t, p, part, ok, p.IntersectsPolygon(region) && (p.IsConvex() || region.IsConvex()), region.Contains, region.Area(), message)
			}
		}
	})
}

func TestPolygon_AppendClipPolygon(t *testing.T) {
	square := Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(4, 4), Pt(0, 4)})
	triangle := Pol([]Point[int]{Pt(2, -2), Pt(6, 2), Pt(2, 6)})

	t.Run("appends the part after the points in dst", func(t *testing.T) {
		geomtest.AssertVertices(t, square.AppendClipPolygon([]Point[int]{Pt(9, 9)}, triangle), []Point[int]{Pt(9, 9), Pt(2, 0), Pt(4, 0), Pt(4, 4), Pt(2, 4)})
	})
	t.Run("no part leaves dst as it is", func(t *testing.T) {
		assert.Nil(t, square.AppendClipPolygon(nil, Pol([]Point[int]{Pt(10, 10), Pt(12, 10), Pt(12, 12)})))
	})
	t.Run("a buffer with room allocates nothing and a convex polygon allocates once", func(t *testing.T) {
		buffer, floats := make([]Point[int], 0, 2*(len(square.Points)+len(triangle.Points))), make([]Point[float64], 0, 2*(len(square.Points)+len(triangle.Points)))
		floatSquare, floatRegion := square.Float(), triangle.Float()

		assert.Allocates(t, func() {
			sinkPoints = square.AppendClipPolygon(buffer[:0], triangle)
		}, 0)
		assert.Allocates(t, func() {
			sinkPoints = square.AppendClipPolygon(nil, triangle)
		}, 1)
		assert.Allocates(t, func() {
			sinkFloatPoints = floatSquare.AppendClipPolygon(floats[:0], floatRegion)
		}, 0)
	})
}

func TestPolygon_ClipRectangle(t *testing.T) {
	square := Pol([]Point[float64]{Pt(0.0, 0.0), Pt(4.0, 0.0), Pt(4.0, 4.0), Pt(0.0, 4.0)})

	t.Run("is the part inside a turned rectangle", func(t *testing.T) {
		part, ok := square.ClipRectangle(Rect(Pt(4.0, 2.0), Sz(4.0, 4.0), 0).Rotate(Pi / 4))
		reach := 4 - 2*Sqrt2

		assert.True(t, ok)
		geomtest.AssertPolygon(t, part, Pol([]Point[float64]{Pt(reach, 2.0), Pt(reach+2, 0.0), Pt(4.0, 0.0), Pt(4.0, 4.0), Pt(reach+2, 4.0)}))
	})
	t.Run("a rectangle apart or of no area leaves nothing", func(t *testing.T) {
		part, ok := square.ClipRectangle(Rect(Pt(10.0, 10.0), Sz(2.0, 2.0), 0))

		assert.False(t, ok)
		assert.Nil(t, part.Points)

		_, ok = square.ClipRectangle(Rect(Pt(2.0, 2.0), Sz(0.0, 2.0), 0))
		assert.False(t, ok)
	})
	t.Run("over the fixtures", func(t *testing.T) {
		for _, p := range polygonFixtures() {
			for _, r := range rectFixtures {
				part, ok := p.ClipRectangle(r)

				assertPolygonClipped(t, p, part, ok, p.IntersectsRectangle(r) && r.Size.IsPositive(), r.Contains, r.Area(), fmt.Sprintf("%s → %s: ", p, r))
			}
		}
	})
}

func TestPolygon_AppendClipRectangle(t *testing.T) {
	square := Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(4, 4), Pt(0, 4)})
	rectangle := Rect(Pt(4, 4), Sz(4, 4), 0)

	t.Run("appends the part after the points in dst", func(t *testing.T) {
		geomtest.AssertVertices(t, square.AppendClipRectangle([]Point[int]{Pt(9, 9)}, rectangle), []Point[int]{Pt(9, 9), Pt(2, 2), Pt(4, 2), Pt(4, 4), Pt(2, 4)})
	})
	t.Run("a buffer with room allocates nothing and a convex polygon allocates once", func(t *testing.T) {
		buffer, floats := make([]Point[int], 0, 16), make([]Point[float64], 0, 16)
		floatSquare, floatRegion := square.Float(), rectangle.Float()

		assert.Allocates(t, func() {
			sinkPoints = square.AppendClipRectangle(buffer[:0], rectangle)
		}, 0)
		assert.Allocates(t, func() {
			sinkPoints = square.AppendClipRectangle(nil, rectangle)
		}, 1)
		assert.Allocates(t, func() {
			sinkFloatPoints = floatSquare.AppendClipRectangle(floats[:0], floatRegion)
		}, 0)
	})
}

func TestPolygon_ClipRegularPolygon(t *testing.T) {
	square := Pol([]Point[float64]{Pt(0.0, 0.0), Pt(4.0, 0.0), Pt(4.0, 4.0), Pt(0.0, 4.0)})

	t.Run("is the part inside the regular polygon", func(t *testing.T) {
		part, ok := square.ClipRegularPolygon(RegPol(Pt(0.0, 0.0), SzU(2.0), 4, 0, 0))

		assert.True(t, ok)
		geomtest.AssertPolygon(t, part, Pol([]Point[float64]{Pt(0.0, 2.0), Pt(0.0, 0.0), Pt(2.0, 0.0)}))
	})
	t.Run("a regular polygon apart or of no area leaves nothing", func(t *testing.T) {
		part, ok := square.ClipRegularPolygon(RegPol(Pt(10.0, 10.0), SzU(2.0), 6, 0, 0))

		assert.False(t, ok)
		assert.Nil(t, part.Points)

		_, ok = square.ClipRegularPolygon(RegPol(Pt(2.0, 2.0), SzU(2.0), 2, 0, 0))
		assert.False(t, ok)

		_, ok = square.ClipRegularPolygon(RegPol(Pt(2.0, 2.0), Sz(2.0, 0.0), 6, 0, 0))
		assert.False(t, ok)
	})
	t.Run("over the fixtures", func(t *testing.T) {
		for _, p := range polygonFixtures() {
			for _, rp := range regularPolygonFixtures {
				part, ok := p.ClipRegularPolygon(rp)

				assertPolygonClipped(t, p, part, ok, p.IntersectsRegularPolygon(rp) && rp.Area() > 0, rp.Contains, rp.Area(), fmt.Sprintf("%s → %s: ", p, rp))
			}
		}
	})
}

func TestPolygon_AppendClipRegularPolygon(t *testing.T) {
	square := Pol([]Point[float64]{Pt(0.0, 0.0), Pt(4.0, 0.0), Pt(4.0, 4.0), Pt(0.0, 4.0)})
	diamond := RegPol(Pt(0.0, 0.0), SzU(2.0), 4, 0, 0)

	t.Run("appends the part after the points in dst", func(t *testing.T) {
		geomtest.AssertVertices(t, square.AppendClipRegularPolygon(bufferWith(prefixPoint), diamond), []Point[float64]{prefixPoint, Pt(0.0, 2.0), Pt(0.0, 0.0), Pt(2.0, 0.0)})
	})
	t.Run("a buffer with room allocates nothing", func(t *testing.T) {
		buffer := make([]Point[float64], 0, 16)

		assert.Allocates(t, func() {
			sinkBool = len(square.AppendClipRegularPolygon(buffer[:0], diamond)) > 0
		}, 0)
	})
}

func TestPolygon_ClipBox(t *testing.T) {
	square := Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(4, 4), Pt(0, 4)})
	notched := Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(4, 4), Pt(2, 1), Pt(0, 4)})

	t.Run("an int polygon whose last corner rounds onto its first gives it once", func(t *testing.T) {
		clipped, ok := Pol([]Point[int]{Pt(15, 18), Pt(10, 7), Pt(13, 26)}).ClipBox(Bx(Pt(12, 13), Pt(23, 25)))

		assert.True(t, ok)
		geomtest.AssertVertices(t, clipped.Points, []Point[int]{Pt(13, 25), Pt(15, 18), Pt(13, 13), Pt(12, 13), Pt(12, 20)})
	})
	t.Run("is the part a viewport shows", func(t *testing.T) {
		part, ok := square.ClipBox(Bx(Pt(2, 2), Pt(6, 6)))

		assert.True(t, ok)
		geomtest.AssertPolygon(t, part, Pol([]Point[int]{Pt(2, 2), Pt(4, 2), Pt(4, 4), Pt(2, 4)}))
	})
	t.Run("a box within the polygon is the box", func(t *testing.T) {
		part, ok := square.ClipBox(Bx(Pt(1, 1), Pt(2, 2)))

		assert.True(t, ok)
		geomtest.AssertPolygon(t, part, Pol([]Point[int]{Pt(1, 2), Pt(1, 1), Pt(2, 1), Pt(2, 2)}))
	})
	t.Run("a concave polygon cut in two comes back as one outline", func(t *testing.T) {
		part, ok := notched.ClipBox(Bx(Pt(-1, 2), Pt(5, 6)))

		assert.True(t, ok)
		geomtest.AssertPolygon(t, part, Pol([]Point[int]{Pt(0, 2), Pt(4, 2), Pt(4, 4), Pt(3, 2), Pt(1, 2), Pt(0, 4)}))
	})
	t.Run("a box touching the polygon leaves the point or the stretch", func(t *testing.T) {
		part, ok := square.ClipBox(Bx(Pt(4, 4), Pt(6, 6)))

		assert.True(t, ok)
		geomtest.AssertPolygon(t, part, Pol([]Point[int]{Pt(4, 4)}))

		part, ok = square.ClipBox(Bx(Pt(4, 1), Pt(6, 2)))

		assert.True(t, ok)
		geomtest.AssertPolygon(t, part, Pol([]Point[int]{Pt(4, 1), Pt(4, 2)}))
	})
	t.Run("a box apart or of no area leaves nothing", func(t *testing.T) {
		part, ok := square.ClipBox(Bx(Pt(5, 1), Pt(6, 2)))

		assert.False(t, ok)
		assert.Nil(t, part.Points)

		_, ok = square.ClipBox(Bx(Pt(1, 1), Pt(1, 3)))
		assert.False(t, ok)
	})
	t.Run("over the fixtures", func(t *testing.T) {
		for _, p := range polygonFixtures() {
			for _, b := range boxFixtures {
				part, ok := p.ClipBox(b)

				assertPolygonClipped(t, p, part, ok, p.IntersectsBox(b) && b.Size().IsPositive(), b.Contains, b.Size().Area(), fmt.Sprintf("%s → %s: ", p, b))
			}
		}
	})
}

func TestPolygon_AppendClipBox(t *testing.T) {
	square := Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(4, 4), Pt(0, 4)})
	box := Bx(Pt(2, 2), Pt(6, 6))

	t.Run("appends the part after the points in dst", func(t *testing.T) {
		geomtest.AssertVertices(t, square.AppendClipBox([]Point[int]{Pt(9, 9)}, box), []Point[int]{Pt(9, 9), Pt(2, 2), Pt(4, 2), Pt(4, 4), Pt(2, 4)})
	})
	t.Run("a buffer with room allocates nothing and a convex polygon allocates once", func(t *testing.T) {
		buffer, floats := make([]Point[int], 0, 16), make([]Point[float64], 0, 16)
		floatSquare, floatRegion := square.Float(), box.Float()

		assert.Allocates(t, func() {
			sinkPoints = square.AppendClipBox(buffer[:0], box)
		}, 0)
		assert.Allocates(t, func() {
			sinkPoints = square.AppendClipBox(nil, box)
		}, 1)
		assert.Allocates(t, func() {
			sinkFloatPoints = floatSquare.AppendClipBox(floats[:0], floatRegion)
		}, 0)
	})
}

func TestPolygon_Split(t *testing.T) {
	square := Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(4, 4), Pt(0, 4)})
	notched := Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(4, 4), Pt(2, 1), Pt(0, 4)})

	t.Run("is the two parts either side of the line, in the winding of the polygon", func(t *testing.T) {
		front, back := square.Split(Ln(Pt(2, 0), Vec(0, 1)))

		geomtest.AssertPolygon(t, front, Pol([]Point[int]{Pt(0, 0), Pt(2, 0), Pt(2, 4), Pt(0, 4)}))
		geomtest.AssertPolygon(t, back, Pol([]Point[int]{Pt(2, 0), Pt(4, 0), Pt(4, 4), Pt(2, 4)}))
	})
	t.Run("nil stays nil", func(t *testing.T) {
		for _, line := range []Line[int]{Ln(Pt(2, 0), Vec(0, 1)), Ln(Pt(2, 0), Vec(0, 0))} {
			front, back := Pol[int](nil).Split(line)

			assert.True(t, front.IsZero())
			assert.True(t, back.IsZero())
		}

		front, back := Pol([]Point[int]{}).Split(Ln(Pt(2, 0), Vec(0, 1)))

		assert.False(t, front.IsZero())
		assert.False(t, back.IsZero())
	})
	t.Run("a vertex on the line belongs to both parts", func(t *testing.T) {
		front, back := square.Split(Ln(Pt(0, 0), Vec(1, 1)))

		geomtest.AssertPolygon(t, front, Pol([]Point[int]{Pt(0, 0), Pt(4, 4), Pt(0, 4)}))
		geomtest.AssertPolygon(t, back, Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(4, 4)}))
	})
	t.Run("a concave part of several pieces comes back as one outline", func(t *testing.T) {
		front, back := notched.Split(Ln(Pt(0, 2), Vec(1, 0)))

		geomtest.AssertPolygon(t, front, Pol([]Point[int]{Pt(0, 2), Pt(4, 2), Pt(4, 4), Pt(3, 2), Pt(1, 2), Pt(0, 4)}))
		geomtest.AssertPolygon(t, back, Pol([]Point[int]{Pt(0, 2), Pt(0, 0), Pt(4, 0), Pt(4, 2), Pt(3, 2), Pt(2, 1), Pt(1, 2)}))
	})
	t.Run("a polygon on one side leaves the other part empty or with what touches the line", func(t *testing.T) {
		front, back := square.Split(Ln(Pt(10, 0), Vec(0, 1)))

		geomtest.AssertPolygon(t, front, square)
		assert.True(t, back.IsEmpty())

		front, back = square.Split(Ln(Pt(4, 0), Vec(0, 1)))

		geomtest.AssertPolygon(t, front, square)
		geomtest.AssertPolygon(t, back, Pol([]Point[int]{Pt(4, 0), Pt(4, 4)}))
	})
	t.Run("a line with no direction leaves the polygon whole in the first part", func(t *testing.T) {
		front, back := square.Split(Ln(Pt(2, 2), Vec(0, 0)))

		geomtest.AssertPolygon(t, front, square)
		assert.True(t, back.IsEmpty())
	})
	t.Run("an empty polygon has two empty parts", func(t *testing.T) {
		front, back := Polygon[int]{}.Split(Ln(Pt(0, 0), Vec(1, 0)))

		assert.True(t, front.IsEmpty())
		assert.True(t, back.IsEmpty())
	})
	t.Run("over the fixtures", func(t *testing.T) {
		for _, p := range polygonFixtures() {
			for _, l := range lineFixtures {
				front, back := p.Split(l)
				message := fmt.Sprintf("%s → %s: ", p, l)

				if !l.Vector.IsZero() {
					reversedFront, reversedBack := p.Split(Ln(l.Origin, l.Vector.Negate()))
					geomtest.AssertPolygon(t, reversedFront, back, message)
					geomtest.AssertPolygon(t, reversedBack, front, message)
				}

				assertPolygonSplit(t, p, front, l, 1, message)
				assertPolygonSplit(t, p, back, l, -1, message)
			}
		}
	})
}

func TestPolygon_AppendSplit(t *testing.T) {
	square := Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(4, 4), Pt(0, 4)})
	line := Ln(Pt(2, 0), Vec(0, 1))

	t.Run("appends each part after the points in its slice", func(t *testing.T) {
		front, back := square.AppendSplit([]Point[int]{Pt(9, 9)}, []Point[int]{Pt(8, 8)}, line)

		geomtest.AssertVertices(t, front, []Point[int]{Pt(9, 9), Pt(0, 0), Pt(2, 0), Pt(2, 4), Pt(0, 4)})
		geomtest.AssertVertices(t, back, []Point[int]{Pt(8, 8), Pt(2, 0), Pt(4, 0), Pt(4, 4), Pt(2, 4)})
	})
	t.Run("buffers with room allocate nothing and Split allocates once", func(t *testing.T) {
		front, back := make([]Point[int], 0, 8), make([]Point[int], 0, 8)

		assert.Allocates(t, func() {
			sinkPoints, sinkPoints = square.AppendSplit(front[:0], back[:0], line)
		}, 0)
		assert.Allocates(t, func() {
			front, back := square.Split(line)
			sinkPoints, sinkPoints = front.Points, back.Points
		}, 1)
	})
}

func TestPolygon_Union(t *testing.T) {
	square := Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(4, 4), Pt(0, 4)})
	shifted := Pol([]Point[int]{Pt(2, 2), Pt(6, 2), Pt(6, 6), Pt(2, 6)})

	t.Run("is the outline both cover, from the first vertex outside the other", func(t *testing.T) {
		union, ok := square.Union(shifted)

		assert.True(t, ok)
		geomtest.AssertPolygon(t, union, Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(4, 2), Pt(6, 2), Pt(6, 6), Pt(2, 6), Pt(2, 4), Pt(0, 4)}))
	})
	t.Run("two crossing bars give a cross, not their hull", func(t *testing.T) {
		across := Pol([]Point[int]{Pt(0, 2), Pt(6, 2), Pt(6, 4), Pt(0, 4)})
		down := Pol([]Point[int]{Pt(2, 0), Pt(4, 0), Pt(4, 6), Pt(2, 6)})

		union, ok := across.Union(down)

		assert.True(t, ok)
		geomtest.AssertPolygon(t, union, Pol([]Point[int]{
			Pt(0, 2), Pt(2, 2), Pt(2, 0), Pt(4, 0), Pt(4, 2), Pt(6, 2), Pt(6, 4), Pt(4, 4), Pt(4, 6), Pt(2, 6), Pt(2, 4), Pt(0, 4),
		}))
	})
	t.Run("a vertex straight against X from the shared part closes the outline", func(t *testing.T) {
		union, ok := Pol([]Point[int]{Pt(-2, 3), Pt(2, 1), Pt(2, 5)}).Union(Pol([]Point[int]{Pt(0, 0), Pt(6, 0), Pt(6, 6), Pt(0, 6)}))

		assert.True(t, ok)
		geomtest.AssertPolygon(t, union, Pol([]Point[int]{Pt(-2, 3), Pt(0, 2), Pt(0, 0), Pt(6, 0), Pt(6, 6), Pt(0, 6), Pt(0, 4)}))
	})
	t.Run("keeps the winding of the polygon", func(t *testing.T) {
		union, ok := Pol([]Point[int]{Pt(0, 0), Pt(0, 4), Pt(4, 4), Pt(4, 0)}).Union(shifted)

		assert.True(t, ok)
		geomtest.AssertPolygon(t, union, Pol([]Point[int]{Pt(0, 0), Pt(0, 4), Pt(2, 4), Pt(2, 6), Pt(6, 6), Pt(6, 2), Pt(4, 2), Pt(4, 0)}))
	})
	t.Run("a polygon containing the other is the union", func(t *testing.T) {
		inner := Pol([]Point[int]{Pt(1, 1), Pt(3, 1), Pt(3, 3)})

		union, ok := square.Union(inner)

		assert.True(t, ok)
		geomtest.AssertPolygon(t, union, square)

		union, ok = inner.Union(square)

		assert.True(t, ok)
		geomtest.AssertPolygon(t, union, square)
	})
	t.Run("polygons sharing no area or not convex have no union", func(t *testing.T) {
		_, ok := square.Union(Pol([]Point[int]{Pt(10, 10), Pt(12, 10), Pt(12, 12)}))
		assert.False(t, ok)

		_, ok = square.Union(Pol([]Point[int]{Pt(4, 0), Pt(8, 0), Pt(8, 4), Pt(4, 4)}))
		assert.False(t, ok)

		_, ok = square.Union(Pol([]Point[int]{Pt(4, 4), Pt(8, 4), Pt(8, 8), Pt(4, 8)}))
		assert.False(t, ok)

		union, ok := square.Union(Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(4, 4), Pt(2, 1), Pt(0, 4)}))
		assert.False(t, ok)
		assert.Nil(t, union.Points)
	})
	t.Run("int keeps a rounded crossing in its place on the outline", func(t *testing.T) {
		union, ok := Pol([]Point[int]{Pt(3, 1), Pt(7, 1), Pt(5, 5)}).Union(Pol([]Point[int]{Pt(0, 0), Pt(4, 1), Pt(6, 6), Pt(0, 4)}))

		assert.True(t, ok)
		geomtest.AssertPolygon(t, union, Pol([]Point[int]{Pt(7, 1), Pt(5, 4), Pt(6, 6), Pt(0, 4), Pt(0, 0), Pt(4, 1)}))
		assert.True(t, union.Contains(Pt(5, 5)))

		union, ok = Pol([]Point[int]{Pt(0, 6), Pt(6, 1), Pt(4, 4)}).Union(Pol([]Point[int]{Pt(3, 5), Pt(4, 2), Pt(7, 4)}))

		assert.True(t, ok)
		assert.True(t, union.IsSimple(), union.String())
	})
	t.Run("a corner a rounding off the other's is one corner, in either order", func(t *testing.T) {
		for _, pair := range [][2]Polygon[float64]{
			{Pol([]Point[float64]{Pt(-2.0, 4.0), Pt(-3.0, 0.0), Pt(2.0, -4.0)}), Pol([]Point[float64]{Pt(2.0000000000000004, -4.0), Pt(4.0, 1.0), Pt(1.0, -4.0)})},
			{Pol([]Point[float64]{Pt(4.0, -4.0), Pt(-1.0, 0.0), Pt(4.0, -1.0)}), Pol([]Point[float64]{Pt(3.9999999999999996, -1.0), Pt(-3.0, -3.0), Pt(-1.0, -4.0)})},
			{Pol([]Point[float64]{Pt(-4.000000000000001, -1.0000000000000002), Pt(-4.0, -0.9999999999999997), Pt(2.0, 3.0), Pt(-3.0, 3.0)}), Pol([]Point[float64]{Pt(-4.0, -1.0), Pt(5.0, 2.0), Pt(2.0, 3.0), Pt(1.0, 3.0)})},
			{Pol([]Point[float64]{Pt(-4.0, -2.0), Pt(5.0, 3.0), Pt(-4.0, 2.0)}), Pol([]Point[float64]{Pt(-4.0, -2.0), Pt(-3.9999999999999996, -1.9999999999999998), Pt(4.0, 3.0), Pt(-1.0, 2.0)})},
		} {
			a, b := pair[0], pair[1]
			shared, _ := a.ClipPolygon(b)
			area := a.Area() + b.Area() - shared.Area()

			for _, order := range [][2]Polygon[float64]{{a, b}, {b, a}, {a.Reverse(), b}, {a, b.Reverse()}} {
				union, ok := order[0].Union(order[1])
				message := fmt.Sprintf("%s ∪ %s: ", order[0], order[1])

				assert.True(t, ok, message)
				assert.True(t, union.IsSimple(), message+union.String())
				geomtest.AssertNumber(t, union.Area(), area, message)
			}
		}
	})
	t.Run("corners moved by a few roundings give the union of the corners unmoved", func(t *testing.T) {
		a := Pol([]Point[float64]{Pt(-3.0, 0.0), Pt(2.0, -4.0), Pt(1.0, 3.0)})
		b := Pol([]Point[float64]{Pt(2.0, -4.0), Pt(5.0, 1.0), Pt(1.0, 3.0), Pt(-1.0, -2.0)})
		exact, _ := a.Union(b)

		for _, dx := range []int{-3, -1, 0, 1, 3} {
			for _, dy := range []int{-3, -1, 0, 1, 3} {
				for corner := range 2 {
					points := slices.Clone(b.Points)
					shared := []int{0, 2}[corner]
					points[shared] = Pt(nextafter(points[shared].X, dx), nextafter(points[shared].Y, dy))
					moved := Pol(points)

					for _, order := range [][2]Polygon[float64]{{a, moved}, {moved, a}, {a.Reverse(), moved}, {moved.Reverse(), a}} {
						union, ok := order[0].Union(order[1])
						message := fmt.Sprintf("%s ∪ %s: ", order[0], order[1])

						assert.True(t, ok, message)
						assert.True(t, union.IsSimple(), message+union.String())
						assert.Equal(t, len(union.Points), len(exact.Points), message+union.String())
						geomtest.AssertNumber(t, union.Area(), exact.Area(), message)
					}
				}
			}
		}
	})
	t.Run("int is the float union with its crossings rounded", func(t *testing.T) {
		for x := -3; x <= 3; x++ {
			for y := -3; y <= 3; y++ {
				for _, a := range []Polygon[int]{
					Pol([]Point[int]{Pt(3, 1), Pt(7, 1), Pt(5, 5)}),
					Pol([]Point[int]{Pt(0, 6), Pt(6, 1), Pt(4, 4)}),
					Pol([]Point[int]{Pt(4, 4), Pt(1, 3), Pt(2, 0)}),
				} {
					for _, b := range []Polygon[int]{
						Pol([]Point[int]{Pt(0, 0), Pt(4, 1), Pt(6, 6), Pt(0, 4)}),
						Pol([]Point[int]{Pt(3, 5), Pt(4, 2), Pt(7, 4)}),
						Pol([]Point[int]{Pt(1, 1), Pt(5, 2), Pt(2, 5)}),
					} {
						b := b.Translate(Vec(x, y))
						union, ok := a.Union(b)
						exact, exactOk := a.Float().Union(b.Float())
						message := fmt.Sprintf("%s ∪ %s: ", a, b)

						assert.Equal(t, ok, exactOk, message)
						if ok {
							geomtest.AssertPolygon(t, union, roundedOutline(exact), message)
						}
					}
				}
			}
		}
	})
	t.Run("over the fixtures", func(t *testing.T) {
		for _, a := range outlineFixtures() {
			for _, b := range outlineFixtures() {
				union, ok := a.Union(b)
				message := fmt.Sprintf("%s ∪ %s: ", a, b)

				reverse, reverseOk := b.Union(a)
				assert.Equal(t, ok, reverseOk, message)
				shared, _ := a.ClipPolygon(b)
				assert.Equal(t, ok, a.IsConvex() && b.IsConvex() && !LessOrEqual(shared.Area(), 0), message)
				if !ok {
					continue
				}

				geomtest.AssertNumber(t, union.Area(), reverse.Area(), message)
				assert.True(t, LessOrEqual(max(a.Area(), b.Area()), union.Area()) && LessOrEqual(union.Area(), a.Area()+b.Area()), message)
				for _, vertex := range union.Points {
					assert.True(t, a.Contains(vertex) || b.Contains(vertex), message+vertex.String())
				}
				for _, vertex := range slices.Concat(a.Points, b.Points) {
					assert.True(t, union.Contains(vertex), message+vertex.String())
				}
			}
		}
	})
}

func TestPolygon_AppendUnion(t *testing.T) {
	square := Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(4, 4), Pt(0, 4)})
	shifted := Pol([]Point[int]{Pt(2, 2), Pt(6, 2), Pt(6, 6), Pt(2, 6)})

	t.Run("appends the union after the points in dst", func(t *testing.T) {
		geomtest.AssertVertices(t, square.AppendUnion([]Point[int]{Pt(9, 9)}, shifted), []Point[int]{
			Pt(9, 9), Pt(0, 0), Pt(4, 0), Pt(4, 2), Pt(6, 2), Pt(6, 6), Pt(2, 6), Pt(2, 4), Pt(0, 4),
		})
	})
	t.Run("no union leaves dst as it is", func(t *testing.T) {
		assert.Nil(t, square.AppendUnion(nil, Pol([]Point[int]{Pt(10, 10), Pt(12, 10), Pt(12, 12)})))
	})
	t.Run("a buffer with room allocates nothing and Union allocates once", func(t *testing.T) {
		buffer := make([]Point[int], 0, 2*(len(square.Points)+len(shifted.Points)))

		assert.Allocates(t, func() {
			sinkPoints = square.AppendUnion(buffer[:0], shifted)
		}, 0)
		assert.Allocates(t, func() {
			union, _ := square.Union(shifted)
			sinkPoints = union.Points
		}, 1)
	})
}

func TestPolygon_Equal(t *testing.T) {
	square := Pol(squareVertices())

	t.Run("same polygon", func(t *testing.T) {
		assert.True(t, square.Equal(Pol(squareVertices())))
		assert.True(t, Pol(triangleVertices()).Equal(Pol(triangleVertices())))
	})
	t.Run("different vertex count", func(t *testing.T) {
		assert.False(t, square.Equal(Pol([]Point[int]{{0, 0}, {2, 0}, {2, 2}, {0, 2}, {3, 2}})))
	})
	t.Run("different vertex", func(t *testing.T) {
		assert.False(t, square.Equal(Pol([]Point[int]{{0, 0}, {2, 0}, {3, 2}, {0, 2}})))
	})
}

func TestPolygon_IsZero(t *testing.T) {
	t.Run("nil vertices", func(t *testing.T) {
		assert.True(t, Polygon[int]{}.IsZero())
		assert.True(t, Polygon[float64]{}.IsZero())
	})
	t.Run("an empty slice is not nil", func(t *testing.T) {
		assert.False(t, Polygon[int]{[]Point[int]{}}.IsZero())
	})
	t.Run("nil survives every mapping", func(t *testing.T) {
		var polygon Polygon[float64]

		assert.True(t, polygon.Translate(Vec(1.0, 1.0)).IsZero())
		assert.True(t, polygon.Scale(2).IsZero())
		assert.True(t, polygon.ScaleXY(2, 3).IsZero())
		assert.True(t, polygon.Int().IsZero())
		assert.True(t, polygon.Float().IsZero())
	})
	t.Run("non-zero polygon", func(t *testing.T) {
		assert.False(t, Pol(squareVertices()).IsZero())
	})
}

func TestPolygon_IsEmpty(t *testing.T) {
	t.Run("no vertices", func(t *testing.T) {
		assert.True(t, Polygon[int]{}.IsEmpty())
		assert.True(t, Polygon[int]{[]Point[int]{}}.IsEmpty())
	})
	t.Run("with vertices", func(t *testing.T) {
		assert.False(t, Pol(squareVertices()).IsEmpty())
		assert.False(t, Pol(triangleVertices()).IsEmpty())
	})
}

func TestPolygon_IsConvex(t *testing.T) {
	t.Run("a triangle and a square in either winding", func(t *testing.T) {
		assert.True(t, Pol(triangleVertices()).IsConvex())
		assert.True(t, Pol(squareVertices()).IsConvex())
		assert.True(t, Pol([]Point[int]{Pt(0, 2), Pt(2, 2), Pt(2, 0), Pt(0, 0)}).IsConvex())
	})
	t.Run("a concavity", func(t *testing.T) {
		assert.False(t, Pol([]Point[int]{Pt(0, 0), Pt(4, 2), Pt(0, 4), Pt(1, 2)}).IsConvex())
	})
	t.Run("a star turning one way throughout goes around twice", func(t *testing.T) {
		pentagon := slices.Collect(RegPol(Pt(0.0, 0.0), SzU(10.0), 5, 0, 0).Vertices())
		star := []Point[float64]{pentagon[0], pentagon[2], pentagon[4], pentagon[1], pentagon[3]}

		assert.False(t, Pol(star).IsConvex())
	})
	t.Run("a repeated vertex and a vertex on an edge are allowed", func(t *testing.T) {
		assert.True(t, Pol([]Point[int]{Pt(0, 0), Pt(0, 0), Pt(2, 0), Pt(2, 2), Pt(0, 2)}).IsConvex())
		assert.True(t, Pol([]Point[int]{Pt(0, 0), Pt(1, 0), Pt(2, 0), Pt(2, 2), Pt(0, 2)}).IsConvex())
	})
	t.Run("an edge doubling back is not", func(t *testing.T) {
		assert.False(t, Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(4, 4), Pt(4, 2), Pt(0, 2)}).IsConvex())
	})
	t.Run("no area is not convex", func(t *testing.T) {
		assert.False(t, Polygon[int]{}.IsConvex())
		assert.False(t, Pol([]Point[int]{Pt(1, 1)}).IsConvex())
		assert.False(t, Pol([]Point[int]{Pt(0, 0), Pt(2, 2)}).IsConvex())
		assert.False(t, Pol([]Point[int]{Pt(0, 0), Pt(1, 1), Pt(2, 2)}).IsConvex())
	})
	t.Run("a NaN vertex is not convex", func(t *testing.T) {
		assert.False(t, Pol([]Point[float64]{Pt(0.0, 0.0), Pt(math.NaN(), 0.0), Pt(0.0, 2.0)}).IsConvex())
	})
	t.Run("allocates nothing", func(t *testing.T) {
		square := Pol(squareVertices())

		assert.Allocates(t, func() {
			sinkBool = square.IsConvex()
		}, 0)
	})
	t.Run("every rectangle and regular polygon with an area is convex", func(t *testing.T) {
		for _, r := range rectFixtures {
			assert.Equal(t, r.Polygon().IsConvex(), r.Area() > 0, r.String()+": ")
		}
		for _, rp := range regularPolygonFixtures {
			assert.True(t, rp.Polygon().IsConvex(), rp.String()+": ")
		}
	})
}

func TestPolygon_IsSimple(t *testing.T) {
	t.Run("a triangle, a square and a concavity in either winding", func(t *testing.T) {
		assert.True(t, Pol(triangleVertices()).IsSimple())
		assert.True(t, Pol(squareVertices()).IsSimple())
		assert.True(t, Pol([]Point[int]{Pt(0, 2), Pt(2, 2), Pt(2, 0), Pt(0, 0)}).IsSimple())
		assert.True(t, Pol([]Point[int]{Pt(0, 0), Pt(4, 2), Pt(0, 4), Pt(1, 2)}).IsSimple())
	})
	t.Run("crossing edges are not", func(t *testing.T) {
		pentagon := slices.Collect(RegPol(Pt(0.0, 0.0), SzU(10.0), 5, 0, 0).Vertices())
		star := []Point[float64]{pentagon[0], pentagon[2], pentagon[4], pentagon[1], pentagon[3]}

		assert.False(t, Pol(star).IsSimple())
		assert.False(t, Pol([]Point[int]{Pt(0, 0), Pt(2, 2), Pt(2, 0), Pt(0, 2)}).IsSimple())
	})
	t.Run("a vertex on an edge that is no neighbor is not", func(t *testing.T) {
		assert.False(t, Pol([]Point[int]{Pt(0, 0), Pt(6, 0), Pt(6, 4), Pt(3, 0), Pt(0, 4)}).IsSimple())
		assert.False(t, Pol([]Point[int]{Pt(0, 0), Pt(2, 0), Pt(1, 1), Pt(2, 2), Pt(0, 2), Pt(1, 1)}).IsSimple())
	})
	t.Run("a vertex within the tolerance of an edge that is no neighbor is not", func(t *testing.T) {
		assert.False(t, Pol([]Point[float64]{Pt(0.0, 0.0), Pt(6.0, 0.0), Pt(6.0, 4.0), Pt(3.0, Delta/2), Pt(0.0, 4.0)}).IsSimple())
		assert.True(t, Pol([]Point[float64]{Pt(0.0, 0.0), Pt(6.0, 0.0), Pt(6.0, 4.0), Pt(3.0, 2*Delta), Pt(0.0, 4.0)}).IsSimple())
	})
	t.Run("an edge doubling back is not", func(t *testing.T) {
		assert.False(t, Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(4, 4), Pt(4, 2), Pt(0, 2)}).IsSimple())
		assert.False(t, Pol([]Point[int]{Pt(0, 0), Pt(4, 0), Pt(4, 4), Pt(4, -2), Pt(0, 2)}).IsSimple())
	})
	t.Run("a repeated vertex, a closing vertex and a vertex on an edge are allowed", func(t *testing.T) {
		assert.True(t, Pol([]Point[int]{Pt(0, 0), Pt(0, 0), Pt(2, 0), Pt(2, 2), Pt(0, 2)}).IsSimple())
		assert.True(t, Pol([]Point[int]{Pt(0, 0), Pt(2, 0), Pt(2, 2), Pt(0, 2), Pt(0, 0)}).IsSimple())
		assert.True(t, Pol([]Point[int]{Pt(0, 0), Pt(1, 0), Pt(2, 0), Pt(2, 2), Pt(0, 2)}).IsSimple())
		assert.True(t, Pol([]Point[int]{Pt(0, 0), Pt(2, 0), Pt(2, 2), Pt(2, 2), Pt(2, 2), Pt(0, 2), Pt(0, 0)}).IsSimple())
	})
	t.Run("empty is simple and no area is not", func(t *testing.T) {
		assert.True(t, Polygon[int]{}.IsSimple())
		assert.False(t, Pol([]Point[int]{Pt(1, 1)}).IsSimple())
		assert.False(t, Pol([]Point[int]{Pt(0, 0), Pt(2, 2)}).IsSimple())
		assert.False(t, Pol([]Point[int]{Pt(0, 0), Pt(1, 1), Pt(2, 2)}).IsSimple())
		assert.False(t, Pol([]Point[int]{Pt(0, 0), Pt(2, 2), Pt(0, 0), Pt(2, 2)}).IsSimple())
	})
	t.Run("a NaN vertex ends the search", func(t *testing.T) {
		assert.True(t, Pol([]Point[float64]{Pt(0.0, 0.0), Pt(math.NaN(), 0.0), Pt(0.0, 2.0), Pt(-1.0, 1.0)}).IsSimple())
	})
	t.Run("allocates nothing", func(t *testing.T) {
		square := Pol(squareVertices())

		assert.Allocates(t, func() {
			sinkBool = square.IsSimple()
		}, 0)
	})
	t.Run("every convex polygon is simple, as is the outline of every shape with an area", func(t *testing.T) {
		for _, p := range polygonFixtures() {
			if p.IsConvex() {
				assert.True(t, p.IsSimple(), p.String()+": ")
			}
		}
		for _, r := range rectFixtures {
			assert.Equal(t, r.Polygon().IsSimple(), r.Area() > 0, r.String()+": ")
		}
		for _, rp := range regularPolygonFixtures {
			assert.True(t, rp.Polygon().IsSimple(), rp.String()+": ")
		}
	})
	t.Run("int8 answers without a panic", func(t *testing.T) {
		assert.False(t, Pol([]Point[int8]{Pt[int8](-128, -128), Pt[int8](127, 127), Pt[int8](127, -128), Pt[int8](-128, 127)}).IsSimple())
	})
}

func BenchmarkPolygon_IsSimple(b *testing.B) {
	polygon := RegPol(Pt(0.0, 0.0), SzU(10.0), 32, 0, 0).Polygon()

	for b.Loop() {
		sinkBool = polygon.IsSimple()
	}
}

func TestPolygon_Polyline(t *testing.T) {
	t.Run("the outline as a path back to the first vertex", func(t *testing.T) {
		geomtest.AssertPolyline(t, Pol(squareVertices()).Polyline(), PolLn([]Point[int]{Pt(0, 0), Pt(2, 0), Pt(2, 2), Pt(0, 2), Pt(0, 0)}))
	})
	t.Run("the vertices are copied", func(t *testing.T) {
		vertices := squareVertices()
		path := Pol(vertices).Polyline()
		path.Points[0] = Pt(9, 9)

		geomtest.AssertVertices(t, vertices, squareVertices())
	})
	t.Run("an empty polygon gives an empty path, nil a nil one", func(t *testing.T) {
		assert.True(t, Polygon[int]{}.Polyline().IsZero())
		assert.True(t, Pol([]Point[int]{}).Polyline().IsEmpty())
		assert.False(t, Pol([]Point[int]{}).Polyline().IsZero())
	})
	t.Run("allocates once", func(t *testing.T) {
		polygon := Pol(squareVertices())

		assert.Allocates(t, func() {
			sinkPoints = polygon.Polyline().Points
		}, 1)
	})
}

func TestPolygon_Cast(t *testing.T) {
	p := Pol([]Point[float64]{Pt(1.5, -2.5), Pt(3.5, 4.5), Pt(-1.5, 2.5)})

	t.Run("matches Int and Float", func(t *testing.T) {
		geomtest.AssertPolygon(t, p.Cast[int](), p.Int())
		geomtest.AssertPolygon(t, p.Cast[float64](), p.Float())
	})
	t.Run("a type the other conversions cannot name", func(t *testing.T) {
		geomtest.AssertPolygon(t, p.Cast[int8](), Pol([]Point[int8]{Pt[int8](2, -3), Pt[int8](4, 5), Pt[int8](-2, 3)}))
	})
}

func TestPolygon_Int(t *testing.T) {
	t.Run("int is a no-op", func(t *testing.T) {
		geomtest.AssertPolygon(t, Pol(squareVertices()).Int(), Pol(squareVertices()))
	})
	t.Run("float rounds", func(t *testing.T) {
		geomtest.AssertPolygon(t, Pol(triangleVertices()).Int(), Pol([]Point[int]{
			Pt(0, 0),
			Pt(3, 1),
			Pt(2, 1),
		}))
	})
}

func TestPolygon_Float(t *testing.T) {
	t.Run("int widens", func(t *testing.T) {
		geomtest.AssertPolygon(t, Pol(squareVertices()).Float(), Pol([]Point[float64]{
			Pt(0.0, 0.0),
			Pt(2.0, 0.0),
			Pt(2.0, 2.0),
			Pt(0.0, 2.0),
		}))
	})
	t.Run("float is a no-op", func(t *testing.T) {
		geomtest.AssertPolygon(t, Pol(triangleVertices()).Float(), Pol(triangleVertices()))
	})
}

func TestPolygon_String(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		assert.Equal(t, Pol(squareVertices()).String(), "Pol((0,0);(2,0);(2,2);(0,2))")
	})
	t.Run("float", func(t *testing.T) {
		assert.Equal(t, Pol(triangleVertices()).String(), "Pol((0.00,0.00);(2.50,0.50);(2.00,1.00))")
	})
	t.Run("allocates the string alone", func(t *testing.T) {
		assertStringAllocation(t, Pol(triangleVertices()).String)
	})
	t.Run("vertices longer than the first still print", func(t *testing.T) {
		assert.Equal(t, Pol([]Point[int]{Pt(1, 2), Pt(-1000, -2000), Pt(30000, 4)}).String(), "Pol((1,2);(-1000,-2000);(30000,4))")
	})
}

func TestPolygon_JSON(t *testing.T) {
	t.Run("int wire format", func(t *testing.T) {
		assert.JSON(t, Pol(squareVertices()), `[{"x":0,"y":0},{"x":2,"y":0},{"x":2,"y":2},{"x":0,"y":2}]`)

		var p Polygon[int]
		assert.NoError(t, json.Unmarshal([]byte(`[{"x":0,"y":0},{"x":2,"y":0},{"x":2,"y":2},{"x":0,"y":2}]`), &p))
		geomtest.AssertPolygon(t, p, Pol(squareVertices()))
	})
	t.Run("float wire format", func(t *testing.T) {
		assert.JSON(t, Pol(triangleVertices()), `[{"x":0,"y":0},{"x":2.5,"y":0.5},{"x":2,"y":1}]`)

		var p Polygon[float64]
		assert.NoError(t, json.Unmarshal([]byte(`[{"x":0,"y":0},{"x":2.5,"y":0.5},{"x":2,"y":1}]`), &p))
		geomtest.AssertPolygon(t, p, Pol(triangleVertices()))
	})
	t.Run("decoding leaves a shared slice untouched", func(t *testing.T) {
		shared := squareVertices()
		p := Pol(shared)

		assert.NoError(t, json.Unmarshal([]byte(`[{"x":9,"y":9}]`), &p))
		geomtest.AssertVertices(t, shared, squareVertices())
		geomtest.AssertPolygon(t, p, Pol([]Point[int]{{9, 9}}))
	})
	t.Run("invalid input leaves the polygon untouched", func(t *testing.T) {
		p := Pol(squareVertices())

		assert.Error(t, json.Unmarshal([]byte(`[{"x":"nine"}]`), &p))
		geomtest.AssertPolygon(t, p, Pol(squareVertices()))
	})
	t.Run("round-trip", func(t *testing.T) {
		for _, polygon := range polygonFixtures() {
			data, err := json.Marshal(polygon)
			assert.NoError(t, err)

			var decoded Polygon[float64]
			assert.NoError(t, json.Unmarshal(data, &decoded))
			geomtest.AssertPolygon(t, decoded, polygon, fmt.Sprintf("%s: ", polygon))
		}
	})
}

func TestPolygon_Properties(t *testing.T) {
	t.Run("translate moves every vertex and the centroid", func(t *testing.T) {
		for _, polygon := range polygonFixtures() {
			for _, vector := range vectorFixtures {
				moved := polygon.Translate(vector)

				geomtest.AssertPoint(t, moved.Centroid(), polygon.Centroid().Add(vector), fmt.Sprintf("%s → %s: ", polygon, vector))
				for i, vertex := range moved.Points {
					geomtest.AssertPoint(t, vertex, polygon.Points[i].Add(vector), fmt.Sprintf("%s → %s: ", polygon, vector))
				}
			}
		}
	})
	t.Run("move to centers where asked", func(t *testing.T) {
		for _, polygon := range polygonFixtures() {
			for _, point := range pointFixtures {
				geomtest.AssertPoint(t, polygon.MoveTo(point).Centroid(), point, fmt.Sprintf("%s → %s: ", polygon, point))
			}
		}
	})
	t.Run("scale keeps the centroid", func(t *testing.T) {
		for _, polygon := range polygonFixtures() {
			for _, factor := range []float64{0.5, 1, 2.5, -3} {
				scaled := polygon.Scale(factor)

				geomtest.AssertPoint(t, scaled.Centroid(), polygon.Centroid(), fmt.Sprintf("%s ×%v: ", polygon, factor))
			}
		}
	})
	t.Run("scale by one is the identity", func(t *testing.T) {
		for _, polygon := range polygonFixtures() {
			geomtest.AssertPolygon(t, polygon.Scale(1), polygon, fmt.Sprintf("%s: ", polygon))
			geomtest.AssertPolygon(t, polygon.ScaleXY(1, 1), polygon, fmt.Sprintf("%s: ", polygon))
		}
	})
	t.Run("centroid of a triangle is the average of the vertices", func(t *testing.T) {
		for _, polygon := range polygonFixtures() {
			if len(polygon.Points) != 3 {
				continue
			}

			var sum Point[float64]
			for _, vertex := range polygon.Points {
				sum = sum.AddXY(vertex.XY())
			}

			expected := sum.Divide(3)
			geomtest.AssertPoint(t, polygon.Centroid(), expected, fmt.Sprintf("%s: ", polygon))
		}
	})
	t.Run("centroid lies within the bounds", func(t *testing.T) {
		for _, polygon := range polygonFixtures() {
			assert.True(t, polygon.Bounds().Contains(polygon.Centroid()), fmt.Sprintf("%s: ", polygon))
		}
	})
}

func TestPolygon_Immutable(t *testing.T) {
	p := Pol([]Point[int]{Pt(0, 0), Pt(2, 0)})

	p.Translate(Vec(1, -1))
	p.MoveTo(Pt(10, 10))
	p.Scale(2)
	p.ScaleXY(2, 3)
	p.Lerp(Pol([]Point[int]{Pt(4, 4), Pt(6, 4)}), 0.5)
	p.ConvexHull()

	geomtest.AssertVertices(t, p.Points, []Point[int]{Pt(0, 0), Pt(2, 0)})
}

func ExamplePol() {
	fmt.Println(Pol([]Point[int]{Pt(0, 0), Pt(2, 0), Pt(2, 2)}))
	// Output: Pol((0,0);(2,0);(2,2))
}

func ExampleStar() {
	fmt.Println(Star(Pt(5.0, 5.0), 4, 2, 5, -math.Pi/2))
	// Output: Pol((5.00,1.00);(6.18,3.38);(8.80,3.76);(6.90,5.62);(7.35,8.24);(5.00,7.00);(2.65,8.24);(3.10,5.62);(1.20,3.76);(3.82,3.38))
}

// assertTriangles asserts that the triangles fill the simple polygon: each of three indices
// into its vertices, wound as the polygon is with an area, its centroid within the polygon, and
// together as large as the polygon.
func assertTriangles[T Number](t *testing.T, p Polygon[T], triangles []int, message string) {
	t.Helper()

	assert.Equal(t, len(triangles)%3, 0, message)

	area := 0.0
	for i := 0; i+2 < len(triangles); i += 3 {
		a, b, c := p.Points[triangles[i]], p.Points[triangles[i+1]], p.Points[triangles[i+2]]
		triangle := Pol([]Point[T]{a, b, c})

		assert.Equal(t, triangle.Winding(), p.Winding(), message)
		assert.True(t, p.Float().Contains(triangle.Float().Centroid()), message)
		area += triangle.Area()
	}

	geomtest.AssertNumber(t, area, p.Area(), message)
}

// assertPolygonSplit checks a part Split gives: no larger than the polygon, every vertex within
// it and on the line or on the side of it the part was kept on.
func assertPolygonSplit(t *testing.T, p, part Polygon[float64], line Line[float64], side int, message string) {
	t.Helper()

	assert.True(t, LessOrEqual(part.Area(), p.Area()), message)
	for _, vertex := range part.Points {
		assert.True(t, p.Contains(vertex), message+vertex.String())
		assert.True(t, line.Vector.IsZero() || line.Contains(vertex) || line.Side(vertex) == side, message+vertex.String())
	}
}

// assertPolygonClipped checks the part a Clip method of Polygon returns over the fixtures: there is
// one exactly where it is expected, where the polygon and the region intersect and the region can
// cut, and its vertices lie within both, around no more area than either.
func assertPolygonClipped(t *testing.T, p, part Polygon[float64], ok, expected bool, within func(Point[float64]) bool, area float64, message string) {
	t.Helper()

	assert.Equal(t, ok, expected, message)
	assert.Equal(t, ok, len(part.Points) > 0, message)
	assert.True(t, LessOrEqual(part.Area(), min(p.Area(), area)), message)
	for _, vertex := range part.Points {
		assert.True(t, p.Contains(vertex) && within(vertex), message+vertex.String())
	}
}

func roundedOutline(polygon Polygon[float64]) Polygon[int] {
	points := slices.Compact(polygon.Int().Points)
	if last := len(points) - 1; last > 0 && points[last] == points[0] {
		points = points[:last]
	}

	return Pol(points)
}

func nextafter(value float64, steps int) float64 {
	toward := math.Inf(1)
	if steps < 0 {
		toward, steps = math.Inf(-1), -steps
	}
	for range steps {
		value = math.Nextafter(value, toward)
	}

	return value
}

// squareVertices and triangleVertices build fresh slices, so a test that mutates one
// cannot leak into the next.
func squareVertices() []Point[int] {
	return []Point[int]{Pt(0, 0), Pt(2, 0), Pt(2, 2), Pt(0, 2)}
}

// notchedVertices is a square with a notch cut in from the top that widens below into a diamond,
// whose side corners are reflex vertices on one line with the outside between them.
func notchedVertices() []Point[int] {
	return []Point[int]{
		Pt(0, 0), Pt(8, 0), Pt(8, 8), Pt(5, 8), Pt(5, 6), Pt(6, 4), Pt(4, 2), Pt(2, 4), Pt(3, 6), Pt(3, 8), Pt(0, 8),
	}
}

// alongLine returns vertices placed on the line y = 2x + 0.1 by float64 arithmetic at run time,
// each rounded a hair off it, running back and forth along it.
func alongLine() []Point[float64] {
	var vertices []Point[float64]
	for _, x := range []float64{0.1, 1.2, 0.3, 2.6} {
		vertices = append(vertices, Pt(x, float64(2*x)+0.1))
	}

	return vertices
}

// outlineFixtures returns the polygon fixtures with the polygons of the rectangle and the
// regular polygon fixtures, every outline the polygon methods are checked over.
func outlineFixtures() []Polygon[float64] {
	polygons := polygonFixtures()
	for _, r := range rectFixtures {
		polygons = append(polygons, r.Polygon())
	}
	for _, rp := range regularPolygonFixtures {
		polygons = append(polygons, rp.Polygon())
	}

	return polygons
}

// polygonFixtures span a triangle, a square, and a degenerate two-vertex polygon.
func polygonFixtures() []Polygon[float64] {
	return []Polygon[float64]{
		Pol(triangleVertices()),
		Pol([]Point[float64]{Pt(0.0, 0.0), Pt(2.0, 0.0), Pt(2.0, 2.0), Pt(0.0, 2.0)}),
		Pol([]Point[float64]{Pt(-3.5, 0.25), Pt(12.5, -0.1), Pt(-0.5, 12.75)}),
		Pol([]Point[float64]{Pt(1.0, 2.0), Pt(1.0, 2.0)}),
	}
}

func triangleVertices() []Point[float64] {
	return []Point[float64]{Pt(0.0, 0.0), Pt(2.5, 0.5), Pt(2.0, 1.0)}
}

// benchPolygon is a 64-gon, large enough for the edge walk to dominate.
func benchPolygon() Polygon[float64] {
	return RegPol(Pt(0.0, 0.0), SzU(100.0), 64, 0, 0).Polygon()
}
