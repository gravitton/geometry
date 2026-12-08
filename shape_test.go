package geom_test

import (
	"fmt"
	"iter"
	"math"
	"slices"
	"testing"

	"github.com/gravitton/assert"
	. "github.com/gravitton/geometry"
	"github.com/gravitton/geometry/geomtest"
)

// outline is a shape whose boundary is a chain of straight edges, each starting where the
// previous one ends, the last closing back to the first on a closed shape.
type outline[T Number] interface {
	Vertices() iter.Seq[Point[T]]
	Edges() iter.Seq[Segment[T]]
}

// caster is a segment, a ray or a line as a cast: the points it holds and the point a fraction
// of the way along it.
type caster[T Number] interface {
	Contains(point Point[T]) bool
	PointAt(t float64) Point[T]
}

// obstacle is a segment, a ray or a line as the wall a cast is made at: the points it holds.
type obstacle[T Number] interface {
	Contains(point Point[T]) bool
}

// transformable is a shape that moves, turns and scales in its own type, the constraint a
// generic tween would take.
type transformable[T Number, S any] interface {
	Translate(vector Vector[T]) S
	MoveTo(point Point[T]) S
	Rotate(angle float64) S
	Scale(factor float64) S
	Unscale(factor float64) S
}

// bounded is a shape with a circle around it, beside the box Shape gives: every Shape of the
// package, which the interface itself does not list.
type bounded[T Number] interface {
	Bounds() Box[T]
	BoundingCircle() Circle[T]
}

// body is a shape with an area and its mass properties at unit density: Circle, Ellipse, Capsule,
// Sector, Polygon, Rectangle, RegularPolygon and Box. Area is the mass, Centroid the center of mass
// and Inertia the polar second moment of area about it.
type body[T Number] interface {
	Shape[T]
	Area() float64
	Centroid() Point[T]
	Inertia() float64
}

// intersector is a shape, a ray, a line or a path with the Intersects method for each of the twelve
// kinds: Circle, Ellipse, Capsule, Sector, Segment, Ray, Line, Polyline, Polygon, Rectangle,
// RegularPolygon and Box. The interface of the same name in the package lists the nine over shapes,
// all Intersects reads; the tests hold the rays, the lines and the paths too.
type intersector[T Number] interface {
	IntersectsCircle(circle Circle[T]) bool
	IntersectsEllipse(ellipse Ellipse[T]) bool
	IntersectsCapsule(capsule Capsule[T]) bool
	IntersectsSector(sector Sector[T]) bool
	IntersectsSegment(segment Segment[T]) bool
	IntersectsRay(ray Ray[T]) bool
	IntersectsLine(line Line[T]) bool
	IntersectsPolyline(polyline Polyline[T]) bool
	IntersectsPolygon(polygon Polygon[T]) bool
	IntersectsRectangle(rectangle Rectangle[T]) bool
	IntersectsRegularPolygon(polygon RegularPolygon[T]) bool
	IntersectsBox(box Box[T]) bool
}

// container is a shape other shapes lie within, with the Contains<Kind> method for each of the ten
// kinds: Circle, Ellipse, Capsule, Sector, Segment, Polyline, Polygon, Rectangle, RegularPolygon
// and Box, which every shape with an area has.
type container[T Number] interface {
	ContainsCircle(circle Circle[T]) bool
	ContainsEllipse(ellipse Ellipse[T]) bool
	ContainsCapsule(capsule Capsule[T]) bool
	ContainsSector(sector Sector[T]) bool
	ContainsSegment(segment Segment[T]) bool
	ContainsPolyline(polyline Polyline[T]) bool
	ContainsPolygon(polygon Polygon[T]) bool
	ContainsRectangle(rectangle Rectangle[T]) bool
	ContainsRegularPolygon(polygon RegularPolygon[T]) bool
	ContainsBox(box Box[T]) bool
}

// collider is a shape with the Collide method for each of the nine kinds: Circle, Ellipse, Capsule,
// Sector, Segment, Polygon, Rectangle, RegularPolygon and Box.
type collider[T Number] interface {
	Shape[T]
	CollideCircle(circle Circle[T]) (Contact[T], bool)
	CollideEllipse(ellipse Ellipse[T]) (Contact[T], bool)
	CollideCapsule(capsule Capsule[T]) (Contact[T], bool)
	CollideSector(sector Sector[T]) (Contact[T], bool)
	CollideSegment(segment Segment[T]) (Contact[T], bool)
	CollidePolygon(polygon Polygon[T]) (Contact[T], bool)
	CollideRectangle(rectangle Rectangle[T]) (Contact[T], bool)
	CollideRegularPolygon(polygon RegularPolygon[T]) (Contact[T], bool)
	CollideBox(box Box[T]) (Contact[T], bool)
}

// hitter is a cast with a Hit method for each kind it reaches: Segment and Ray. Raycast reads the
// nine over shapes of a Ray; a Line has none, having no start to cast from.
type hitter[T Number] interface {
	HitCircle(circle Circle[T]) (Hit[T], bool)
	HitEllipse(ellipse Ellipse[T]) (Hit[T], bool)
	HitCapsule(capsule Capsule[T]) (Hit[T], bool)
	HitSector(sector Sector[T]) (Hit[T], bool)
	HitArc(arc Arc[T]) (Hit[T], bool)
	HitSegment(segment Segment[T]) (Hit[T], bool)
	HitRay(ray Ray[T]) (Hit[T], bool)
	HitLine(line Line[T]) (Hit[T], bool)
	HitPolyline(polyline Polyline[T]) (Hit[T], bool)
	HitQuadraticBezier(curve QuadraticBezier[T]) (Hit[T], bool)
	HitCubicBezier(curve CubicBezier[T]) (Hit[T], bool)
	HitPolygon(polygon Polygon[T]) (Hit[T], bool)
	HitRectangle(rectangle Rectangle[T]) (Hit[T], bool)
	HitRegularPolygon(polygon RegularPolygon[T]) (Hit[T], bool)
	HitBox(box Box[T]) (Hit[T], bool)
}

var (
	_ Shape[int]       = Circle[int]{}
	_ Shape[int]       = Ellipse[int]{}
	_ Shape[int]       = Capsule[int]{}
	_ Shape[int]       = Sector[int]{}
	_ Shape[int]       = Segment[int]{}
	_ Shape[int]       = Polygon[int]{}
	_ Shape[int]       = Rectangle[int]{}
	_ Shape[int]       = RegularPolygon[int]{}
	_ Shape[int]       = Box[int]{}
	_ body[int]        = Circle[int]{}
	_ body[int]        = Ellipse[int]{}
	_ body[int]        = Capsule[int]{}
	_ body[int]        = Sector[int]{}
	_ body[int]        = Polygon[int]{}
	_ body[int]        = Rectangle[int]{}
	_ body[int]        = RegularPolygon[int]{}
	_ body[int]        = Box[int]{}
	_ container[int]   = Circle[int]{}
	_ container[int]   = Ellipse[int]{}
	_ container[int]   = Capsule[int]{}
	_ container[int]   = Sector[int]{}
	_ container[int]   = Polygon[int]{}
	_ container[int]   = Rectangle[int]{}
	_ container[int]   = RegularPolygon[int]{}
	_ container[int]   = Box[int]{}
	_ intersector[int] = Circle[int]{}
	_ intersector[int] = Ellipse[int]{}
	_ intersector[int] = Capsule[int]{}
	_ intersector[int] = Sector[int]{}
	_ intersector[int] = Segment[int]{}
	_ intersector[int] = Ray[int]{}
	_ intersector[int] = Line[int]{}
	_ intersector[int] = Polyline[int]{}
	_ intersector[int] = Polygon[int]{}
	_ intersector[int] = Rectangle[int]{}
	_ intersector[int] = RegularPolygon[int]{}
	_ intersector[int] = Box[int]{}
	_ collider[int]    = Circle[int]{}
	_ collider[int]    = Ellipse[int]{}
	_ collider[int]    = Capsule[int]{}
	_ collider[int]    = Sector[int]{}
	_ collider[int]    = Segment[int]{}
	_ collider[int]    = Polygon[int]{}
	_ collider[int]    = Rectangle[int]{}
	_ collider[int]    = RegularPolygon[int]{}
	_ collider[int]    = Box[int]{}
	_ hitter[int]      = Segment[int]{}
	_ hitter[int]      = Ray[int]{}
)

func TestShape(t *testing.T) {
	shapes := []Shape[float64]{
		Circ(Pt(1.0, 1.0), 2.0),
		Cap(Pt(1.0, 2.0), Pt(4.0, -1.0), 1.5),
		Sect(Pt(1.0, 2.0), 3.0, Pi/6, Pi/2),
		Seg(Pt(0.0, 0.0), Pt(3.0, 4.0)),
		Pol(triangleVertices()),
		Rect(Pt(1.0, 2.0), Sz(4.0, 2.0), 0).Rotate(Pi / 6),
		RegularPolygonWithOrientation(Pt(0.0, 0.0), SzU(10.0), 6, OrientationFlatTop),
		BoxFromMinMax(Pt(-1.0, 0.5), Pt(2.0, 3.0)),
		Ell(Pt(1.0, 2.0), Sz(4.0, 2.0), Pi/6),
	}

	t.Run("distance is zero exactly where contains holds", func(t *testing.T) {
		for _, shape := range shapes {
			for _, p := range pointFixtures {
				assert.Equal(t, shape.DistanceTo(p) == 0, shape.Contains(p), fmt.Sprintf("%s → %s: ", shape, p))
				assert.GreaterOrEqual(t, shape.DistanceSquaredTo(p), 0, fmt.Sprintf("%s → %s: ", shape, p))
			}
		}
	})
	t.Run("bounds contain every contained point", func(t *testing.T) {
		for _, shape := range shapes {
			for _, p := range pointFixtures {
				assert.True(t, !shape.Contains(p) || shape.Bounds().Contains(p), fmt.Sprintf("%s → %s: ", shape, p))
			}
		}
	})
	t.Run("the bounding circle contains every contained point", func(t *testing.T) {
		for _, shape := range shapes {
			circle := shape.(bounded[float64]).BoundingCircle()

			for _, p := range pointFixtures {
				assert.True(t, !shape.Contains(p) || circle.Contains(p), fmt.Sprintf("%s → %s: ", shape, p))
			}
		}
	})
	t.Run("far from the origin the float32 bounding circle contains every contained point", func(t *testing.T) {
		for _, offset := range farOffsets {
			for _, shape := range farShapes(offset) {
				circle := shape.(bounded[float32]).BoundingCircle()

				for _, p := range pointFixtures {
					point := p.Cast[float32]().Add(offset)

					assert.True(t, !shape.Contains(point) || circle.Contains(point), fmt.Sprintf("%s → %s: ", shape, point))
				}
			}
		}
	})
	t.Run("a NaN coordinate is contained by nothing and at NaN distance", func(t *testing.T) {
		for _, shape := range shapes {
			for _, p := range []Point[float64]{Pt(math.NaN(), 0.0), Pt(1.0, math.NaN()), Pt(math.Inf(1), 0.0)} {
				assert.False(t, shape.Contains(p), fmt.Sprintf("%s → %s: ", shape, p))
				assert.True(t, math.IsNaN(shape.DistanceTo(p)) || math.IsInf(shape.DistanceTo(p), 1), fmt.Sprintf("%s → %s: ", shape, p))
			}
		}
	})
	t.Run("the nearest point of a NaN coordinate is NaN", func(t *testing.T) {
		for _, shape := range shapes {
			for _, p := range []Point[float64]{Pt(math.NaN(), 0.0), Pt(1.0, math.NaN())} {
				nearest := shape.Nearest(p)

				assert.True(t, math.IsNaN(nearest.X) || math.IsNaN(nearest.Y), fmt.Sprintf("%s → %s: ", shape, p))
			}
		}
	})
	t.Run("the nearest point is contained and at the distance", func(t *testing.T) {
		for _, shape := range shapes {
			for _, p := range pointFixtures {
				assertNearest(t, shape, p)
			}
		}
	})
	t.Run("far from the origin the float32 nearest point is contained", func(t *testing.T) {
		for _, offset := range farOffsets {
			for _, shape := range farShapes(offset) {
				for _, p := range pointFixtures {
					point := p.Cast[float32]().Add(offset)

					assert.True(t, shape.Contains(shape.Nearest(point)), fmt.Sprintf("%s → %s: ", shape, point))
				}
			}
		}
	})
	t.Run("the support lies on the shape and no contained point reaches farther", func(t *testing.T) {
		for _, shape := range convexFixtures() {
			for _, direction := range vectorFixtures {
				support := shape.Support(direction)
				message := fmt.Sprintf("%v → %s: ", shape, direction)

				assert.True(t, shape.Contains(support), message)
				for _, p := range pointFixtures {
					assert.True(t, !shape.Contains(p) || LessOrEqualDelta(p.Vector().Dot(direction), support.Vector().Dot(direction), Delta*(1+direction.Length())), message+p.String())
				}
			}
		}
	})
}

func TestOutline(t *testing.T) {
	outlines := []outline[float64]{
		Seg(Pt(0.0, 0.0), Pt(3.0, 4.0)),
		Pol(triangleVertices()),
		Rect(Pt(1.0, 2.0), Sz(4.0, 2.0), 0).Rotate(Pi / 6),
		RegularPolygonWithOrientation(Pt(0.0, 0.0), SzU(10.0), 6, OrientationFlatTop),
		BoxFromMinMax(Pt(-1.0, 1.0), Pt(3.0, 3.0)),
		PolLn(triangleVertices()),
	}

	t.Run("every edge starts at a vertex and ends at the next", func(t *testing.T) {
		for _, shape := range outlines {
			vertices, edges := slices.Collect(shape.Vertices()), slices.Collect(shape.Edges())

			for i, edge := range edges {
				geomtest.AssertPoint(t, edge.Start, vertices[i], fmt.Sprintf("%s #%d: ", shape, i))
				geomtest.AssertPoint(t, edge.End, vertices[(i+1)%len(vertices)], fmt.Sprintf("%s #%d: ", shape, i))
			}
		}
	})
	t.Run("only the segment and the path are open", func(t *testing.T) {
		assert.False(t, closed[float64](Seg(Pt(0.0, 0.0), Pt(3.0, 4.0))))
		assert.False(t, closed[float64](PolLn(triangleVertices())))
		assert.True(t, closed[float64](Rect(Pt(1.0, 2.0), Sz(4.0, 2.0), 0).Rotate(Pi/6)))
		assert.True(t, closed[float64](Pol(triangleVertices())))
		assert.True(t, closed[float64](RegularPolygonWithOrientation(Pt(0.0, 0.0), SzU(10.0), 6, OrientationFlatTop)))
		assert.True(t, closed[float64](BoxFromMinMax(Pt(-1.0, 1.0), Pt(3.0, 3.0))))
	})
}

func TestIntersector(t *testing.T) {
	shapes := []intersector[float64]{
		Circ(Pt(1.0, 1.0), 2.0),
		Cap(Pt(1.0, 2.0), Pt(4.0, -1.0), 1.5),
		Sect(Pt(1.0, 2.0), 3.0, Pi/6, Pi/2),
		Seg(Pt(0.0, 0.0), Pt(3.0, 4.0)),
		RayThrough(Pt(-1.0, -1.0), Pt(3.0, 4.0)),
		LineThrough(Pt(-1.0, -1.0), Pt(3.0, 4.0)),
		Pol(triangleVertices()),
		Rect(Pt(1.0, 2.0), Sz(4.0, 2.0), 0).Rotate(Pi / 6),
		RegularPolygonWithOrientation(Pt(0.0, 0.0), SzU(10.0), 6, OrientationFlatTop),
		BoxFromMinMax(Pt(-1.0, 0.5), Pt(2.0, 3.0)),
	}
	for _, c := range circleFixtures {
		shapes = append(shapes, c)
	}
	for _, e := range ellipseFixtures {
		shapes = append(shapes, e)
	}
	for _, c := range capsuleFixtures {
		shapes = append(shapes, c)
	}
	for _, s := range sectorFixtures() {
		shapes = append(shapes, s)
	}
	for _, s := range segmentFixtures {
		shapes = append(shapes, s)
	}
	for _, r := range rayFixtures {
		shapes = append(shapes, r)
	}
	for _, l := range lineFixtures {
		shapes = append(shapes, l)
	}
	for _, q := range polylineFixtures() {
		shapes = append(shapes, q)
	}
	for _, p := range polygonFixtures() {
		shapes = append(shapes, p)
	}
	for _, r := range rectFixtures {
		shapes = append(shapes, r)
	}
	for _, rp := range regularPolygonFixtures {
		shapes = append(shapes, rp)
	}
	for _, b := range boxFixtures {
		shapes = append(shapes, b)
	}

	t.Run("either side gives the same answer", func(t *testing.T) {
		for _, a := range shapes {
			for _, b := range shapes {
				assert.Equal(t, intersectsKind(a, b), intersectsKind(b, a), fmt.Sprintf("%s → %s: ", a, b))
			}
		}
	})
	t.Run("a shape enclosed by another intersects it", func(t *testing.T) {
		for _, a := range shapes {
			if _, ok := a.(container[float64]); ok {
				for _, b := range shapes {
					if inner, ok := b.(Shape[float64]); ok {
						assert.True(t, !Contains(a.(Shape[float64]), inner) || intersectsKind(a, b), fmt.Sprintf("%s → %s: ", a, b))
					}
				}
			}
		}
	})
	t.Run("every shape with an area encloses itself", func(t *testing.T) {
		for _, a := range shapes {
			if _, ok := a.(container[float64]); ok {
				assert.True(t, Contains(a.(Shape[float64]), a.(Shape[float64])), fmt.Sprintf("%s: ", a))
			}
		}
	})
	t.Run("far from the origin float32 shapes answer alike from either side and enclose themselves", func(t *testing.T) {
		for _, offset := range farOffsets {
			far := farIntersectors(offset)

			for _, a := range far {
				for _, b := range far {
					assert.Equal(t, intersectsKind(a, b), intersectsKind(b, a), fmt.Sprintf("%s → %s: ", a, b))
				}
				if _, ok := a.(container[float32]); ok {
					assert.True(t, Contains(a.(Shape[float32]), a.(Shape[float32])), fmt.Sprintf("%s: ", a))
					for _, b := range far {
						if inner, ok := b.(Shape[float32]); ok {
							assert.True(t, !Contains(a.(Shape[float32]), inner) || intersectsKind(a, b), fmt.Sprintf("%s → %s: ", a, b))
						}
					}
				}
			}
		}
	})
}

func TestContainer(t *testing.T) {
	var containers []container[float64]
	for _, c := range circleFixtures {
		containers = append(containers, c)
	}
	for _, e := range ellipseFixtures {
		containers = append(containers, e)
	}
	for _, c := range capsuleFixtures {
		containers = append(containers, c)
	}
	for _, s := range sectorFixtures() {
		containers = append(containers, s)
	}
	for _, p := range polygonFixtures() {
		containers = append(containers, p)
	}
	for _, r := range rectFixtures {
		containers = append(containers, r)
	}
	for _, rp := range regularPolygonFixtures {
		containers = append(containers, rp)
	}
	for _, b := range boxFixtures {
		containers = append(containers, b)
	}

	t.Run("a sector is enclosed where the outline about it is, and its own outline where it is", func(t *testing.T) {
		for _, outer := range containers {
			bounds := outer.(Shape[float64]).Bounds()

			for _, fixture := range sectorFixtures() {
				for _, factor := range []float64{0.05, 0.3, 1} {
					for _, sector := range []Sector[float64]{fixture.Scale(factor), fixture.Scale(factor).MoveTo(bounds.Center())} {
						message := fmt.Sprintf("%v → %v: ", outer, sector)

						assert.True(t, !outer.ContainsPolygon(sectorOutline(sector.Scale(1/math.Cos(Pi/256)), 257)) || outer.ContainsSector(sector), message)
						assert.True(t, !outer.ContainsSector(sector) || outer.ContainsPolygon(sectorOutline(sector, 257)), message)
					}
				}
			}
		}
	})
	t.Run("a sector encloses what its outline does, and nothing the outline about it does not", func(t *testing.T) {
		for _, sector := range sectorFixtures() {
			within, about := sectorOutline(sector, 257), sectorOutline(sector.Scale(1/math.Cos(Pi/256)), 257)

			for _, inner := range containers {
				bounds := inner.(Shape[float64]).Bounds()

				for _, shape := range []Shape[float64]{inner.(Shape[float64]), translated(inner.(Shape[float64]), sector.Centroid().Subtract(bounds.Center()))} {
					message := fmt.Sprintf("%v → %v: ", sector, shape)

					assert.True(t, !Contains[float64](within, shape) || Contains[float64](sector, shape), message)
					assert.True(t, !Contains[float64](sector, shape) || Contains[float64](about, shape), message)
				}
			}
		}
	})
}

func TestBody(t *testing.T) {
	bodies := []body[float64]{
		Circ(Pt(1.0, 1.0), 2.0),
		Cap(Pt(1.0, 2.0), Pt(4.0, -1.0), 1.5),
		Sect(Pt(1.0, 2.0), 3.0, Pi/6, Pi/2),
		Pol(triangleVertices()),
		Rect(Pt(1.0, 2.0), Sz(4.0, 2.0), 0).Rotate(Pi / 6),
		RegularPolygonWithOrientation(Pt(0.0, 0.0), SzU(10.0), 6, OrientationFlatTop),
		BoxFromMinMax(Pt(-1.0, 1.0), Pt(3.0, 3.0)),
		Ell(Pt(1.0, 2.0), Sz(4.0, 2.0), Pi/6),
	}

	t.Run("the centroid lies within the shape", func(t *testing.T) {
		for _, s := range bodies {
			assert.True(t, s.Contains(s.Centroid()), fmt.Sprintf("%v: ", s))
		}
	})
	t.Run("the inertia is positive and below the area at the farthest corner", func(t *testing.T) {
		for _, s := range bodies {
			bounds := s.Bounds()
			reach := max(bounds.Min.DistanceSquaredTo(s.Centroid()), bounds.Max.DistanceSquaredTo(s.Centroid()))

			assert.Greater(t, s.Inertia(), 0, fmt.Sprintf("%v: ", s))
			assert.Less(t, s.Inertia(), s.Area()*reach, fmt.Sprintf("%v: ", s))
		}
	})
}

func TestDistance(t *testing.T) {
	t.Run("the gap between two shapes apart", func(t *testing.T) {
		geomtest.AssertNumber(t, Distance[float64](BoxFromMinMax(Pt(0.0, 0.0), Pt(1.0, 1.0)), BoxFromMinMax(Pt(4.0, 5.0), Pt(6.0, 6.0))), 5.0)
		geomtest.AssertNumber(t, Distance[float64](Circ(Pt(0.0, 0.0), 1.0), Circ(Pt(5.0, 0.0), 1.5)), 2.5)
		geomtest.AssertNumber(t, Distance[float64](Circ(Pt(0.0, 3.0), 1.0), Rect(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)), 1.0)
		geomtest.AssertNumber(t, Distance[float64](Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0), Ell(Pt(9.0, 0.0), Sz(2.0, 3.0), 0)), 3.0)
		geomtest.AssertNumber(t, Distance[float64](Seg(Pt(0.0, 0.0), Pt(4.0, 0.0)), Seg(Pt(0.0, 2.0), Pt(4.0, 3.0))), 2.0)
	})
	t.Run("int measures in float64", func(t *testing.T) {
		geomtest.AssertNumber(t, Distance[int](BoxFromMinMax(Pt(0, 0), Pt(1, 1)), BoxFromMinMax(Pt(2, 2), Pt(3, 3))), math.Sqrt2)
	})
	t.Run("two boxes are as far apart as the gap IntersectsBox reads", func(t *testing.T) {
		for _, a := range boxFixtures {
			for _, b := range boxFixtures {
				message := fmt.Sprintf("%v → %v: ", a, b)
				distance := DistanceSquared[float64](a, b)

				assert.Equal(t, distance == 0, a.IntersectsBox(b), message)
				assert.True(t, EqualDelta(distance, DistanceSquared[float64](a.Rectangle(), b.Rectangle()), 1e-9*(1+distance)), message)
			}
		}
	})
	t.Run("two circles are as far apart as the circle says", func(t *testing.T) {
		for _, a := range circleFixtures {
			for _, b := range circleFixtures {
				assert.Equal(t, DistanceSquared[float64](a, b), a.DistanceSquaredToCircle(b), fmt.Sprintf("%v → %v: ", a, b))
			}
		}
	})
	t.Run("two segments are as far apart as the segment says", func(t *testing.T) {
		for _, a := range segmentFixtures {
			for _, b := range segmentFixtures {
				assert.Equal(t, DistanceSquared[float64](a, b), a.DistanceSquaredToSegment(b), fmt.Sprintf("%v → %v: ", a, b))
			}
		}
	})
	t.Run("a shape in a notch is measured to the notch", func(t *testing.T) {
		polygon := Pol([]Point[float64]{Pt(0.0, 0.0), Pt(6.0, 0.0), Pt(6.0, 6.0), Pt(4.0, 6.0), Pt(4.0, 2.0), Pt(2.0, 2.0), Pt(2.0, 6.0), Pt(0.0, 6.0)})

		geomtest.AssertNumber(t, Distance[float64](polygon, Ell(Pt(3.0, 5.0), Sz(0.5, 1.0), 0)), 0.5)
		geomtest.AssertNumber(t, Distance[float64](BoxFromMinMax(Pt(2.5, 4.0), Pt(3.5, 5.0)), polygon), 0.5)
		geomtest.AssertNumber(t, Distance[float64](polygon, Pol([]Point[float64]{Pt(2.5, 4.0), Pt(3.5, 4.0), Pt(3.0, 3.0)})), 0.5)
	})
	t.Run("an int regular polygon its rounding dented is measured to its outline", func(t *testing.T) {
		dented := RegularPolygon[int]{Pt(3, 1), Sz(4, 1), 6, 1.9159734899425116, 0.8317173387958766}
		other := RegularPolygon[int]{Pt(1, -3), Sz(3, 3), 6, 5.427216010486167, 0.5816309704405594}

		assert.False(t, dented.Polygon().IsConvex())
		assert.False(t, Intersects[int](dented, other))
		assert.Equal(t, Distance[int](dented, other), Distance[int](dented.Polygon(), other))
		assert.Equal(t, Distance[int](other, dented), Distance[int](dented, other))
	})
	t.Run("a small int regular polygon its rounding left convex is measured by its supports", func(t *testing.T) {
		small, ellipse := RegPol(Pt(0, 0), Sz(2, 2), 6, 0, 0), Ell(Pt(9, 0), Sz(3, 2), 0)

		assert.True(t, small.Polygon().IsConvex())
		assert.Equal(t, Distance[int](small, ellipse), Distance[int](small.Polygon(), ellipse))
	})
	t.Run("a shape in the notch of a sector past half a turn is measured to its radii", func(t *testing.T) {
		sector, box := notchedSector(), BoxFromMinMax(Pt(2.0, -0.5), Pt(3.0, 0.5))

		geomtest.AssertNumber(t, Distance[float64](sector, box), 1.5/math.Sqrt2)
		geomtest.AssertNumber(t, Distance[float64](box, sector), 1.5/math.Sqrt2)
		geomtest.AssertNumber(t, Distance[float64](sector, Circ(Pt(3.0, 0.0), 1.0)), 3/math.Sqrt2-1)
	})
	t.Run("an empty polygon is infinitely far", func(t *testing.T) {
		box := BoxFromMinMax(Pt(4.0, 2.0), Pt(6.0, 3.0))

		assert.True(t, math.IsInf(Distance[float64](Polygon[float64]{}, box), 1))
		assert.True(t, math.IsInf(Distance[float64](box, RegularPolygon[float64]{}), 1))
		assert.True(t, math.IsInf(Distance[float64](Circ(Pt(0.0, 0.0), 1.0), RegularPolygon[float64]{}), 1))
		assert.True(t, math.IsInf(Distance[float64](RegPol(Pt(0.0, 0.0), Sz(2.0, 2.0), 4, 0, 0), RegularPolygon[float64]{}), 1))
		assert.True(t, math.IsInf(Distance[float64](Ell(Pt(0.0, 0.0), Sz(2.0, 1.0), 0), RegularPolygon[float64]{}), 1))
	})
	t.Run("zero exactly where the shapes intersect, and the same from either side", func(t *testing.T) {
		shapes := shapeFixtures()

		for _, a := range shapes {
			for _, b := range shapes {
				message := fmt.Sprintf("%v → %v: ", a, b)
				distance := Distance(a, b)

				assert.Equal(t, distance == 0, Intersects(a, b), message)
				assert.True(t, EqualDelta(distance, Distance(b, a), 1e-5*(1+distance)), message)
			}
		}
	})
	t.Run("two outlines far apart are measured to the tolerance, not to a share of the gap", func(t *testing.T) {
		box := BoxFromMinMax(Pt(0.0, 0.0), Pt(1.0, 10.0))

		for _, rectangle := range []Rectangle[float64]{Rect(Pt(20.0, 5.0), Sz(1.0, 10.0), 2e-6), Rect(Pt(1000.0, 5.0), Sz(1.0, 10.0), 0.000199)} {
			expected := math.Inf(1)
			for a := range box.Edges() {
				for b := range rectangle.Edges() {
					expected = min(expected, a.DistanceToSegment(b))
				}
			}

			assert.True(t, EqualDelta(Distance[float64](box, rectangle), expected, Delta), fmt.Sprintf("%v → %v: %v, %v", box, rectangle, Distance[float64](box, rectangle), expected))
		}
	})
	t.Run("a circle whose center is a radius from the other only past the rounding of a root is apart", func(t *testing.T) {
		circle, ellipse := Circ(Pt(-5, -1), 2), Ell(Pt(-2, 3), Sz(3, 3), 4.71238898038469)

		assert.False(t, Intersects[int](circle, ellipse))
		assert.Greater(t, Distance[int](circle, ellipse), 0)
		assert.Greater(t, Distance[int](ellipse, circle), 0)
	})
	t.Run("a point as a segment is at the distance the shape gives it", func(t *testing.T) {
		for _, a := range shapeFixtures() {
			for _, p := range pointFixtures {
				expected := a.DistanceTo(p)
				if _, ok := a.(RegularPolygon[float64]); ok && math.IsInf(expected, 1) {
					continue
				}

				distance := Distance[float64](a, Seg(p, p))

				assert.True(t, EqualDelta(distance, expected, 1e-5*(1+expected)), fmt.Sprintf("%v → %s: %v, %v", a, p, distance, expected))
			}
		}
	})
	t.Run("shapes known by their support are as far apart as the kinds they hold", func(t *testing.T) {
		for _, a := range convexFixtures() {
			for _, b := range convexFixtures() {
				expected := Distance[float64](a, b)
				distance := Distance[float64](foreignShape[float64]{a}, foreignShape[float64]{b})

				assert.True(t, EqualDelta(distance, expected, 1e-5*(1+expected)), fmt.Sprintf("%v → %v: %v, %v", a, b, distance, expected))
			}
		}
	})
	t.Run("far from the origin float32 shapes are at no distance exactly where they intersect", func(t *testing.T) {
		for _, offset := range farOffsets {
			far := farShapes(offset)

			for _, a := range far {
				for _, b := range far {
					assert.Equal(t, Distance(a, b) == 0, Intersects(a, b), fmt.Sprintf("%v → %v: ", a, b))
				}
			}
		}
	})
	t.Run("a NaN coordinate is at no distance from nothing", func(t *testing.T) {
		ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)

		assert.NotEqual(t, Distance[float64](ellipse, Ell(Pt(math.NaN(), 0.0), Sz(4.0, 2.0), 0)), 0)
		assert.NotEqual(t, Distance[float64](Circ(Pt(math.NaN(), 0.0), 1.0), ellipse), 0)
	})
	t.Run("allocates nothing for shapes held as Shape", func(t *testing.T) {
		var rectangle, ellipse Shape[float64] = Rect(Pt(0.0, 0.0), Sz(4.0, 2.0), 0).Rotate(0.3), Ell(Pt(9.0, 0.0), Sz(2.0, 1.0), 0.2)

		assert.Allocates(t, func() {
			sinkBool = Distance(rectangle, ellipse) > 0
		}, 0)
	})
	t.Run("allocates nothing for shapes given as values", func(t *testing.T) {
		polygon, sector, ellipse := Pol(cornerVertices()), Sect(Pt(0.0, 0.0), 3.0, 0, 5), Ell(Pt(9.0, 0.0), Sz(2.0, 1.0), 0.2)

		assert.Allocates(t, func() {
			sinkBool = Distance(polygon, ellipse) > 0
		}, 0)
		assert.Allocates(t, func() {
			sinkBool = Distance(ellipse, sector) > 0
		}, 0)
	})
}

func TestDistanceSquared(t *testing.T) {
	t.Run("the square of the distance", func(t *testing.T) {
		geomtest.AssertNumber(t, DistanceSquared[int](BoxFromMinMax(Pt(0, 0), Pt(1, 1)), BoxFromMinMax(Pt(2, 2), Pt(3, 3))), 2.0)
		geomtest.AssertNumber(t, DistanceSquared[float64](Circ(Pt(0.0, 0.0), 1.0), Circ(Pt(5.0, 0.0), 1.5)), 6.25)
		geomtest.AssertNumber(t, DistanceSquared[float64](Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0), Ell(Pt(9.0, 0.0), Sz(2.0, 3.0), 0)), 9.0)
	})
	t.Run("zero for shapes that intersect", func(t *testing.T) {
		geomtest.AssertNumber(t, DistanceSquared[float64](Circ(Pt(0.0, 0.0), 1.0), Circ(Pt(1.5, 0.0), 1.5)), 0.0)
	})
	t.Run("over the fixtures it is the square of Distance", func(t *testing.T) {
		for _, a := range shapeFixtures() {
			for _, b := range shapeFixtures() {
				distance := Distance(a, b)

				geomtest.AssertNumber(t, DistanceSquared(a, b), distance*distance, fmt.Sprintf("%v → %v: ", a, b))
			}
		}
	})
}

func BenchmarkDistanceSquared(b *testing.B) {
	var box, other, ellipse Shape[float64] = BoxFromMinMax(Pt(0.0, 0.0), Pt(4.0, 2.0)), BoxFromMinMax(Pt(7.0, 5.0), Pt(9.0, 6.0)), Ell(Pt(9.0, 0.0), Sz(2.0, 1.0), 0.2)

	b.Run("by the method naming the kind", func(b *testing.B) {
		for b.Loop() {
			sinkBool = DistanceSquared(box, other) > 0
		}
	})
	b.Run("by supports", func(b *testing.B) {
		for b.Loop() {
			sinkBool = DistanceSquared(box, ellipse) > 0
		}
	})
}

func TestNearest(t *testing.T) {
	t.Run("the point of each shape nearest the other", func(t *testing.T) {
		first, second := Nearest[float64](BoxFromMinMax(Pt(0.0, 0.0), Pt(1.0, 1.0)), BoxFromMinMax(Pt(3.0, 2.0), Pt(4.0, 4.0)))

		geomtest.AssertPoint(t, first, Pt(1.0, 1.0))
		geomtest.AssertPoint(t, second, Pt(3.0, 2.0))
	})
	t.Run("a circle gives the point of its boundary toward the other, on either side", func(t *testing.T) {
		circle, box := Circ(Pt(0.0, 0.0), 1.0), BoxFromMinMax(Pt(3.0, -1.0), Pt(5.0, 1.0))

		first, second := Nearest[float64](circle, box)

		geomtest.AssertPoint(t, first, Pt(1.0, 0.0))
		geomtest.AssertPoint(t, second, Pt(3.0, 0.0))

		first, second = Nearest[float64](box, circle)

		geomtest.AssertPoint(t, first, Pt(3.0, 0.0))
		geomtest.AssertPoint(t, second, Pt(1.0, 0.0))

		first, second = Nearest[float64](circle, Circ(Pt(5.0, 0.0), 1.5))

		geomtest.AssertPoint(t, first, Pt(1.0, 0.0))
		geomtest.AssertPoint(t, second, Pt(3.5, 0.0))
	})
	t.Run("a circle and a shape of another package are measured by the point of the shape nearest the center", func(t *testing.T) {
		circle, box := Circ(Pt(0.0, 0.0), 1.0), foreignShape[float64]{BoxFromMinMax(Pt(3.0, -1.0), Pt(5.0, 1.0))}

		first, second := Nearest[float64](circle, box)

		geomtest.AssertPoint(t, first, Pt(1.0, 0.0))
		geomtest.AssertPoint(t, second, Pt(3.0, 0.0))
	})
	t.Run("a shape in the notch of a polygon is measured to the notch, on either side", func(t *testing.T) {
		box, polygon := BoxFromMinMax(Pt(2.5, 3.0), Pt(4.0, 4.0)), Pol(cornerVertices())

		first, second := Nearest[float64](box, polygon)

		geomtest.AssertPoint(t, first, Pt(2.5, 3.0))
		geomtest.AssertPoint(t, second, Pt(2.0, 3.0))

		first, second = Nearest[float64](polygon, box)

		geomtest.AssertPoint(t, first, Pt(2.0, 3.0))
		geomtest.AssertPoint(t, second, Pt(2.5, 3.0))
	})
	t.Run("a shape in the notch of a sector past half a turn is measured to the nearer radius, on either side", func(t *testing.T) {
		sector, box := notchedSector(), BoxFromMinMax(Pt(2.0, -0.5), Pt(3.0, 1.0))

		first, second := Nearest[float64](sector, box)

		geomtest.AssertPoint(t, first, Pt(1.5, 1.5))
		geomtest.AssertPoint(t, second, Pt(2.0, 1.0))

		first, second = Nearest[float64](box, sector)

		geomtest.AssertPoint(t, first, Pt(2.0, 1.0))
		geomtest.AssertPoint(t, second, Pt(1.5, 1.5))

		first, second = Nearest[float64](sector, BoxFromMinMax(Pt(2.0, -1.0), Pt(3.0, 0.5)))

		geomtest.AssertPoint(t, first, Pt(1.5, -1.5))
		geomtest.AssertPoint(t, second, Pt(2.0, -1.0))
	})
	t.Run("shapes that intersect share one point", func(t *testing.T) {
		first, second := Nearest[float64](BoxFromMinMax(Pt(0.0, 0.0), Pt(2.0, 2.0)), BoxFromMinMax(Pt(2.0, 2.0), Pt(3.0, 3.0)))

		geomtest.AssertPoint(t, first, Pt(2.0, 2.0))
		geomtest.AssertPoint(t, second, Pt(2.0, 2.0))
	})
	t.Run("a shape wholly within a polygon that is not convex shares a point of its own, and the polygon within a shape a point of an edge", func(t *testing.T) {
		box, polygon := BoxFromMinMax(Pt(0.5, 0.5), Pt(1.5, 1.5)), Pol(cornerVertices())

		first, second := Nearest[float64](box, polygon)

		geomtest.AssertPoint(t, first, Pt(0.5, 0.5))
		geomtest.AssertPoint(t, second, Pt(0.5, 0.5))

		first, second = Nearest[float64](polygon, BoxFromMinMax(Pt(-1.0, -1.0), Pt(7.0, 7.0)))

		geomtest.AssertPoint(t, first, second)
		assert.True(t, polygon.Contains(first), first.String())
	})
	t.Run("an empty polygon gives the zero point", func(t *testing.T) {
		first, second := Nearest[float64](Circ(Pt(3.0, 3.0), 1.0), Polygon[float64]{})

		geomtest.AssertPoint(t, first, Pt(0.0, 0.0))
		geomtest.AssertPoint(t, second, Pt(0.0, 0.0))
	})
	t.Run("int rounds the points", func(t *testing.T) {
		first, second := Nearest[int](BoxFromMinMax(Pt(0, 0), Pt(1, 1)), Ell(Pt(5, 5), Sz(2, 1), 0.5))

		geomtest.AssertPoint(t, first, Pt(1, 1))
		geomtest.AssertPoint(t, second, Pt(3, 4))
	})
	t.Run("over the fixtures the points lie on their shapes, as far apart as Distance, and are one where they intersect", func(t *testing.T) {
		for _, a := range shapeFixtures() {
			for _, b := range shapeFixtures() {
				first, second := Nearest(a, b)
				message := fmt.Sprintf("%v → %v: %v, %v", a, b, first, second)

				assert.LessOrEqual(t, a.DistanceTo(first), 1e-9, message)
				assert.LessOrEqual(t, b.DistanceTo(second), 1e-9, message)
				assert.True(t, EqualDelta(first.DistanceTo(second), Distance(a, b), 1e-5), message)
				assert.True(t, !Intersects(a, b) || first == second, message)
			}
		}
	})
	t.Run("far from the origin float32 points lie on their shapes, as far apart as Distance", func(t *testing.T) {
		for _, offset := range farOffsets {
			far := farShapes(offset)

			for _, a := range far {
				for _, b := range far {
					first, second := Nearest(a, b)
					message := fmt.Sprintf("%v → %v: %v, %v", a, b, first, second)

					assert.Less(t, a.DistanceTo(first), 0.5, message)
					assert.Less(t, b.DistanceTo(second), 0.5, message)
					assert.True(t, EqualDelta(first.DistanceTo(second), Distance(a, b), 0.5), message)
				}
			}
		}
	})
	t.Run("int shapes far from the origin are measured as they are near it", func(t *testing.T) {
		far := Vec(1<<25, -(1 << 25))

		first, second := Nearest[int](BoxFromMinMax(Pt(0, 0), Pt(1, 1)).Translate(far), BoxFromMinMax(Pt(3, 2), Pt(4, 4)).Translate(far))

		geomtest.AssertPoint(t, first, Pt(1, 1).Add(far))
		geomtest.AssertPoint(t, second, Pt(3, 2).Add(far))
	})
	t.Run("allocates nothing for shapes held as Shape", func(t *testing.T) {
		var circle, rectangle, ellipse Shape[float64] = Circ(Pt(-4.0, 0.0), 1.0), Rect(Pt(0.0, 0.0), Sz(4.0, 2.0), 0).Rotate(0.3), Ell(Pt(9.0, 0.0), Sz(2.0, 1.0), 0.2)

		assert.Allocates(t, func() {
			first, second := Nearest(rectangle, ellipse)
			sinkBool = first == second

			first, second = Nearest(circle, rectangle)
			sinkBool = first == second
		}, 0)
	})
	t.Run("allocates nothing for shapes given as values", func(t *testing.T) {
		polygon, sector, ellipse := Pol(cornerVertices()), Sect(Pt(0.0, 0.0), 3.0, 0, 5), Ell(Pt(9.0, 0.0), Sz(2.0, 1.0), 0.2)

		assert.Allocates(t, func() {
			first, second := Nearest(polygon, ellipse)
			sinkBool = first == second

			first, second = Nearest(ellipse, sector)
			sinkBool = first == second
		}, 0)
	})
}

func BenchmarkNearest(b *testing.B) {
	var box, other, ellipse Shape[float64] = BoxFromMinMax(Pt(0.0, 0.0), Pt(4.0, 2.0)), BoxFromMinMax(Pt(7.0, 5.0), Pt(9.0, 6.0)), Ell(Pt(9.0, 0.0), Sz(2.0, 1.0), 0.2)

	b.Run("two outlines", func(b *testing.B) {
		for b.Loop() {
			first, second := Nearest(box, other)
			sinkBool = first == second
		}
	})
	b.Run("a round shape", func(b *testing.B) {
		for b.Loop() {
			first, second := Nearest(box, ellipse)
			sinkBool = first == second
		}
	})
}

func TestContains(t *testing.T) {
	t.Run("a pair with a named method answers as the method does", func(t *testing.T) {
		box := BoxFromMinMax(Pt(0.0, 0.0), Pt(10.0, 10.0))

		assert.True(t, Contains[float64](box, Circ(Pt(5.0, 5.0), 5.0)))
		assert.False(t, Contains[float64](box, Circ(Pt(5.0, 5.0), 5.5)))
		assert.True(t, Contains[float64](Circ(Pt(5.0, 5.0), 8.0), box))
		assert.False(t, Contains[float64](Seg(Pt(0.0, 0.0), Pt(10.0, 0.0)), box))
	})
	t.Run("shapes known by their support are held by none the named methods do not hold, and every one shrunk", func(t *testing.T) {
		for _, a := range shapeFixtures() {
			if _, ok := a.(container[float64]); !ok {
				continue
			}

			for _, b := range convexFixtures() {
				message := fmt.Sprintf("%v → %v: ", a, b)
				contains := Contains(a, b)

				assert.True(t, !Contains[float64](a, foreignShape[float64]{b}) || contains, message)
				assert.True(t, !contains || Contains[float64](a, foreignShape[float64]{scaled(b, 0.99)}), message)
			}
		}
	})
	t.Run("convex shapes holding by their support hold none the named methods do not, and every one shrunk", func(t *testing.T) {
		for _, a := range convexFixtures() {
			if _, ok := a.(container[float64]); !ok {
				continue
			}

			for _, b := range convexFixtures() {
				message := fmt.Sprintf("%v → %v: ", a, b)
				contains := Contains(a, b)

				assert.True(t, !Contains[float64](foreignShape[float64]{a}, b) || contains, message)
				assert.True(t, !contains || Contains[float64](foreignShape[float64]{a}, scaled(b, 0.99)), message)
			}
		}
	})
	t.Run("an ellipse lies between the polygon within it and the polygon about it", func(t *testing.T) {
		for _, ellipse := range ellipseFixtures {
			if !ellipse.Radius.IsPositive() {
				continue
			}

			within := ellipse.RegularPolygon(64, OrientationPointyTop)
			about := ellipse.Scale(1/math.Cos(Pi/64)).RegularPolygon(64, OrientationPointyTop)

			for _, other := range shapeFixtures() {
				message := fmt.Sprintf("%v → %v: ", ellipse, other)

				assert.True(t, !Contains(within, other) || Contains[float64](ellipse, other), message+"holds: ")
				assert.True(t, !Contains[float64](ellipse, other) || Contains(about, other), message+"holds: ")
				assert.True(t, !Contains[float64](other, about) || Contains[float64](other, ellipse), message+"lies within: ")
				assert.True(t, !Contains[float64](other, ellipse) || Contains[float64](other, within), message+"lies within: ")
			}
		}
	})
	t.Run("an ellipse touching a shape from inside lies within it, and not a tolerance out", func(t *testing.T) {
		box := BoxFromMinMax(Pt(-4.0, -2.0), Pt(4.0, 2.0))

		assert.True(t, Contains[float64](box, Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)))
		assert.False(t, Contains[float64](box, Ell(Pt(1e-4, 0.0), Sz(4.0, 2.0), 0)))
		assert.True(t, Contains[float64](Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0), Circ(Pt(0.0, 0.0), 2.0)))
		assert.False(t, Contains[float64](Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0), Circ(Pt(0.0, 0.0), 2.0+1e-4)))
		assert.True(t, Contains[float64](Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0), Seg(Pt(-4.0, 0.0), Pt(4.0, 0.0))))
		assert.False(t, Contains[float64](Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0), Seg(Pt(-4.0, 0.0), Pt(4.0+1e-4, 0.0))))
	})
	t.Run("a shape of another package is decided by its supports though it has the named methods", func(t *testing.T) {
		box := impostorShape[float64]{BoxFromMinMax(Pt(0.0, 0.0), Pt(2.0, 2.0))}

		assert.False(t, Contains[float64](box, Circ(Pt(9.0, 9.0), 1.0)))
	})
	t.Run("a segment holds the part of itself and nothing with an area", func(t *testing.T) {
		segment := Seg(Pt(0.0, 0.0), Pt(3.0, 4.0))

		assert.True(t, Contains[float64](segment, foreignShape[float64]{Seg(Pt(0.6, 0.8), Pt(2.4, 3.2))}))
		assert.False(t, Contains[float64](segment, foreignShape[float64]{Seg(Pt(0.6, 0.8), Pt(3.6, 4.8))}))
		assert.False(t, Contains[float64](segment, Ell(Pt(1.5, 2.0), Sz(0.5, 0.25), 0)))
	})
	t.Run("an ellipse holds an equal one, and a round shape within one of nearly its own form is not taken to lie within it", func(t *testing.T) {
		ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0.3)

		assert.True(t, Contains[float64](ellipse.Scale(1.01), ellipse))
		assert.True(t, Contains[float64](ellipse, ellipse))
		assert.True(t, Contains[float64](ellipse, ellipse.Rotate(2*Pi)))
		assert.False(t, Contains[float64](ellipse, ellipse.Scale(1-1e-6)))
		assert.False(t, Contains[float64](ellipse, ellipse.Rotate(Pi)))
		assert.False(t, Contains[float64](foreignShape[float64]{ellipse}, ellipse))
	})
	t.Run("a notch of a polygon is not filled in", func(t *testing.T) {
		polygon := Pol([]Point[float64]{Pt(0.0, 0.0), Pt(6.0, 0.0), Pt(6.0, 6.0), Pt(4.0, 6.0), Pt(4.0, 2.0), Pt(2.0, 2.0), Pt(2.0, 6.0), Pt(0.0, 6.0)})

		assert.True(t, Contains[float64](polygon, Ell(Pt(1.0, 1.0), Sz(0.5, 0.25), 0)))
		assert.True(t, Contains[float64](polygon, Ell(Pt(3.0, 1.0), Sz(2.5, 0.5), 0)))
		assert.True(t, Contains[float64](polygon, Ell(Pt(1.0, 4.0), Sz(1.0, 2.0), 0)))
		assert.False(t, Contains[float64](polygon, Ell(Pt(1.0+1e-4, 4.0), Sz(1.0, 2.0), 0)))
		assert.False(t, Contains[float64](polygon, Ell(Pt(3.0, 5.0), Sz(0.5, 0.5), 0)))
		assert.False(t, Contains[float64](polygon, Ell(Pt(3.0, 2.5), Sz(2.5, 1.0), 0)))
		assert.False(t, Contains[float64](polygon, Ell(Pt(-1.0, 0.0), Sz(1.0, 0.5), 0)))
		assert.False(t, Contains[float64](Pol([]Point[float64]{Pt(0.0, 0.0), Pt(6.0, 0.0)}), Ell(Pt(3.0, 0.5), Sz(1.0, 0.5), 0)))
		assert.True(t, Contains[float64](polygon, foreignShape[float64]{Seg(Pt(0.5, 1.0), Pt(5.5, 1.0))}))
		assert.False(t, Contains[float64](polygon, foreignShape[float64]{Seg(Pt(1.0, 4.0), Pt(5.0, 4.0))}))
		assert.False(t, Contains[float64](polygon, Ell(Pt(3.0, 4.0), Sz(2.0, 0), 0)))
		assert.True(t, Contains[float64](Pol(reverse(polygon.Points)), Ell(Pt(1.0, 4.0), Sz(1.0, 2.0), 0)))
		assert.False(t, Contains[float64](Pol(reverse(polygon.Points)), Ell(Pt(3.0, 2.5), Sz(2.5, 1.0), 0)))
		assert.True(t, Contains[float64](Ell(Pt(3.0, 3.0), Sz(10.0, 10.0), 0), polygon))
	})
	t.Run("an int shape outside a polygon that is not convex is not held, though the middle of its supports rounds inside", func(t *testing.T) {
		polygon := Pol([]Point[int]{Pt(4, 0), Pt(3, 5), Pt(-4, -3), Pt(8, 0), Pt(9, 6), Pt(5, 7)})

		assert.False(t, Contains[int](polygon, foreignShape[int]{Sect(Pt(9, 1), 2, 4.01, 0.55)}))
	})
	t.Run("an int shape lies within a polygon that is not convex as its float64 copy does", func(t *testing.T) {
		polygon := Pol([]Point[int]{Pt(4, 0), Pt(3, 5), Pt(-4, -3), Pt(8, 0), Pt(9, 6), Pt(5, 7)})

		for x := -4; x <= 10; x++ {
			for y := -3; y <= 7; y++ {
				for _, angle := range []float64{0, 1.59, 3.31, 4.01} {
					for radius := 1; radius <= 3; radius++ {
						sector := Sect(Pt(x, y), radius, angle, 0.55)
						message := fmt.Sprintf("%v → %v: ", polygon, sector)

						assert.Equal(t, Contains[int](polygon, foreignShape[int]{sector}), Contains[float64](polygon.Float(), foreignShape[float64]{sector.Float()}), message)
					}
				}
			}
		}
	})
	t.Run("the notch of a sector past half a turn is not filled in", func(t *testing.T) {
		sector := notchedSector()

		assert.True(t, Contains[float64](sector, Ell(Pt(-3.0, 0.0), Sz(1.0, 0.5), 0)))
		assert.True(t, Contains[float64](sector, Ell(Pt(-2.5, 0.0), Sz(2.5, 1.0), 0)))
		assert.False(t, Contains[float64](sector, Ell(Pt(3.0, 0.0), Sz(1.0, 0.5), 0)))
		assert.False(t, Contains[float64](sector, Ell(Pt(0.0, 0.0), Sz(1.0, 1.0), 0)))
		assert.False(t, Contains[float64](sector, Ell(Pt(-3.0, 0.0), Sz(2.5, 1.0), 0)))
		assert.True(t, Contains[float64](sector, foreignShape[float64]{Seg(Pt(-3.0, -1.0), Pt(-3.0, 1.0))}))
		assert.False(t, Contains[float64](sector, foreignShape[float64]{Seg(Pt(2.0, -3.0), Pt(2.0, 3.0))}))
		assert.False(t, Contains[float64](sector, Ell(Pt(2.0, 0.0), Sz(0, 3.0), 0)))
		assert.True(t, Contains[float64](Sect(Pt(0.0, 0.0), 5.0, 0, 2*Pi), Ell(Pt(3.0, 0.0), Sz(1.0, 0.5), 0)))
	})
	t.Run("an empty polygon holds nothing and lies within nothing", func(t *testing.T) {
		ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)

		assert.False(t, Contains[float64](ellipse, Polygon[float64]{}))
		assert.False(t, Contains[float64](ellipse, RegularPolygon[float64]{}))
		assert.False(t, Contains[float64](Polygon[float64]{}, ellipse))
		assert.False(t, Contains[float64](RegularPolygon[float64]{}, ellipse))
	})
	t.Run("a NaN coordinate lies within nothing and holds nothing", func(t *testing.T) {
		ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)

		assert.False(t, Contains[float64](ellipse, Ell(Pt(math.NaN(), 0.0), Sz(1.0, 1.0), 0)))
		assert.False(t, Contains[float64](Ell(Pt(math.NaN(), 0.0), Sz(4.0, 2.0), 0), Circ(Pt(0.0, 0.0), 1.0)))
	})
	t.Run("an int ellipse lies within an outline it touches on the lattice", func(t *testing.T) {
		far := Vec(1<<25, -(1 << 25))

		for _, offset := range []Vector[int]{{}, far} {
			assert.True(t, Contains[int](BoxFromMinMax(Pt(-4, -2), Pt(4, 2)).Translate(offset), Ell(Pt(0, 0), Sz(4, 2), 0).Translate(offset)))
			assert.False(t, Contains[int](BoxFromMinMax(Pt(-3, -2), Pt(4, 2)).Translate(offset), Ell(Pt(0, 0), Sz(4, 2), 0).Translate(offset)))
		}
	})
	t.Run("an int flat ellipse reaching out of a flat polygon does not lie within it", func(t *testing.T) {
		assert.False(t, Contains[int](Pol([]Point[int]{Pt(10, 11), Pt(11, 5)}), Ell(Pt(11, 5), Sz(3, 0), 2.3767601586650002)))
	})
	t.Run("far from the origin a float32 ellipse lies within the box about it", func(t *testing.T) {
		for _, offset := range farOffsets {
			ellipse := Ell[float32](Pt[float32](0, 0), Sz[float32](4, 2), 0).Translate(offset)

			assert.True(t, Contains[float32](ellipse.Bounds(), ellipse))
			assert.False(t, Contains[float32](ellipse.Bounds().Translate(Vec[float32](1, 0)), ellipse))
		}
	})
	t.Run("allocates nothing for shapes held as Shape", func(t *testing.T) {
		var box, circle, ellipse Shape[float64] = BoxFromMinMax(Pt(0.0, 0.0), Pt(10.0, 10.0)), Circ(Pt(5.0, 5.0), 2.0), Ell(Pt(5.0, 5.0), Sz(3.0, 2.0), 0.2)

		assert.Allocates(t, func() {
			sinkBool = Contains(box, circle)
		}, 0)
		assert.Allocates(t, func() {
			sinkBool = Contains(box, ellipse)
		}, 0)
	})
	t.Run("allocates nothing for shapes given as values", func(t *testing.T) {
		polygon, sector, ellipse := Pol(cornerVertices()), Sect(Pt(0.0, 0.0), 3.0, 0, 5), Ell(Pt(1.0, 1.0), Sz(1.0, 0.5), 0.2)

		assert.Allocates(t, func() {
			sinkBool = Contains(polygon, ellipse)
		}, 0)
		assert.Allocates(t, func() {
			sinkBool = Contains(sector, ellipse)
		}, 0)
	})
}

func BenchmarkContains(b *testing.B) {
	var box, circle, ellipse Shape[float64] = BoxFromMinMax(Pt(0.0, 0.0), Pt(10.0, 10.0)), Circ(Pt(5.0, 5.0), 2.0), Ell(Pt(5.0, 5.0), Sz(3.0, 2.0), 0.2)

	b.Run("by the method naming the kind", func(b *testing.B) {
		for b.Loop() {
			sinkBool = Contains(box, circle)
		}
	})
	b.Run("by supports", func(b *testing.B) {
		for b.Loop() {
			sinkBool = Contains(box, ellipse)
		}
	})
}

func TestIntersects(t *testing.T) {
	t.Run("a long flat ellipse resting on a rectangle touches it from either side", func(t *testing.T) {
		ellipse := Ell(Pt(99.9979746639703, -41.0), Sz(402.0, 1.0), -math.Pi)
		rectangle := Rect(Pt(133.9998212774638, 0.0), Sz(67.0, 80.0), 0)

		assert.True(t, Intersects[float64](ellipse, rectangle))
		assert.True(t, Intersects[float64](rectangle, ellipse))
	})
	t.Run("a circle is tested against any shape by its radius", func(t *testing.T) {
		shape := foreignShape[float64]{Rect(Pt(0.0, 0.0), Sz(2.0, 2.0), 0)}

		assert.True(t, Intersects[float64](shape, Circ(Pt(2.0, 0.0), 1.0)))
		assert.True(t, Intersects[float64](Circ(Pt(2.0, 0.0), 1.0), shape))
		assert.False(t, Intersects[float64](Circ(Pt(2.5, 0.0), 1.0), shape))
	})
	t.Run("a shape of another package is tested by its supports though it has the named methods", func(t *testing.T) {
		box := impostorShape[float64]{BoxFromMinMax(Pt(0.0, 0.0), Pt(2.0, 2.0))}

		assert.False(t, Intersects[float64](box, Circ(Pt(9.0, 9.0), 1.0)))
		assert.False(t, Intersects[float64](Circ(Pt(9.0, 9.0), 1.0), box))
	})
	t.Run("convex shapes known by their support answer as the named methods do", func(t *testing.T) {
		for _, a := range convexFixtures() {
			for _, b := range convexFixtures() {
				message := fmt.Sprintf("%v → %v: ", a, b)

				assert.Equal(t, Intersects[float64](foreignShape[float64]{a}, foreignShape[float64]{b}), Intersects[float64](a, b), message)
				assert.Equal(t, Intersects[float64](foreignShape[float64]{a}, b), Intersects[float64](a, b), message)
			}
		}
	})
	t.Run("a convex shape of another package meets every shape as its kind does, in either order", func(t *testing.T) {
		for _, a := range shapeFixtures() {
			for _, b := range convexFixtures() {
				message := fmt.Sprintf("%v → %v: ", a, b)

				assert.Equal(t, Intersects[float64](a, foreignShape[float64]{b}), Intersects[float64](a, b), message)
				assert.Equal(t, Intersects[float64](foreignShape[float64]{b}, a), Intersects[float64](b, a), message)
			}
		}
		assert.False(t, Intersects[float64](Polygon[float64]{}, foreignShape[float64]{Circ(Pt(0.0, 0.0), 1.0)}))
	})
	t.Run("an ellipse touching a shape intersects it, and not a tolerance apart", func(t *testing.T) {
		ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)

		assert.True(t, Intersects[float64](ellipse, Ell(Pt(6.0, 0.0), Sz(2.0, 3.0), 0)))
		assert.False(t, Intersects[float64](ellipse, Ell(Pt(6.0+1e-4, 0.0), Sz(2.0, 3.0), 0)))
		assert.True(t, Intersects[float64](ellipse, BoxFromMinMax(Pt(4.0, -1.0), Pt(6.0, 1.0))))
		assert.False(t, Intersects[float64](ellipse, BoxFromMinMax(Pt(4.0+1e-4, -1.0), Pt(6.0, 1.0))))
		assert.True(t, Intersects[float64](ellipse, Seg(Pt(-5.0, 2.0), Pt(5.0, 2.0))))
		assert.True(t, Intersects[float64](ellipse, Circ(Pt(0.0, 3.0), 1.0)))
		assert.False(t, Intersects[float64](ellipse, Circ(Pt(0.0, 3.0+1e-4), 1.0)))
	})
	t.Run("a segment and an ellipse are decided by Segment.IntersectsEllipse, either way round", func(t *testing.T) {
		for _, e := range ellipseFixtures {
			for _, s := range ellipseCasts() {
				message := fmt.Sprintf("%v → %v: ", s, e)

				assert.Equal(t, Intersects[float64](s, e), s.IntersectsEllipse(e), message)
				assert.Equal(t, Intersects[float64](e, s), s.IntersectsEllipse(e), message)
			}
		}
	})
	t.Run("an int ellipse touches an outline on the lattice", func(t *testing.T) {
		ellipse := Ell(Pt(0, 0), Sz(4, 2), 0)

		assert.True(t, Intersects[int](ellipse, BoxFromMinMax(Pt(4, -1), Pt(6, 1))))
		assert.False(t, Intersects[int](ellipse, BoxFromMinMax(Pt(5, -1), Pt(6, 1))))
		assert.True(t, Intersects[int](ellipse, Ell(Pt(1, 1), Sz(1, 1), 0)))
	})
	t.Run("an int turned ellipse is met alike from either side", func(t *testing.T) {
		assert.True(t, Intersects[int](Ell(Pt(7, 1), Sz(5, 5), Pi/2), BoxFromMinMax(Pt(11, 4), Pt(12, 8))))
		assert.True(t, Intersects[int](BoxFromMinMax(Pt(11, 4), Pt(12, 8)), Ell(Pt(7, 1), Sz(5, 5), Pi/2)))

		for x := -3; x <= 3; x++ {
			for _, angle := range []float64{Pi / 2, Pi, 0.7} {
				ellipse := Ell(Pt(x, 1), Sz(5, 3), angle)
				for _, b := range boxFixtures {
					box := b.Int()

					assert.Equal(t, Intersects[int](ellipse, box), Intersects[int](box, ellipse), fmt.Sprintf("%s → %s: ", ellipse, box))
				}
			}
		}
	})
	t.Run("an ellipse lies between the polygon within it and the polygon about it", func(t *testing.T) {
		shapes := append(shapeFixtures(), Polygon[float64]{}, RegularPolygon[float64]{})

		for _, ellipse := range ellipseFixtures {
			inner := ellipse.RegularPolygon(64, OrientationPointyTop)
			outer := ellipse.Scale(1/math.Cos(Pi/64)).RegularPolygon(64, OrientationPointyTop)

			for _, other := range shapes {
				message := fmt.Sprintf("%v → %v: ", ellipse, other)
				intersects := Intersects[float64](ellipse, other)

				assert.Equal(t, Intersects[float64](other, ellipse), intersects, message)
				if !ellipse.Radius.IsPositive() {
					continue
				}

				assert.True(t, !Intersects[float64](inner, other) || intersects, message+"within: ")
				assert.True(t, !intersects || Intersects[float64](outer, other), message+"about: ")
			}
		}
	})
	t.Run("a notch of a polygon is not filled in", func(t *testing.T) {
		polygon := Pol([]Point[float64]{Pt(0.0, 0.0), Pt(6.0, 0.0), Pt(6.0, 6.0), Pt(4.0, 6.0), Pt(4.0, 2.0), Pt(2.0, 2.0), Pt(2.0, 6.0), Pt(0.0, 6.0)})

		assert.False(t, Intersects[float64](polygon, Ell(Pt(3.0, 5.0), Sz(0.5, 1.0), 0)))
		assert.True(t, Intersects[float64](polygon, Ell(Pt(3.0, 5.0), Sz(1.5, 1.0), 0)))
		assert.True(t, Intersects[float64](Ell(Pt(1.0, 1.0), Sz(0.5, 0.25), 1.0), polygon))
		assert.True(t, Intersects[float64](Ell(Pt(3.0, 3.0), Sz(10.0, 10.0), 0), polygon))
	})
	t.Run("an int shape within a polygon that is not convex is met, though its point nearest a vertex rounds outside", func(t *testing.T) {
		polygon := Pol([]Point[int]{Pt(-8, -7), Pt(-20, 9), Pt(6, 0), Pt(5, 16), Pt(19, 18), Pt(-16, 20), Pt(-9, 10)})
		ellipse := Ell(Pt(-1, 6), Sz(4, 3), 0.19)

		assert.True(t, Intersects[int](polygon, ellipse))
		assert.True(t, Intersects[int](ellipse, polygon))
		assert.Equal(t, Distance[int](polygon, ellipse), 0.0)
	})
	t.Run("an int shape meets a polygon that is not convex as its float64 copy does", func(t *testing.T) {
		polygon := Pol([]Point[int]{Pt(-8, -7), Pt(-20, 9), Pt(6, 0), Pt(5, 16), Pt(19, 18), Pt(-16, 20), Pt(-9, 10)})

		for x := -20; x <= 20; x++ {
			for y := -8; y <= 20; y++ {
				for _, angle := range []float64{0, 0.19, 2.27, 5.2} {
					for _, size := range []Size[int]{Sz(1, 0), Sz(1, 2), Sz(4, 3)} {
						ellipse := Ell(Pt(x, y), size, angle)
						message := fmt.Sprintf("%v → %v: ", polygon, ellipse)

						assert.Equal(t, Intersects[int](polygon, ellipse), Intersects[float64](polygon.Float(), ellipse.Float()), message)
						assert.Equal(t, Intersects[int](polygon, foreignShape[int]{ellipse}), Intersects[int](polygon, ellipse), message+"foreign: ")
					}
				}
			}
		}
	})
	t.Run("the notch of a sector past half a turn is not filled in", func(t *testing.T) {
		sector := notchedSector()

		assert.False(t, Intersects[float64](sector, Ell(Pt(3.0, 0.0), Sz(1.0, 0.5), 0)))
		assert.False(t, Intersects[float64](Ell(Pt(3.0, 0.0), Sz(1.0, 0.5), 0), sector))
		assert.True(t, Intersects[float64](sector, Ell(Pt(3.0, 0.0), Sz(6.0, 6.0), 0)))
		assert.True(t, Intersects[float64](Ell(Pt(-3.0, 0.0), Sz(1.0, 0.5), 0), sector))
	})
	t.Run("a sector is met exactly where one of its two halves is", func(t *testing.T) {
		for _, sector := range sectorFixtures() {
			first := Sect(sector.Center, sector.Radius, sector.Angle, sector.Sweep/2)
			second := Sect(sector.Center, sector.Radius, sector.Angle+sector.Sweep/2, sector.Sweep/2)

			for _, shape := range shapeFixtures() {
				halves := Intersects[float64](first, shape) || Intersects[float64](second, shape)

				assert.Equal(t, Intersects[float64](sector, shape), halves, fmt.Sprintf("%v → %v: ", sector, shape))
			}
		}
	})
	t.Run("an empty polygon intersects no ellipse", func(t *testing.T) {
		ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)

		assert.False(t, Intersects[float64](ellipse, Polygon[float64]{}))
		assert.False(t, Intersects[float64](RegularPolygon[float64]{}, ellipse))
	})
	t.Run("a NaN coordinate intersects nothing", func(t *testing.T) {
		ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)

		assert.False(t, Intersects[float64](ellipse, Ell(Pt(math.NaN(), 0.0), Sz(4.0, 2.0), 0)))
		assert.False(t, Intersects[float64](ellipse, Seg(Pt(math.NaN(), 0.0), Pt(1.0, 1.0))))
	})
	t.Run("far from the origin float32 shapes answer alike from either side", func(t *testing.T) {
		for _, offset := range farOffsets {
			far := farShapes(offset)

			for _, a := range far {
				for _, b := range far {
					assert.Equal(t, Intersects(a, b), Intersects(b, a), fmt.Sprintf("%v → %v: ", a, b))
				}
			}
		}
	})
	t.Run("int shapes far from the origin answer as they do near it", func(t *testing.T) {
		far := Vec(1<<25, -(1 << 25))
		ellipse := Ell(Pt(0, 0), Sz(4, 2), 0).Translate(far)

		assert.True(t, Intersects[int](ellipse, BoxFromMinMax(Pt(4, -1), Pt(6, 1)).Translate(far)))
		assert.False(t, Intersects[int](ellipse, BoxFromMinMax(Pt(5, -1), Pt(6, 1)).Translate(far)))
	})
	t.Run("allocates nothing for shapes held as Shape", func(t *testing.T) {
		var rectangle, other, ellipse Shape[float64] = Rect(Pt(0.0, 0.0), Sz(4.0, 2.0), 0).Rotate(0.3), Rect(Pt(1.0, 0.0), Sz(3.0, 2.0), 0), Ell(Pt(3.0, 0.0), Sz(2.0, 1.0), 0.2)

		assert.Allocates(t, func() {
			sinkBool = Intersects(rectangle, other)
		}, 0)
		assert.Allocates(t, func() {
			sinkBool = Intersects(rectangle, ellipse)
		}, 0)
	})
	t.Run("allocates nothing for shapes given as values", func(t *testing.T) {
		polygon, sector, ellipse := Pol(cornerVertices()), Sect(Pt(0.0, 0.0), 3.0, 0, 5), Ell(Pt(9.0, 0.0), Sz(2.0, 1.0), 0.2)

		assert.Allocates(t, func() {
			sinkBool = Intersects(polygon, ellipse)
		}, 0)
		assert.Allocates(t, func() {
			sinkBool = Intersects(ellipse, sector)
		}, 0)
	})
}

func BenchmarkIntersects(b *testing.B) {
	var rectangle, other, ellipse Shape[float64] = Rect(Pt(0.0, 0.0), Sz(4.0, 2.0), 0).Rotate(0.3), Rect(Pt(1.0, 0.0), Sz(3.0, 2.0), 0), Ell(Pt(3.0, 0.0), Sz(2.0, 1.0), 0.2)

	b.Run("by the method naming the kind", func(b *testing.B) {
		for b.Loop() {
			sinkBool = Intersects(rectangle, other)
		}
	})
	b.Run("by supports", func(b *testing.B) {
		for b.Loop() {
			sinkBool = Intersects(rectangle, ellipse)
		}
	})
}

func TestCollide(t *testing.T) {
	ground := BoxFromMinMax(Pt(-10.0, 1.5), Pt(10.0, 5.0))

	t.Run("flat sides meet at the two ends of the stretch they share", func(t *testing.T) {
		contact, ok := Collide[float64](BoxFromMinMax(Pt(0.0, 0.0), Pt(4.0, 2.0)), ground)

		assert.True(t, ok)
		geomtest.AssertVector(t, contact.Normal, Vec(0.0, -1.0))
		geomtest.AssertNumber(t, contact.Depth, 0.5)
		assertContactPoints(t, contact, Pt(0.0, 1.5), Pt(4.0, 1.5))
	})
	t.Run("a side a little tilted still meets at two points", func(t *testing.T) {
		contact, ok := Collide[float64](Rect(Pt(2.0, 1.0), Sz(4.0, 2.0), 0).Rotate(2e-4), ground)

		assert.True(t, ok)
		assert.Equal(t, contact.Points.Count, 2)
	})
	t.Run("a corner meets at one point", func(t *testing.T) {
		contact, ok := Collide[float64](Rect(Pt(2.0, 0.5), Sz(2.0, 2.0), 0).Rotate(Pi/4), ground)

		assert.True(t, ok)
		geomtest.AssertVector(t, contact.Normal, Vec(0.0, -1.0))
		geomtest.AssertNumber(t, contact.Depth, math.Sqrt2-1)
		assertContactPoints(t, contact, Pt(2.0, 1.5))
	})
	t.Run("a round side meets at one point", func(t *testing.T) {
		contact, ok := Collide[float64](Circ(Pt(2.0, 1.0), 1.0), ground)

		assert.True(t, ok)
		assert.True(t, contact.Normal.Subtract(Vec(0.0, -1.0)).LessOrEqual(1e-3), fmt.Sprint(contact))
		assert.True(t, EqualDelta(contact.Depth, 0.5, 1e-5), fmt.Sprint(contact))
		assert.Equal(t, contact.Points.Count, 1)
		assert.Less(t, contact.Points.Items[0].DistanceTo(Pt(2.0, 1.5)), 1e-2, fmt.Sprint(contact))
	})
	t.Run("shapes that only touch have a normal and no depth", func(t *testing.T) {
		contact, ok := Collide[float64](BoxFromMinMax(Pt(0.0, 0.0), Pt(4.0, 1.5)), ground)

		assert.True(t, ok)
		geomtest.AssertVector(t, contact.Normal, Vec(0.0, -1.0))
		geomtest.AssertNumber(t, contact.Depth, 0.0)
		assertContactPoints(t, contact, Pt(0.0, 1.5), Pt(4.0, 1.5))
	})
	t.Run("int rounds the points", func(t *testing.T) {
		contact, ok := Collide[int](BoxFromMinMax(Pt(0, 0), Pt(4, 2)), BoxFromMinMax(Pt(-10, 1), Pt(10, 5)))

		assert.True(t, ok)
		geomtest.AssertVector(t, contact.Normal, Vec(0.0, -1.0))
		geomtest.AssertNumber(t, contact.Depth, 1.0)
		assertContactPoints(t, contact, Pt(0, 1), Pt(4, 1))
	})
	t.Run("two points have no normal", func(t *testing.T) {
		contact, ok := Collide[float64](Circ(Pt(1.0, 1.0), 0.0), Circ(Pt(1.0, 1.0), 0.0))

		assert.True(t, ok)
		assert.True(t, contact.Normal.IsZero())
		assertContactPoints(t, contact, Pt(1.0, 1.0))
	})
	t.Run("shapes apart have none", func(t *testing.T) {
		contact, ok := Collide[float64](Circ(Pt(0.0, 0.0), 1.0), Circ(Pt(3.0, 0.0), 1.0))

		assert.False(t, ok)
		assert.Equal(t, contact, Contact[float64]{})
	})
	t.Run("the flat side of a capsule lies against an edge at two points, its round end at one", func(t *testing.T) {
		box := BoxFromMinMax(Pt(0.0, 1.5), Pt(10.0, 5.0))

		contact, ok := Collide[float64](Cap(Pt(0.0, 0.0), Pt(10.0, 0.0), 2.0), box)
		assert.True(t, ok)
		geomtest.AssertVector(t, contact.Normal, Vec(0.0, -1.0))
		geomtest.AssertNumber(t, contact.Depth, 0.5)
		assertContactPoints(t, contact, Pt(0.0, 1.5), Pt(10.0, 1.5))

		contact, ok = Collide[float64](Cap(Pt(5.0, -8.0), Pt(5.0, 0.0), 2.0), box)
		assert.True(t, ok)
		geomtest.AssertVector(t, contact.Normal, Vec(0.0, -1.0))
		geomtest.AssertNumber(t, contact.Depth, 0.5)
		assertContactPoints(t, contact, Pt(5.0, 1.5))
	})
	t.Run("the normal is a unit vector and the points lie on the second shape", func(t *testing.T) {
		for _, a := range convexFixtures() {
			for _, b := range convexFixtures() {
				message := fmt.Sprintf("%v → %v: ", a, b)

				contact, ok := Collide(a, b)

				assert.Equal(t, ok, Intersects[float64](a, b), message)
				if !ok {
					continue
				}

				assert.True(t, contact.Normal.IsNormalized() || contact.Normal.IsZero(), message)
				assert.GreaterOrEqual(t, contact.Points.Count, 1, message)
				for point := range contact.Points.All() {
					assert.True(t, b.Contains(point), message+point.String())
					assert.LessOrEqual(t, a.DistanceTo(point), contact.Depth+1e-3, message+point.String())
				}
			}
		}
	})
	t.Run("given the other way round the normal is the opposite, or the same where both ways out are as short", func(t *testing.T) {
		for _, a := range convexFixtures() {
			for _, b := range convexFixtures() {
				contact, _ := Collide(a, b)
				reverse, _ := Collide(b, a)
				message := fmt.Sprintf("%v → %v: %v, %v", a, b, contact.Normal, reverse.Normal)

				geomtest.AssertNumber(t, contact.Depth, reverse.Depth, message)
				assert.Contains(t, []Vector[float64]{reverse.Normal.Negate(), reverse.Normal}, contact.Normal, message)
			}
		}
	})
	t.Run("a polygon that is not convex parts the same way given the other way round, an edge crossed in its very middle included", func(t *testing.T) {
		assertCollideReversed(t, Seg(Pt(3, 0), Pt(-1, 0)), Pol([]Point[int]{Pt(1, -1), Pt(1, 0), Pt(2, 1), Pt(0, 1)}))
		assertCollideReversed(t, Seg(Pt(-1, -2), Pt(1, 0)), Pol([]Point[int]{Pt(0, 0), Pt(0, -2), Pt(2, 1), Pt(-1, 2)}))
		assertCollideReversed(t, Pol([]Point[float64]{Pt(10.0, 0.0), Pt(5.0, 6.0), Pt(4.0, 5.0), Pt(6.0, 8.0), Pt(8.0, 5.0), Pt(6.0, 5.0)}), Pol([]Point[float64]{Pt(1.0, 3.0), Pt(8.0, 3.0), Pt(9.0, 8.0), Pt(1.0, 8.0)}))

		for _, polygon := range []Polygon[float64]{Pol(cornerVertices()), Pol(reverse(cornerVertices()))} {
			for _, shape := range convexFixtures() {
				if !Contains(polygon, shape) {
					assertCollideReversed(t, polygon, shape)
				}
			}
		}
	})
	t.Run("boxes overlapping alike on both axes part along X whichever is given first", func(t *testing.T) {
		a, b := BoxFromMinMax(Pt(0.0, 0.0), Pt(2.0, 2.0)), BoxFromMinMax(Pt(1.0, 1.0), Pt(3.0, 3.0))

		contact, _ := Collide[float64](a, b)
		reverse, _ := Collide[float64](b, a)

		geomtest.AssertVector(t, contact.Normal, Vec(-1.0, 0.0))
		geomtest.AssertVector(t, reverse.Normal, Vec(1.0, 0.0))
	})
	t.Run("a shape in an inside corner of a polygon parts from the deeper wall, then from the other", func(t *testing.T) {
		for _, polygon := range []Polygon[float64]{Pol(cornerVertices()), Pol(reverse(cornerVertices()))} {
			box := BoxFromMinMax(Pt(1.5, 1.8), Pt(4.0, 4.0))

			contact, ok := Collide[float64](box, polygon)

			assert.True(t, ok)
			geomtest.AssertVector(t, contact.Normal, Vec(1.0, 0.0))
			geomtest.AssertNumber(t, contact.Depth, 0.5)
			assertContactPoints(t, contact, Pt(2.0, 2.0), Pt(2.0, 4.0))

			contact, ok = Collide[float64](box.Translate(contact.Separation()), polygon)

			assert.True(t, ok)
			geomtest.AssertVector(t, contact.Normal, Vec(0.0, 1.0))
			geomtest.AssertNumber(t, contact.Depth, 0.2)
		}
	})
	t.Run("a shape in the notch of a sector past half a turn parts from the radius it crosses", func(t *testing.T) {
		sector, box := notchedSector(), BoxFromMinMax(Pt(2.0, 1.5), Pt(3.0, 2.5))

		contact, ok := Collide[float64](sector, box)

		assert.True(t, ok)
		geomtest.AssertVector(t, contact.Normal, Vec(-math.Sqrt2/2, math.Sqrt2/2))
		assert.True(t, EqualDelta(contact.Depth, 0.5/math.Sqrt2, 1e-5), fmt.Sprint(contact))

		contact, ok = Collide[float64](box, sector)

		assert.True(t, ok)
		geomtest.AssertVector(t, contact.Normal, Vec(math.Sqrt2/2, -math.Sqrt2/2))
		assert.True(t, EqualDelta(contact.Depth, 0.5/math.Sqrt2, 1e-5), fmt.Sprint(contact))
	})
	t.Run("a shape at a corner of a polygon that is not convex meets the corner", func(t *testing.T) {
		contact, ok := Collide[float64](Circ(Pt(6.5, 2.5), 1.0), Pol(cornerVertices()))

		assert.True(t, ok)
		assert.True(t, contact.Normal.Subtract(Vec(1.0, 1.0).Normalize()).LessOrEqual(1e-2), fmt.Sprint(contact))
		assert.True(t, EqualDelta(contact.Depth, 1-math.Sqrt2/2, 1e-5), fmt.Sprint(contact))
		assertContactPoints(t, contact, Pt(6.0, 2.0))
	})
	t.Run("a shape reaching through a thin part of a polygon leaves by the side it is mostly on", func(t *testing.T) {
		contact, ok := Collide[float64](BoxFromMinMax(Pt(3.0, -0.5), Pt(4.0, 5.0)), Pol(cornerVertices()))

		assert.True(t, ok)
		geomtest.AssertVector(t, contact.Normal, Vec(0.0, 1.0))
		geomtest.AssertNumber(t, contact.Depth, 2.5)
	})
	t.Run("a shape mostly within a polygon leaves by the edge it crosses", func(t *testing.T) {
		contact, ok := Collide[float64](BoxFromMinMax(Pt(3.0, 0.5), Pt(4.0, 2.5)), Pol(cornerVertices()))

		assert.True(t, ok)
		geomtest.AssertVector(t, contact.Normal, Vec(0.0, 1.0))
		geomtest.AssertNumber(t, contact.Depth, 1.5)
		assertContactPoints(t, contact, Pt(3.0, 2.0), Pt(4.0, 2.0))
	})
	t.Run("a shape wholly within a polygon that is not convex parts from its hull", func(t *testing.T) {
		contact, ok := Collide[float64](BoxFromMinMax(Pt(0.5, 0.5), Pt(1.5, 1.5)), Pol(cornerVertices()))

		assert.True(t, ok)
		geomtest.AssertVector(t, contact.Normal, Vec(-1.0, 0.0))
		geomtest.AssertNumber(t, contact.Depth, 1.5)
	})
	t.Run("two polygons that are not convex meet edge by edge, whichever is given first", func(t *testing.T) {
		a := Pol(cornerVertices())
		b := Pol([]Point[float64]{Pt(3.0, 1.0), Pt(9.0, 1.0), Pt(9.0, 7.0), Pt(3.0, 7.0), Pt(3.0, 5.0), Pt(7.0, 5.0), Pt(7.0, 3.0), Pt(3.0, 3.0)})

		contact, ok := Collide[float64](a, b)

		assert.True(t, ok)
		geomtest.AssertVector(t, contact.Normal, Vec(0.0, -1.0))
		geomtest.AssertNumber(t, contact.Depth, 1.0)
		assertContactPoints(t, contact, Pt(3.0, 1.0), Pt(6.0, 1.0))

		contact, ok = Collide[float64](b, a)

		assert.True(t, ok)
		geomtest.AssertVector(t, contact.Normal, Vec(0.0, 1.0))
		geomtest.AssertNumber(t, contact.Depth, 1.0)
		assertContactPoints(t, contact, Pt(3.0, 2.0), Pt(6.0, 2.0))
	})
	t.Run("a polygon that is not convex meets every shape at points of the second, alike the other way round", func(t *testing.T) {
		for _, a := range shapeFixtures() {
			for _, b := range shapeFixtures() {
				contact, ok := Collide(a, b)
				reverse, _ := Collide(b, a)
				message := fmt.Sprintf("%v → %v: %v, %v", a, b, contact, reverse)

				assert.Equal(t, ok, Intersects[float64](a, b), message)
				if !ok {
					continue
				}

				geomtest.AssertNumber(t, contact.Depth, reverse.Depth, message)
				assert.Contains(t, []Vector[float64]{reverse.Normal.Negate(), reverse.Normal}, contact.Normal, message)
				assert.True(t, contact.Normal.IsNormalized() || contact.Normal.IsZero(), message)
				assert.GreaterOrEqual(t, contact.Points.Count, 1, message)
				for point := range contact.Points.All() {
					assert.True(t, b.Contains(point), message+point.String())
				}
			}
		}
	})
	t.Run("a convex shape of another package second meets every shape where its kind does", func(t *testing.T) {
		for _, a := range shapeFixtures() {
			for _, b := range convexFixtures() {
				_, ok := Collide[float64](a, foreignShape[float64]{b})
				_, expected := Collide[float64](a, b)

				assert.Equal(t, ok, expected, fmt.Sprintf("%v → %v: ", a, b))
			}
		}
	})
	t.Run("int meets a polygon that is not convex at its edge", func(t *testing.T) {
		contact, ok := Collide[int](BoxFromMinMax(Pt(1, 1), Pt(4, 5)), Pol(cornerVertices()).Int())

		assert.True(t, ok)
		geomtest.AssertVector(t, contact.Normal, Vec(0.0, 1.0))
		geomtest.AssertNumber(t, contact.Depth, 1.0)
		assertContactPoints(t, contact, Pt(2, 2), Pt(4, 2))
	})
	t.Run("far from the origin float32 shapes meet where they intersect, at points of the second", func(t *testing.T) {
		for _, offset := range farOffsets {
			far := farShapes(offset)

			for _, a := range far {
				for _, b := range far {
					message := fmt.Sprintf("%v → %v: ", a, b)

					contact, ok := Collide(a, b)
					assert.Equal(t, ok, Intersects(a, b), message)
					assert.True(t, !ok || contact.Depth >= 0, message)
					for point := range contact.Points.All() {
						assert.Less(t, b.DistanceTo(point), 0.5, message+point.String())
					}
				}
			}
		}
	})
	t.Run("int shapes far from the origin meet as they do near it", func(t *testing.T) {
		far := Vec(1<<25, -(1 << 25))

		contact, ok := Collide[int](BoxFromMinMax(Pt(0, 0), Pt(4, 2)).Translate(far), BoxFromMinMax(Pt(-10, 1), Pt(10, 5)).Translate(far))

		assert.True(t, ok)
		geomtest.AssertVector(t, contact.Normal, Vec(0.0, -1.0))
		geomtest.AssertNumber(t, contact.Depth, 1.0)
		assertContactPoints(t, contact, Pt(0, 1).Add(far), Pt(4, 1).Add(far))
	})
	t.Run("allocates nothing for shapes held as Shape", func(t *testing.T) {
		var rectangle, ellipse Shape[float64] = Rect(Pt(0.0, 0.0), Sz(4.0, 2.0), 0).Rotate(0.3), Ell(Pt(3.0, 0.0), Sz(2.0, 1.0), 0.2)

		assert.Allocates(t, func() {
			_, sinkBool = Collide(rectangle, ellipse)
		}, 0)
	})
	t.Run("allocates nothing for shapes given as values", func(t *testing.T) {
		polygon, sector, ellipse := Pol(cornerVertices()), Sect(Pt(0.0, 0.0), 3.0, 0, 5), Ell(Pt(1.0, 1.0), Sz(2.0, 1.0), 0.2)

		assert.Allocates(t, func() {
			_, sinkBool = Collide(polygon, ellipse)
		}, 0)
		assert.Allocates(t, func() {
			_, sinkBool = Collide(ellipse, sector)
		}, 0)
	})
}

func BenchmarkCollide(b *testing.B) {
	var rectangle, other, ellipse Shape[float64] = Rect(Pt(0.0, 0.0), Sz(4.0, 2.0), 0).Rotate(0.3), Rect(Pt(1.0, 0.0), Sz(3.0, 2.0), 0), Ell(Pt(3.0, 0.0), Sz(2.0, 1.0), 0.2)

	b.Run("two outlines", func(b *testing.B) {
		for b.Loop() {
			_, sinkBool = Collide(rectangle, other)
		}
	})
	b.Run("a round shape", func(b *testing.B) {
		for b.Loop() {
			_, sinkBool = Collide(rectangle, ellipse)
		}
	})
	b.Run("a pair met in closed form", func(b *testing.B) {
		var circle, box Shape[float64] = Circ(Pt(0.0, 0.0), 3.0), BoxFromMinMax(Pt(2.0, -1.0), Pt(6.0, 2.0))

		for b.Loop() {
			_, sinkBool = Collide(circle, box)
		}
	})
	b.Run("the method of a pair met in closed form", func(b *testing.B) {
		circle, box := Circ(Pt(0.0, 0.0), 3.0), BoxFromMinMax(Pt(2.0, -1.0), Pt(6.0, 2.0))

		for b.Loop() {
			_, sinkBool = circle.CollideBox(box)
		}
	})
	b.Run("the method of a pair met on the supports", func(b *testing.B) {
		capsule, box := Cap(Pt(0.0, 0.0), Pt(4.0, 0.0), 1.0), BoxFromMinMax(Pt(2.0, -1.0), Pt(6.0, 2.0))

		for b.Loop() {
			_, sinkBool = capsule.CollideBox(box)
		}
	})
	b.Run("a polygon that is not convex", func(b *testing.B) {
		var box, polygon Shape[float64] = BoxFromMinMax(Pt(1.5, 1.8), Pt(4.0, 4.0)), Pol(cornerVertices())

		for b.Loop() {
			_, sinkBool = Collide(box, polygon)
		}
	})
}

func FuzzCollide(f *testing.F) {
	f.Add(0.0, 0.0, 4.0, 2.0, 0.3, 3.0, 0.0, 2.0, 1.0, 0.2)
	f.Add(0.0, 0.0, 4.0, 2.0, 0.0, 6.0, 0.0, 2.0, 3.0, 0.0)
	f.Add(0.0, 0.0, 1.0, 1.0, 0.0, 0.0, 0.0, 1.0, 1.0, 0.0)
	f.Add(1.0, 2.0, 0.0, 3.0, 1.0, 1.5, 2.0, 2.0, 0.0, 2.0)

	f.Fuzz(func(t *testing.T, x1, y1, w1, h1, angle1, x2, y2, w2, h2, angle2 float64) {
		for _, v := range []float64{x1, y1, w1, h1, angle1, x2, y2, w2, h2, angle2} {
			if math.IsNaN(v) || math.Abs(v) > 1e3 {
				t.Skip()
			}
		}

		var a, b Shape[float64] = Ell(Pt(x1, y1), Sz(w1, h1), angle1), Rect(Pt(x2, y2), Sz(w2, h2), 0).Rotate(angle2)
		message := fmt.Sprintf("%v → %v: ", a, b)

		intersects := Intersects(a, b)
		contact, ok := Collide(a, b)

		assert.Equal(t, Intersects(b, a), intersects, message)
		assert.Equal(t, ok, intersects, message)
		assert.Equal(t, Distance(a, b) == 0, intersects, message)
		assert.GreaterOrEqual(t, contact.Depth, 0, message)
		assert.LessOrEqual(t, contact.Points.Count, 2, message)
		assert.True(t, !ok || contact.Points.Count >= 1, message)

		circle, rectangle := Circ(Pt(x1, y1), w1), Rect(Pt(x2, y2), Sz(w2, h2), angle2)
		box, capsule := BoxFromMinMax(Pt(x2, y2), Pt(x2+w2, y2+h2)), Cap(Pt(x2, y2), Pt(x2+w2, y2+h2), h1)
		assertCollideExact(t, circle, rectangle)
		assertCollideExact(t, rectangle, circle)
		assertCollideExact(t, circle, box)
		assertCollideExact(t, circle, capsule)
		assertCollideExact(t, capsule.Segment, circle)
		assertCollideExact(t, BoxFromMinMax(Pt(x1, y1), Pt(x1+w1, y1+h1)), box)

		typed, typedOk := capsule.CollideRectangle(rectangle)
		expected, expectedOk := Collide[float64](capsule, rectangle)
		assert.Equal(t, typedOk, expectedOk, message)
		assert.True(t, typed.Equal(expected), message+typed.String())
		assert.True(t, !typedOk || typed.Normal.IsNormalized() || typed.Normal.IsZero(), message+typed.String())
	})
}

func TestSweep(t *testing.T) {
	t.Run("a box stops at the side of a box", func(t *testing.T) {
		hit, ok := Sweep[float64](BoxFromMinMax(Pt(0.0, 0.0), Pt(1.0, 1.0)), Vec(10.0, 0.0), BoxFromMinMax(Pt(5.0, -1.0), Pt(6.0, 3.0)))

		assert.True(t, ok)
		geomtest.AssertNumber(t, hit.Fraction, 0.4)
		geomtest.AssertVector(t, hit.Normal, Vec(-1.0, 0.0))
		geomtest.AssertNumber(t, hit.Point.X, 5.0)
	})
	t.Run("a circle stops against a circle", func(t *testing.T) {
		hit, ok := Sweep[float64](Circ(Pt(0.0, 0.0), 1.0), Vec(10.0, 0.0), Circ(Pt(5.0, 1.0), 1.0))

		assert.True(t, ok)
		geomtest.AssertHit(t, hit, Hit[float64]{Pt(5-math.Sqrt(3)/2, 0.5), Vec(-math.Sqrt(3)/2, -0.5), (5 - math.Sqrt(3)) / 10})
	})
	t.Run("a circle stops at the touch of a capsule, a segment and the corner of a turned rectangle", func(t *testing.T) {
		circle, motion := Circ(Pt(0.0, 0.0), 1.0), Vec(10.0, 0.0)

		hit, ok := Sweep[float64](circle, motion, Cap(Pt(5.0, -2.0), Pt(5.0, 2.0), 0.5))

		assert.True(t, ok)
		geomtest.AssertHit(t, hit, Hit[float64]{Pt(4.5, 0.0), Vec(-1.0, 0.0), 0.35})

		hit, ok = Sweep[float64](circle, motion, Seg(Pt(5.0, -2.0), Pt(5.0, 2.0)))

		assert.True(t, ok)
		geomtest.AssertHit(t, hit, Hit[float64]{Pt(5.0, 0.0), Vec(-1.0, 0.0), 0.4})

		hit, ok = Sweep[float64](circle, motion, Rect(Pt(6.0, 0.0), Sz(2.0, 2.0), Pi/4))

		assert.True(t, ok)
		geomtest.AssertHit(t, hit, Hit[float64]{Pt(6-math.Sqrt2, 0.0), Vec(-1.0, 0.0), (5 - math.Sqrt2) / 10})
	})
	t.Run("a shape swept onto a circle touches the point of the circle facing it", func(t *testing.T) {
		hit, ok := Sweep[float64](Seg(Pt(5.0, -2.0), Pt(5.0, 2.0)), Vec(-10.0, 0.0), Circ(Pt(0.0, 0.0), 1.0))

		assert.True(t, ok)
		geomtest.AssertHit(t, hit, Hit[float64]{Pt(1.0, 0.0), Vec(1.0, 0.0), 0.4})

		hit, ok = Sweep[float64](BoxFromMinMax(Pt(2.0, 2.0), Pt(3.0, 3.0)), Vec(-10.0, -10.0), Circ(Pt(0.0, 0.0), 1.0))

		assert.True(t, ok)
		geomtest.AssertHit(t, hit, Hit[float64]{Pt(math.Sqrt2/2, math.Sqrt2/2), Vec(math.Sqrt2/2, math.Sqrt2/2), (2 - math.Sqrt2/2) / 10})
	})
	t.Run("a box far from a turned rectangle stops short of it", func(t *testing.T) {
		box, motion := BoxFromMinMax(Pt(0.0, 0.0), Pt(1.0, 10.0)), Vec(1005.0, 0.0)
		rectangle := Rect(Pt(1000.0, 5.0), Sz(1.0, 10.0), 0.000199)

		hit, ok := Sweep[float64](box, motion, rectangle)
		contact, _ := Collide[float64](box.Translate(motion.Multiply(hit.Fraction)), rectangle)

		assert.True(t, ok)
		assert.LessOrEqual(t, contact.Depth, Delta, fmt.Sprint(hit, contact))
	})
	t.Run("a circle grazing a rectangle whole quarter turns from aligned reaches it as the aligned rectangle", func(t *testing.T) {
		tests := []struct {
			circle    Circle[float64]
			motion    Vector[float64]
			turned    Rectangle[float64]
			rectangle Rectangle[float64]
		}{
			{Circ(Pt(-5.0, 0.5), 0.25), Vec(6.0, 0.0), Rect(Pt(-0.25, 0.0), Sz(0.5, 2.75), Pi/2), Rect(Pt(-0.25, 0.0), Sz(2.75, 0.5), 0)},
			{Circ(Pt(-1.0, -12.0), 1.0), Vec(0.0, 24.0), Rect(Pt(-3.0, -1.0), Sz(1.0, 2.0), Pi/2), Rect(Pt(-3.0, -1.0), Sz(2.0, 1.0), 0)},
			{Circ(Pt(-1.0, -6.0), 1.0), Vec(0.0, -6.0), Rect(Pt(-3.0, -3.0), Sz(4.0, 2.0), 3*Pi/2), Rect(Pt(-3.0, -3.0), Sz(2.0, 4.0), 0)},
			{Circ(Pt(1.0, 3.0), 1.0), Vec(0.0, 14.0), Rect(Pt(6.0, -4.0), Sz(8.0, 4.0), Pi), Rect(Pt(6.0, -4.0), Sz(8.0, 4.0), 0)},
			{Circ(Pt(12.0, -2.0), 0.5), Vec(-24.0, 0.0), Rect(Pt(-2.5, -3.5), Sz(2.5, 2.0), 2*Pi), Rect(Pt(-2.5, -3.5), Sz(2.5, 2.0), 0)},
		}

		for _, tt := range tests {
			message := fmt.Sprintf("%v + %s → %v", tt.circle, tt.motion, tt.turned)

			hit, ok := Sweep[float64](tt.circle, tt.motion, tt.turned)
			expected, found := Sweep[float64](tt.circle, tt.motion, tt.rectangle)

			assert.Equal(t, ok, found, message)
			geomtest.AssertHit(t, hit, expected, message)

			hit, ok = Sweep[float64](tt.turned, tt.motion.Negate(), tt.circle)
			expected, found = Sweep[float64](tt.rectangle, tt.motion.Negate(), tt.circle)

			assert.Equal(t, ok, found, message)
			geomtest.AssertHit(t, hit, expected, message)
		}
	})
	t.Run("int rounds the point", func(t *testing.T) {
		hit, ok := Sweep[int](BoxFromMinMax(Pt(0, 0), Pt(1, 1)), Vec(10, 0), BoxFromMinMax(Pt(5, -1), Pt(6, 3)))

		assert.True(t, ok)
		assert.Equal(t, hit.Point.X, 5)
		geomtest.AssertNumber(t, hit.Fraction, 0.4)
	})
	t.Run("a motion that reaches nothing hits nothing", func(t *testing.T) {
		circle, wall := Circ(Pt(0.0, 0.0), 1.0), BoxFromMinMax(Pt(5.0, -1.0), Pt(6.0, 3.0))

		for _, motion := range []Vector[float64]{Vec(3.0, 0.0), Vec(-10.0, 0.0), Vec(0.0, 10.0), Vec(0.0, 0.0), Vec(10.0, 40.0), Vec(7.0, -3.0), Vec(math.NaN(), 0.0)} {
			_, ok := Sweep[float64](circle, motion, wall)

			assert.False(t, ok, motion.String())
		}
	})
	t.Run("a motion ending on the shape hits it at the end", func(t *testing.T) {
		hit, ok := Sweep[float64](Circ(Pt(0.0, 0.0), 1.0), Vec(4.0, 0.0), BoxFromMinMax(Pt(5.0, -1.0), Pt(6.0, 3.0)))

		assert.True(t, ok)
		assert.True(t, EqualDelta(hit.Fraction, 1, 1e-5), fmt.Sprint(hit))
	})
	t.Run("shapes that intersect before the move hit nothing", func(t *testing.T) {
		_, ok := Sweep[float64](Circ(Pt(0.0, 0.0), 1.0), Vec(10.0, 0.0), Circ(Pt(1.5, 0.0), 1.0))

		assert.False(t, ok)
	})
	t.Run("a shape moves into the notch of a polygon and stops at the edge it reaches there", func(t *testing.T) {
		polygon := Pol([]Point[float64]{Pt(0.0, 0.0), Pt(6.0, 0.0), Pt(6.0, 6.0), Pt(4.0, 6.0), Pt(4.0, 2.0), Pt(2.0, 2.0), Pt(2.0, 6.0), Pt(0.0, 6.0)})
		circle := Circ(Pt(3.0, 8.0), 0.5)

		hit, ok := Sweep[float64](circle, Vec(0.0, -10.0), polygon)

		assert.True(t, ok)
		assert.True(t, EqualDelta(hit.Fraction, 0.55, 1e-5), fmt.Sprint(hit))
		geomtest.AssertVector(t, hit.Normal, Vec(0.0, 1.0))

		hit, ok = Sweep[float64](polygon, Vec(0.0, 10.0), circle)

		assert.True(t, ok)
		assert.True(t, EqualDelta(hit.Fraction, 0.55, 1e-5), fmt.Sprint(hit))
		geomtest.AssertVector(t, hit.Normal, Vec(0.0, -1.0))

		_, ok = Sweep[float64](circle, Vec(0.0, -5.0), polygon)

		assert.False(t, ok)
	})
	t.Run("a shape moves into the notch of a sector past half a turn and stops at its radii", func(t *testing.T) {
		sector, box := notchedSector(), BoxFromMinMax(Pt(7.5, -0.25), Pt(8.0, 0.25))

		hit, ok := Sweep[float64](box, Vec(-8.0, 0.0), sector)

		assert.True(t, ok)
		assert.True(t, EqualDelta(hit.Fraction, 7.25/8, 1e-5), fmt.Sprint(hit))

		hit, ok = Sweep[float64](sector, Vec(8.0, 0.0), box)

		assert.True(t, ok)
		assert.True(t, EqualDelta(hit.Fraction, 7.25/8, 1e-5), fmt.Sprint(hit))

		_, ok = Sweep[float64](box, Vec(-4.0, 0.0), sector)

		assert.False(t, ok)
	})
	t.Run("two polygons that are not convex are swept edge against edge", func(t *testing.T) {
		polygon := Pol([]Point[float64]{Pt(0.0, 0.0), Pt(6.0, 0.0), Pt(6.0, 6.0), Pt(4.0, 6.0), Pt(4.0, 2.0), Pt(2.0, 2.0), Pt(2.0, 6.0), Pt(0.0, 6.0)})
		arrow := Pol([]Point[float64]{Pt(3.0, 7.0), Pt(3.5, 9.0), Pt(3.0, 8.5), Pt(2.5, 9.0)})

		hit, ok := Sweep[float64](arrow, Vec(0.0, -10.0), polygon)

		assert.True(t, ok)
		assert.True(t, EqualDelta(hit.Fraction, 0.5, 1e-5), fmt.Sprint(hit))
		geomtest.AssertPoint(t, hit.Point, Pt(3.0, 2.0))
	})
	t.Run("an empty polygon reaches nothing", func(t *testing.T) {
		_, ok := Sweep[float64](Polygon[float64]{}, Vec(10.0, 0.0), Circ(Pt(5.0, 0.0), 1.0))

		assert.False(t, ok)
	})
	t.Run("a point swept is the cast of a segment", func(t *testing.T) {
		for _, start := range pointFixtures {
			for _, motion := range vectorFixtures {
				segment := Seg(start, start.Add(motion))

				for _, c := range circleFixtures {
					hit, ok := segment.HitCircle(c)
					assertPointSweep(t, start, motion, c, hit, ok)
				}
				for _, r := range rectFixtures {
					hit, ok := segment.HitRectangle(r)
					assertPointSweep(t, start, motion, r, hit, ok)
				}
				for _, rp := range regularPolygonFixtures {
					hit, ok := segment.HitRegularPolygon(rp)
					assertPointSweep(t, start, motion, rp, hit, ok)
				}
				for _, b := range boxFixtures {
					hit, ok := segment.HitBox(b)
					assertPointSweep(t, start, motion, b, hit, ok)
				}
			}
		}
	})
	t.Run("moved by the fraction the shapes touch", func(t *testing.T) {
		for _, a := range convexFixtures() {
			for _, b := range convexFixtures() {
				for _, motion := range vectorFixtures {
					hit, ok := Sweep(a, motion, b)
					if !ok {
						continue
					}

					message := fmt.Sprintf("%v + %s → %v: %v", a, motion, b, hit)
					step := motion.Resize(1e-3)

					assert.GreaterOrEqual(t, hit.Fraction, 0, message)
					assert.LessOrEqual(t, hit.Fraction, 1, message)
					assert.True(t, hit.Normal.IsNormalized(), message)
					assert.Less(t, hit.Normal.Dot(motion), 0, message)
					assert.Less(t, b.DistanceTo(hit.Point), 1e-3, message)
					assert.Less(t, translated(a, motion.Multiply(hit.Fraction)).DistanceTo(hit.Point), 1e-6, message)
					assert.False(t, Intersects[float64](translated(a, motion.Multiply(hit.Fraction).Subtract(step)), b), message)
				}
			}
		}
	})
	t.Run("moving the second the other way reaches the first at the same fraction", func(t *testing.T) {
		for _, a := range convexFixtures() {
			for _, b := range convexFixtures() {
				for _, motion := range vectorFixtures {
					hit, ok := Sweep(a, motion, b)
					reverse, found := Sweep(b, motion.Negate(), a)
					message := fmt.Sprintf("%v + %s → %v: %v, %v", a, motion, b, hit, reverse)

					assert.Equal(t, ok, found, message)
					assert.True(t, EqualDelta(hit.Fraction, reverse.Fraction, 1e-5), message)
				}
			}
		}
	})
	t.Run("far from the origin a float32 shape stops at the second", func(t *testing.T) {
		for _, offset := range farOffsets {
			circle := Circ(Pt[float32](0, 0), 1).Translate(offset)
			wall := BoxFromMinMax(Pt[float32](5, -1), Pt[float32](6, 3)).Translate(offset)

			hit, ok := Sweep[float32](circle, Vec[float32](10, 0), wall)

			assert.True(t, ok)
			assert.True(t, EqualDelta(hit.Fraction, 0.4, 1e-2), fmt.Sprint(hit))
			assert.Less(t, wall.DistanceTo(hit.Point), 0.1, fmt.Sprint(hit))
		}
	})
	t.Run("int shapes far from the origin stop as they do near it", func(t *testing.T) {
		far := Vec(1<<25, -(1 << 25))

		hit, ok := Sweep[int](BoxFromMinMax(Pt(0, 0), Pt(1, 1)).Translate(far), Vec(10, 0), BoxFromMinMax(Pt(5, -1), Pt(6, 3)).Translate(far))

		assert.True(t, ok)
		geomtest.AssertNumber(t, hit.Fraction, 0.4)
		assert.Equal(t, hit.Point.X, 5+far.X)
	})
	t.Run("allocates nothing for shapes held as Shape", func(t *testing.T) {
		var circle, wall Shape[float64] = Circ(Pt(0.0, 0.0), 1.0), Rect(Pt(6.0, 0.0), Sz(2.0, 8.0), 0).Rotate(0.2)

		assert.Allocates(t, func() {
			_, sinkBool = Sweep(circle, Vec(10.0, 0.0), wall)
		}, 0)
	})
	t.Run("allocates nothing for shapes given as values", func(t *testing.T) {
		polygon, sector, ellipse := Pol(cornerVertices()), Sect(Pt(0.0, 0.0), 3.0, 0, 5), Ell(Pt(-9.0, 0.0), Sz(2.0, 1.0), 0.2)

		assert.Allocates(t, func() {
			_, sinkBool = Sweep(ellipse, Vec(20.0, 1.0), polygon)
		}, 0)
		assert.Allocates(t, func() {
			_, sinkBool = Sweep(ellipse, Vec(20.0, 1.0), sector)
		}, 0)
	})
}

func BenchmarkSweep(b *testing.B) {
	var circle, wall, ellipse Shape[float64] = Circ(Pt(0.0, 0.0), 1.0), Rect(Pt(6.0, 0.0), Sz(2.0, 8.0), 0).Rotate(0.2), Ell(Pt(7.0, 0.5), Sz(2.0, 1.0), 0.2)
	motion := Vec(10.0, 0.0)

	b.Run("onto a flat edge", func(b *testing.B) {
		for b.Loop() {
			_, sinkBool = Sweep(circle, motion, wall)
		}
	})
	b.Run("onto a round shape", func(b *testing.B) {
		for b.Loop() {
			_, sinkBool = Sweep(circle, motion, ellipse)
		}
	})
}

func TestRaycast(t *testing.T) {
	t.Run("every kind answers as the Hit method naming it", func(t *testing.T) {
		for _, ray := range rayFixtures {
			for _, c := range circleFixtures {
				expected, found := ray.HitCircle(c)
				hit, ok := Raycast[float64](ray, c)
				assert.Equal(t, hit, expected, fmt.Sprintf("%v → %v: ", ray, c))
				assert.Equal(t, ok, found, fmt.Sprintf("%v → %v: ", ray, c))
			}
			for _, c := range capsuleFixtures {
				expected, found := ray.HitCapsule(c)
				hit, ok := Raycast[float64](ray, c)
				assert.Equal(t, hit, expected, fmt.Sprintf("%v → %v: ", ray, c))
				assert.Equal(t, ok, found, fmt.Sprintf("%v → %v: ", ray, c))
			}
			for _, s := range sectorFixtures() {
				expected, found := ray.HitSector(s)
				hit, ok := Raycast[float64](ray, s)
				assert.Equal(t, hit, expected, fmt.Sprintf("%v → %v: ", ray, s))
				assert.Equal(t, ok, found, fmt.Sprintf("%v → %v: ", ray, s))
			}
			for _, s := range segmentFixtures {
				expected, found := ray.HitSegment(s)
				hit, ok := Raycast[float64](ray, s)
				assert.Equal(t, hit, expected, fmt.Sprintf("%v → %v: ", ray, s))
				assert.Equal(t, ok, found, fmt.Sprintf("%v → %v: ", ray, s))
			}
			for _, p := range polygonFixtures() {
				expected, found := ray.HitPolygon(p)
				hit, ok := Raycast[float64](ray, p)
				assert.Equal(t, hit, expected, fmt.Sprintf("%v → %v: ", ray, p))
				assert.Equal(t, ok, found, fmt.Sprintf("%v → %v: ", ray, p))
			}
			for _, r := range rectFixtures {
				expected, found := ray.HitRectangle(r)
				hit, ok := Raycast[float64](ray, r)
				assert.Equal(t, hit, expected, fmt.Sprintf("%v → %v: ", ray, r))
				assert.Equal(t, ok, found, fmt.Sprintf("%v → %v: ", ray, r))
			}
			for _, rp := range regularPolygonFixtures {
				expected, found := ray.HitRegularPolygon(rp)
				hit, ok := Raycast[float64](ray, rp)
				assert.Equal(t, hit, expected, fmt.Sprintf("%v → %v: ", ray, rp))
				assert.Equal(t, ok, found, fmt.Sprintf("%v → %v: ", ray, rp))
			}
			for _, b := range boxFixtures {
				expected, found := ray.HitBox(b)
				hit, ok := Raycast[float64](ray, b)
				assert.Equal(t, hit, expected, fmt.Sprintf("%v → %v: ", ray, b))
				assert.Equal(t, ok, found, fmt.Sprintf("%v → %v: ", ray, b))
			}
			for _, e := range ellipseFixtures {
				expected, found := ray.HitEllipse(e)
				hit, ok := Raycast[float64](ray, e)
				assert.Equal(t, hit, expected, fmt.Sprintf("%v → %v: ", ray, e))
				assert.Equal(t, ok, found, fmt.Sprintf("%v → %v: ", ray, e))
			}
		}
	})
	t.Run("an ellipse is reached at its boundary, the fraction in units of Vector", func(t *testing.T) {
		hit, ok := Raycast[float64](Ry(Pt(-10.0, 0.0), Vec(2.0, 0.0)), Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0))

		assert.True(t, ok)
		geomtest.AssertHit(t, hit, Hit[float64]{Point: Pt(-4.0, 0.0), Normal: Vec(-1.0, 0.0), Fraction: 3})
	})
	t.Run("an ellipse behind the ray, beside it or around its origin is not hit", func(t *testing.T) {
		ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)

		for _, ray := range []Ray[float64]{Ry(Pt(-10.0, 0.0), Vec(-2.0, 0.0)), Ry(Pt(-10.0, 5.0), Vec(2.0, 0.0)), Ry(Pt(1.0, 0.0), Vec(2.0, 0.0)), Ry(Pt(-10.0, 0.0), Vec(0.0, 0.0))} {
			_, ok := Raycast[float64](ray, ellipse)

			assert.False(t, ok, ray.String())
		}
	})
	t.Run("a shape known by its support is reached where its kind is", func(t *testing.T) {
		rectangle := Rect(Pt(0.0, 0.0), Sz(4.0, 2.0), 0).Rotate(Pi / 6)
		ray := RayThrough(Pt(-10.0, 1.0), Pt(0.0, 0.0))

		expected, _ := ray.HitRectangle(rectangle)
		hit, ok := Raycast[float64](ray, foreignShape[float64]{rectangle})

		assert.True(t, ok)
		assert.True(t, EqualDelta(hit.Fraction, expected.Fraction, 1e-5), fmt.Sprint(hit, expected))
		assert.Less(t, hit.Point.DistanceTo(expected.Point), 1e-4, fmt.Sprint(hit, expected))
		assert.True(t, hit.Normal.Subtract(expected.Normal).LessOrEqual(1e-4), fmt.Sprint(hit, expected))
	})
	t.Run("a shape known by its support is reached on its boundary at a slant", func(t *testing.T) {
		capsule := Cap(Pt(-4.152972857710424, -4.659436932484095), Pt(4.014685869580649, 3.13077979663118), 3.0610762704694663)
		ray := Ry(Pt(-1.903043006844483, 2.2377881991700734), Vec(4.957536309243875, 3.4651057535366037))

		expected, _ := ray.HitCapsule(capsule)
		hit, ok := Raycast[float64](ray, foreignShape[float64]{capsule})

		assert.True(t, ok)
		assert.True(t, EqualDelta(hit.Fraction, expected.Fraction, 1e-6), fmt.Sprint(hit, expected))
		assert.Less(t, capsule.DistanceTo(hit.Point), 1e-6, fmt.Sprint(hit, expected))
	})
	t.Run("a shape known by its support around the origin of the ray is not hit", func(t *testing.T) {
		_, ok := Raycast[float64](Ry(Pt(1.0, 0.0), Vec(2.0, 0.0)), foreignShape[float64]{Rect(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)})

		assert.False(t, ok)
	})
	t.Run("an ellipse is reached between the polygon within it and the polygon about it", func(t *testing.T) {
		for _, ellipse := range ellipseFixtures {
			if !ellipse.Radius.IsPositive() {
				continue
			}

			inner := ellipse.RegularPolygon(64, OrientationPointyTop)
			outer := ellipse.Scale(1/math.Cos(Pi/64)).RegularPolygon(64, OrientationPointyTop)

			for _, ray := range rayFixtures {
				within, reached := ray.HitRegularPolygon(inner)
				about, _ := ray.HitRegularPolygon(outer)
				if !reached || outer.Contains(ray.Origin) {
					continue
				}

				message := fmt.Sprintf("%v → %v: ", ray, ellipse)

				hit, ok := Raycast[float64](ray, ellipse)
				assert.True(t, ok, message)
				assert.LessOrEqual(t, about.Fraction-1e-5, hit.Fraction, message+fmt.Sprint(about.Fraction, hit.Fraction, within.Fraction))
				assert.LessOrEqual(t, hit.Fraction, within.Fraction+1e-5, message+fmt.Sprint(about.Fraction, hit.Fraction, within.Fraction))
				assert.True(t, hit.Normal.IsNormalized(), message)
				assert.Less(t, ellipse.DistanceTo(hit.Point), 1e-3, message)
			}
		}
	})
	t.Run("a NaN ray hits nothing", func(t *testing.T) {
		ellipse := Ell(Pt(0.0, 0.0), Sz(4.0, 2.0), 0)

		for _, ray := range []Ray[float64]{Ry(Pt(math.NaN(), 0.0), Vec(2.0, 0.0)), Ry(Pt(-10.0, 0.0), Vec(math.NaN(), 0.0))} {
			_, ok := Raycast[float64](ray, ellipse)

			assert.False(t, ok, ray.String())
		}
	})
	t.Run("allocates nothing for a shape held as Shape", func(t *testing.T) {
		var rectangle, ellipse Shape[float64] = Rect(Pt(0.0, 0.0), Sz(4.0, 2.0), 0).Rotate(0.3), Ell(Pt(3.0, 0.0), Sz(2.0, 1.0), 0.2)
		var foreign Shape[float64] = foreignShape[float64]{ellipse}
		ray := Ry(Pt(-10.0, 0.0), Vec(1.0, 0.0))

		assert.Allocates(t, func() {
			_, sinkBool = Raycast(ray, rectangle)
		}, 0)
		assert.Allocates(t, func() {
			_, sinkBool = Raycast(ray, ellipse)
		}, 0)
		assert.Allocates(t, func() {
			_, sinkBool = Raycast(ray, foreign)
		}, 0)
	})
	t.Run("allocates nothing for a shape of this package given as a value", func(t *testing.T) {
		polygon, ellipse := Pol(cornerVertices()), Ell(Pt(3.0, 0.0), Sz(2.0, 1.0), 0.2)
		ray := Ry(Pt(-10.0, 0.0), Vec(1.0, 0.0))

		assert.Allocates(t, func() {
			_, sinkBool = Raycast(ray, polygon)
		}, 0)
		assert.Allocates(t, func() {
			_, sinkBool = Raycast(ray, ellipse)
		}, 0)
	})
	t.Run("boxes a shape of another package given as a value once", func(t *testing.T) {
		foreign := foreignShape[float64]{Ell(Pt(3.0, 0.0), Sz(2.0, 1.0), 0.2)}
		ray := Ry(Pt(-10.0, 0.0), Vec(1.0, 0.0))

		assert.Allocates(t, func() {
			_, sinkBool = Raycast(ray, foreign)
		}, 1)
	})
}

func BenchmarkRaycast(b *testing.B) {
	var rectangle, ellipse Shape[float64] = Rect(Pt(0.0, 0.0), Sz(4.0, 2.0), 0).Rotate(0.3), Ell(Pt(3.0, 0.0), Sz(2.0, 1.0), 0.2)
	var foreign Shape[float64] = foreignShape[float64]{ellipse}
	ray := Ry(Pt(-10.0, 0.0), Vec(1.0, 0.0))

	b.Run("by the method naming the kind", func(b *testing.B) {
		for b.Loop() {
			_, sinkBool = Raycast(ray, rectangle)
		}
	})
	b.Run("an ellipse", func(b *testing.B) {
		for b.Loop() {
			_, sinkBool = Raycast(ray, ellipse)
		}
	})
	b.Run("by supports", func(b *testing.B) {
		for b.Loop() {
			_, sinkBool = Raycast(ray, foreign)
		}
	})
}

func TestTransformable(t *testing.T) {
	t.Run("every shape moves and scales in its own type", func(t *testing.T) {
		geomtest.AssertSegment(t, moved(Seg(Pt(0, 0), Pt(2, 2)), Vec(1, 1)), Seg(Pt(1, 1), Pt(3, 3)))
		geomtest.AssertRay(t, moved(Ry(Pt(0, 0), Vec(2, 2)), Vec(1, 1)), Ry(Pt(1, 1), Vec(2, 2)))
		geomtest.AssertLine(t, moved(Ln(Pt(0, 0), Vec(2, 2)), Vec(1, 1)), Ln(Pt(1, 1), Vec(2, 2)))
		geomtest.AssertRectangle(t, moved(Rect(Pt(0, 0), Sz(2, 2), 0), Vec(1, 1)), Rect(Pt(1, 1), Sz(2, 2), 0))
		geomtest.AssertCircle(t, moved(Circ(Pt(0, 0), 2), Vec(1, 1)), Circ(Pt(1, 1), 2))
		geomtest.AssertPolygon(t, moved(Pol(squareVertices()), Vec(1, 1)), Pol([]Point[int]{Pt(1, 1), Pt(3, 1), Pt(3, 3), Pt(1, 3)}))
		geomtest.AssertRegularPolygon(t, moved(RegPol(Pt(0, 0), Sz(2, 2), 6, 0, 0), Vec(1, 1)), RegPol(Pt(1, 1), Sz(2, 2), 6, 0, 0))
		geomtest.AssertCapsule(t, moved(Cap(Pt(0, 0), Pt(2, 2), 2), Vec(1, 1)), Cap(Pt(1, 1), Pt(3, 3), 2))
	})
}

// assertContactPoints asserts that a contact holds the given points, in either order.
func assertContactPoints[T Number](t *testing.T, contact Contact[T], expected ...Point[T]) {
	t.Helper()

	points := slices.Clone(contact.Points.Items[:contact.Points.Count])
	slices.SortFunc(points, Point[T].Compare)
	slices.SortFunc(expected, Point[T].Compare)

	geomtest.AssertVertices(t, points, expected)
}

// assertCollideExact asserts that Collide of a pair it meets in closed form agrees with the
// supports it reaches through a pointer in whether they meet, goes no deeper than the way out they
// find, and that moving the first shape by the separation leaves the shapes touching.
func assertCollideExact[S interface {
	Shape[float64]
	Translate(vector Vector[float64]) S
}, P interface {
	*S
	Shape[float64]
}](t *testing.T, a S, b Shape[float64]) {
	t.Helper()

	var pointer P = &a

	contact, ok := Collide(a, b)
	reference, referenceOk := Collide(pointer, b)
	message := fmt.Sprintf("%v → %v: %v, %v: ", a, b, contact, reference)

	assert.Equal(t, ok, referenceOk, message)
	if !ok {
		return
	}

	assert.LessOrEqual(t, contact.Depth, reference.Depth+1e-9*max(1, reference.Depth), message)

	parted, touching := Collide(a.Translate(contact.Separation()), b)
	assert.True(t, touching, message+parted.String())
	assert.LessOrEqual(t, parted.Depth, 1e-9, message+parted.String())
}

// testCollide runs the properties of a Collide<Kind> method over the fixtures: Collide answers by
// it, given the other way round it meets at the same depth with the opposite normal, or the same
// normal where both ways out are as short, and it allocates nothing.
func testCollide[A Shape[float64], B Shape[float64]](t *testing.T, collide func(A, B) (Contact[float64], bool), as []A, bs []B) {
	t.Helper()

	t.Run("Collide answers by it", func(t *testing.T) {
		for _, a := range as {
			for _, b := range bs {
				contact, ok := collide(a, b)
				expected, expectedOk := Collide[float64](a, b)
				message := fmt.Sprintf("%v → %v: ", a, b)

				assert.Equal(t, ok, expectedOk, message)
				assert.True(t, contact.Equal(expected), message+contact.String())
			}
		}
	})
	t.Run("given the other way round meets at the same depth with the opposite normal", func(t *testing.T) {
		for _, a := range as {
			for _, b := range bs {
				contact, _ := collide(a, b)
				reverse, _ := Collide[float64](b, a)
				message := fmt.Sprintf("%v → %v: %v, %v: ", a, b, contact, reverse)

				geomtest.AssertNumber(t, contact.Depth, reverse.Depth, message)
				assert.Contains(t, []Vector[float64]{reverse.Normal.Negate(), reverse.Normal}, contact.Normal, message)
			}
		}
	})
	t.Run("allocates nothing", func(t *testing.T) {
		for _, a := range as {
			for _, b := range bs {
				assert.Allocates(t, func() {
					_, sinkBool = collide(a, b)
				}, 0, fmt.Sprintf("%v → %v: ", a, b))
			}
		}
	})
}

// testCollideExact runs the property of a Collide<Kind> method in closed form over the fixtures:
// it goes no deeper than the supports and its separation leaves the shapes touching.
func testCollideExact[A interface {
	Shape[float64]
	Translate(vector Vector[float64]) A
}, P interface {
	*A
	Shape[float64]
}, B Shape[float64]](t *testing.T, as []A, bs []B) {
	t.Helper()

	t.Run("goes no deeper than the supports and its separation leaves the shapes touching", func(t *testing.T) {
		for _, a := range as {
			for _, b := range bs {
				assertCollideExact[A, P](t, a, b)
			}
		}
	})
}

func assertCollideReversed[T Number](t *testing.T, a, b Shape[T]) {
	t.Helper()

	contact, ok := Collide(a, b)
	reverse, reverseOk := Collide(b, a)
	message := fmt.Sprintf("%v → %v: %v, %v", a, b, contact, reverse)

	assert.Equal(t, ok, reverseOk, message)
	geomtest.AssertNumber(t, contact.Depth, reverse.Depth, message)
	geomtest.AssertVector(t, contact.Normal, reverse.Normal.Negate(), message)
}

// assertPointSweep asserts that a point swept by the motion reaches the shape where the cast of
// the segment it runs along does, given the hit of that cast: the same fraction, point and
// normal within what the sweep closes on. A cast that only grazes the shape is left out,
// since the sweep closes on a touch in passing without reaching it.
func assertPointSweep(t *testing.T, start Point[float64], motion Vector[float64], shape Shape[float64], expected Hit[float64], ok bool) {
	t.Helper()

	message := fmt.Sprintf("%s + %s → %v: ", start, motion, shape)

	hit, swept := Sweep[float64](Circ(start, 0.0), motion, shape)
	if ok && math.Abs(expected.Normal.Dot(motion.Normalize())) < 1e-3 {
		return
	}

	assert.Equal(t, swept, ok, message)
	if swept && ok {
		assert.True(t, EqualDelta(hit.Fraction, expected.Fraction, 1e-4), message+fmt.Sprint(hit, expected))
		assert.Less(t, hit.Point.DistanceTo(expected.Point), 1e-3, message+fmt.Sprint(hit, expected))
	}
}

// assertNearest asserts the properties Nearest has on every shape: the point itself exactly
// where Contains holds, contained itself, its own nearest point, and at DistanceSquaredTo
// from the point.
func assertNearest[T Number](t *testing.T, shape Shape[T], point Point[T]) {
	t.Helper()

	nearest := shape.Nearest(point)
	message := fmt.Sprintf("%v → %v: ", shape, point)

	assert.Equal(t, nearest.Equal(point), shape.Contains(point), message)
	assert.True(t, shape.Contains(nearest), message)
	geomtest.AssertPoint(t, shape.Nearest(nearest), nearest, message)
	geomtest.AssertNumber(t, float64(point.DistanceSquaredTo(nearest)), shape.DistanceSquaredTo(point), message)
}

// assertBoundingCircle asserts that a bounding circle contains every vertex of the shape it
// was asked of, by the comparison Contains makes.
func assertBoundingCircle[T Number](t *testing.T, circle Circle[T], vertices iter.Seq[Point[T]], message string) {
	t.Helper()

	for vertex := range vertices {
		assert.True(t, circle.Contains(vertex), fmt.Sprintf("%s → %v ∌ %v: ", message, circle, vertex))
	}
}

// assertFrame asserts that the matrix maps the square of side one centered on the origin onto a
// frame around the shape: its translation is the middle of Bounds, and the shape reaches half of
// each axis it gives out from there, both ways.
func assertFrame(t *testing.T, shape Shape[float64], matrix Matrix[float64], message string) {
	t.Helper()

	center := Pt(matrix.C, matrix.F)
	geomtest.AssertPoint(t, center, shape.Bounds().Center(), message)

	for _, axis := range []Vector[float64]{{matrix.A, matrix.D}, {matrix.B, matrix.E}} {
		if axis.IsZero() {
			continue
		}
		for _, direction := range []Vector[float64]{axis, axis.Negate()} {
			reach := shape.Support(direction).Subtract(center).Dot(direction) / direction.Dot(direction)

			geomtest.AssertNumber(t, reach, 0.5, fmt.Sprintf("%s → %v: ", message, direction))
		}
	}
}

// assertCrossings asserts the properties the boundary crossings of a segment, a ray or a line
// have on every outline, given its edges: each point lies on the cast and on an edge by
// Contains, they follow one another along the cast, and there is one only where the pair
// intersects.
func assertCrossings[T Number](t *testing.T, cast caster[T], points []Point[T], intersects bool, edges func() iter.Seq[Segment[T]], message string) {
	t.Helper()

	for _, point := range points {
		assert.True(t, cast.Contains(point), message+point.String()+" on the cast: ")
		assert.True(t, slices.ContainsFunc(slices.Collect(edges()), func(edge Segment[T]) bool {
			return edge.Contains(point)
		}), message+point.String()+" on the boundary: ")
	}
	assertOrdered(t, cast, points, message)
	assert.True(t, len(points) == 0 || intersects, message)
}

// assertOrdered asserts that the points follow one another along the cast, the order every
// crossing and every clipped part is returned in, measured in float64. An integer T rounds
// them onto the lattice and off the cast, so their order is all that is asserted of them.
func assertOrdered[T Number](t *testing.T, cast caster[T], points []Point[T], message string) {
	t.Helper()

	reached := math.Inf(-1)
	for _, point := range points {
		distance := along(cast, point)

		assert.True(t, LessOrEqual(reached, distance), message+point.String()+" in order: ")

		reached = distance
	}
}

// assertEllipseCrossings asserts the properties the boundary crossings of a segment, a ray or a
// line have on an ellipse: each point lies on the cast and on the boundary, a point moved outward
// from the center past it being outside, they follow one another along the cast, and there is one
// only where the pair intersects.
func assertEllipseCrossings(t *testing.T, cast caster[float64], points []Point[float64], intersects bool, ellipse Ellipse[float64], message string) {
	t.Helper()

	for _, point := range points {
		assert.True(t, cast.Contains(point), message+point.String()+" on the cast: ")
		assert.True(t, ellipse.Contains(point), message+point.String()+" on the boundary: ")
		if ellipse.Radius.IsPositive() {
			assert.False(t, ellipse.Contains(point.Add(point.Subtract(ellipse.Center).Multiply(1e-4))), message+point.String()+" on the boundary: ")
		}
	}
	assertOrdered(t, cast, points, message)
	assert.True(t, len(points) == 0 || intersects, message)
}

// assertClipped asserts the properties the parts a Clip method returns for a segment, a ray or
// a line have on every shape: they exist exactly where the cast intersects the shape, each lies
// on the cast and within the shape, and they follow one another along the cast without
// overlapping.
func assertClipped[T Number](t *testing.T, cast caster[T], parts []Segment[T], intersects bool, inside func(Segment[T]) bool, message string) {
	t.Helper()

	assert.Equal(t, len(parts) > 0, intersects, message)

	for _, part := range parts {
		assert.True(t, cast.Contains(part.Start) && cast.Contains(part.End), message+part.String()+" on the cast: ")
		assert.True(t, inside(part), message+part.String()+" within the shape: ")
	}
	assertOrdered(t, cast, endsOf(parts), message)
}

// assertShapeHit asserts the properties the Hit a method returns for a segment or a ray has on
// every shape with an inside: there is one exactly where the shape does not contain the start
// of the cast and the cast crosses its boundary, at the first of the crossings, facing the cast.
func assertShapeHit[T Number](t *testing.T, cast caster[T], hit Hit[T], ok, contained bool, crossings []Point[T], message string) {
	t.Helper()

	assert.Equal(t, ok, !contained && len(crossings) > 0, message)
	if !ok {
		assert.Equal(t, hit, Hit[T]{}, message)

		return
	}

	geomtest.AssertPoint(t, hit.Point, crossings[0], message+hit.Point.String()+" is the first crossing: ")
	assertFacing(t, cast, hit, message)
}

// assertFacing asserts what every Hit holds of the cast it was found on: a unit normal that
// does not run along the cast, and a fraction ahead of its start that PointAt takes back to the
// point.
func assertFacing[T Number](t *testing.T, cast caster[T], hit Hit[T], message string) {
	t.Helper()

	direction := cast.PointAt(1).Float().Subtract(cast.PointAt(0).Float())

	assert.True(t, hit.Normal.IsNormalized(), message+hit.Normal.String()+" is a unit: ")
	assert.True(t, LessOrEqual(hit.Normal.Dot(direction.Normalize()), 0), message+hit.Normal.String()+" faces the cast: ")
	assert.GreaterOrEqual(t, hit.Fraction, 0, message+"PointAt of the fraction: ")
	geomtest.AssertPoint(t, cast.PointAt(hit.Fraction), hit.Point, message+"PointAt of the fraction: ")
}

// assertWallHit asserts the properties the Hit a method returns for a segment or a ray has
// against a wall, a segment, a ray or a line: there is one exactly where the wall does not
// contain the start of the cast and the two intersect, at a point of both, facing the cast.
func assertWallHit[T Number](t *testing.T, cast caster[T], wall obstacle[T], hit Hit[T], ok, intersects bool, message string) {
	t.Helper()

	assert.Equal(t, ok, !wall.Contains(cast.PointAt(0)) && intersects, message)
	if !ok {
		assert.Equal(t, hit, Hit[T]{}, message)

		return
	}

	assert.True(t, cast.Contains(hit.Point) && wall.Contains(hit.Point), message+hit.Point.String()+" lies on both: ")
	assertFacing(t, cast, hit, message)
}

// assertReversed asserts that a segment and its Reverse cross a boundary at the same points,
// given the crossings of each: those of the one are those of the other in the opposite order.
func assertReversed[T Number](t *testing.T, points, reversed []Point[T], message string) {
	t.Helper()

	ordered := slices.Clone(reversed)
	slices.Reverse(ordered)

	geomtest.AssertVertices(t, ordered, points, message)
}

// closed reports whether the last edge returns to the first vertex, through the interface as
// a caller would.
func closed[T Number](shape outline[T]) bool {
	var first, last Point[T]
	for vertex := range shape.Vertices() {
		first = vertex

		break
	}
	for edge := range shape.Edges() {
		last = edge.End
	}

	return first.Equal(last)
}

// intersectsKind tests a against b by the method of a naming the kind of b, the rays and the
// lines included, which Intersects does not take.
func intersectsKind[T Number](a, b intersector[T]) bool {
	switch kind := b.(type) {
	case Circle[T]:
		return a.IntersectsCircle(kind)
	case Ellipse[T]:
		return a.IntersectsEllipse(kind)
	case Capsule[T]:
		return a.IntersectsCapsule(kind)
	case Sector[T]:
		return a.IntersectsSector(kind)
	case Segment[T]:
		return a.IntersectsSegment(kind)
	case Ray[T]:
		return a.IntersectsRay(kind)
	case Line[T]:
		return a.IntersectsLine(kind)
	case Polyline[T]:
		return a.IntersectsPolyline(kind)
	case Polygon[T]:
		return a.IntersectsPolygon(kind)
	case Rectangle[T]:
		return a.IntersectsRectangle(kind)
	case RegularPolygon[T]:
		return a.IntersectsRegularPolygon(kind)
	case Box[T]:
		return a.IntersectsBox(kind)
	default:
		panic(fmt.Sprintf("intersectsKind: no method for %T", b))
	}
}

// farIntersectors returns the fixtures of every kind with the Intersects methods, cast to float32
// and moved by the offset: the far shapes, the rays and the lines.
func farIntersectors(offset Vector[float32]) []intersector[float32] {
	var shapes []intersector[float32]
	for _, shape := range farShapes(offset) {
		if kind, ok := shape.(intersector[float32]); ok {
			shapes = append(shapes, kind)
		}
	}
	for _, r := range rayFixtures {
		shapes = append(shapes, r.Cast[float32]().Translate(offset))
	}
	for _, l := range lineFixtures {
		shapes = append(shapes, l.Cast[float32]().Translate(offset))
	}

	return shapes
}

// farShapes returns the shape fixtures of every kind cast to float32 and moved by the offset.
func farShapes(offset Vector[float32]) []Shape[float32] {
	var shapes []Shape[float32]
	for _, c := range circleFixtures {
		shapes = append(shapes, c.Cast[float32]().Translate(offset))
	}
	for _, e := range ellipseFixtures {
		shapes = append(shapes, e.Cast[float32]().Translate(offset))
	}
	for _, c := range capsuleFixtures {
		shapes = append(shapes, c.Cast[float32]().Translate(offset))
	}
	for _, s := range sectorFixtures() {
		shapes = append(shapes, s.Cast[float32]().Translate(offset))
	}
	for _, s := range segmentFixtures {
		shapes = append(shapes, s.Cast[float32]().Translate(offset))
	}
	for _, p := range polygonFixtures() {
		shapes = append(shapes, p.Cast[float32]().Translate(offset))
	}
	for _, r := range rectFixtures {
		shapes = append(shapes, r.Cast[float32]().Translate(offset))
	}
	for _, rp := range regularPolygonFixtures {
		shapes = append(shapes, rp.Cast[float32]().Translate(offset))
	}
	for _, b := range boxFixtures {
		shapes = append(shapes, b.Cast[float32]().Translate(offset))
	}

	return shapes
}

// shapeFixtures returns the fixtures of every kind of shape: the convex ones, the sectors past
// half a turn, the polygon fixtures that are not convex, and the notched polygon, the one with
// an outside between its vertices.
func shapeFixtures() []Shape[float64] {
	shapes := convexFixtures()
	for _, s := range sectorFixtures() {
		if math.Abs(s.Sweep) > Pi {
			shapes = append(shapes, s)
		}
	}
	for _, p := range polygonFixtures() {
		if !p.IsConvex() {
			shapes = append(shapes, p)
		}
	}

	return append(shapes, Pol(notchedVertices()).Float())
}

// convexFixtures returns the fixtures of every kind of shape that are convex: the sectors of no
// more than half a turn, the polygons that are, and no empty one.
func convexFixtures() []Shape[float64] {
	var shapes []Shape[float64]
	for _, c := range circleFixtures {
		shapes = append(shapes, c)
	}
	for _, e := range ellipseFixtures {
		shapes = append(shapes, e)
	}
	for _, c := range capsuleFixtures {
		shapes = append(shapes, c)
	}
	for _, s := range sectorFixtures() {
		if math.Abs(s.Sweep) <= Pi {
			shapes = append(shapes, s)
		}
	}
	for _, s := range segmentFixtures {
		shapes = append(shapes, s)
	}
	for _, p := range polygonFixtures() {
		if p.IsConvex() {
			shapes = append(shapes, p)
		}
	}
	for _, r := range rectFixtures {
		shapes = append(shapes, r)
	}
	for _, rp := range regularPolygonFixtures {
		shapes = append(shapes, rp)
	}
	for _, b := range boxFixtures {
		shapes = append(shapes, b)
	}

	return shapes
}

// cornerVertices returns the vertices of an L, two arms of width two along the axes from the
// origin, with an inside corner between them.
func cornerVertices() []Point[float64] {
	return []Point[float64]{Pt(0.0, 0.0), Pt(6.0, 0.0), Pt(6.0, 2.0), Pt(2.0, 2.0), Pt(2.0, 6.0), Pt(0.0, 6.0)}
}

// reverse returns the points in the opposite order.
func reverse[T Number](points []Point[T]) []Point[T] {
	slices.Reverse(points)

	return points
}

// moved translates a shape and turns and scales it back and forth through the constraint, the
// call a generic tween makes.
func moved[T Number, S transformable[T, S]](shape S, vector Vector[T]) S {
	return shape.Translate(vector).Rotate(2 * Pi).Scale(2).Unscale(2)
}

// along returns how far the point lies along the cast from where it starts, the order its
// crossings and its clipped parts follow: the distance from Start or Origin in the direction the
// cast runs, negative behind the origin of a line.
func along[T Number](cast caster[T], point Point[T]) float64 {
	start := cast.PointAt(0).Float()

	return point.Float().Subtract(start).Dot(cast.PointAt(1).Float().Subtract(start).Normalize())
}

// endsOf returns the ends of the parts in order, the points a clip visits from Start.
func endsOf[T Number](parts []Segment[T]) []Point[T] {
	var ends []Point[T]
	for _, part := range parts {
		ends = append(ends, part.Start, part.End)
	}

	return ends
}

// translated returns the convex shape moved by the vector, in its own kind.
func translated(shape Shape[float64], vector Vector[float64]) Shape[float64] {
	switch kind := shape.(type) {
	case Circle[float64]:
		return kind.Translate(vector)
	case Ellipse[float64]:
		return kind.Translate(vector)
	case Capsule[float64]:
		return kind.Translate(vector)
	case Sector[float64]:
		return kind.Translate(vector)
	case Segment[float64]:
		return kind.Translate(vector)
	case Polygon[float64]:
		return kind.Translate(vector)
	case Rectangle[float64]:
		return kind.Translate(vector)
	case RegularPolygon[float64]:
		return kind.Translate(vector)
	case Box[float64]:
		return kind.Translate(vector)
	default:
		panic(fmt.Sprintf("translated: no method for %T", shape))
	}
}

// scaled returns the convex shape scaled by the factor about a point within it, in its own kind,
// a box inset to that size about its center.
func scaled(shape Shape[float64], factor float64) Shape[float64] {
	switch kind := shape.(type) {
	case Circle[float64]:
		return kind.Scale(factor)
	case Ellipse[float64]:
		return kind.Scale(factor)
	case Capsule[float64]:
		return kind.Scale(factor)
	case Sector[float64]:
		return kind.Scale(factor)
	case Segment[float64]:
		return kind.Scale(factor)
	case Polygon[float64]:
		return kind.Scale(factor)
	case Rectangle[float64]:
		return kind.Scale(factor)
	case RegularPolygon[float64]:
		return kind.Scale(factor)
	case Box[float64]:
		return kind.Scale(factor)
	default:
		panic(fmt.Sprintf("scaled: no method for %T", shape))
	}
}

// bufferWith returns a slice holding the element with room for more, the dst the Append methods
// are checked with over the fixtures, so their results are appended in place after it.
func bufferWith[E any](element E) []E {
	return append(make([]E, 0, 8), element)
}

// impostorShape is a shape of another package that has every method of a Box, its Intersects and
// Contains of a circle answering true wherever the circle is, so a call that reaches them shows.
type impostorShape[T Number] struct {
	Box[T]
}

func (s impostorShape[T]) IntersectsCircle(circle Circle[T]) bool {
	return true
}

func (s impostorShape[T]) ContainsCircle(circle Circle[T]) bool {
	return true
}

// foreignShape is a shape of no kind this package names, as one of another package is: the
// shape it holds, known to the package by the methods of Shape alone.
type foreignShape[T Number] struct {
	Shape[T]
}

var (
	// farOffsets move the float32 fixtures to where an ulp of float32 exceeds Delta32, so a point
	// rounded into T stays on the boundary it was computed on only by the tolerance EpsilonAt
	// widens with the coordinates.
	farOffsets = []Vector[float32]{Vec[float32](1e4, -5e3), Vec[float32](1e5, -5e4)}

	// narrowMatrix stretches the fixtures before they are cast to int16, past the square root of its
	// range, so a squared distance or a difference taken in T rather than float64 overflows where
	// every coordinate still fits.
	narrowMatrix = ScaleMatrix(40.0, 40.0)

	// prefixPoint is the point the Append methods find in dst over the fixtures, so every result is
	// checked to follow it.
	prefixPoint = Pt(-7.5, 3.25)
)
