package geom

import (
	"math"
	"slices"
)

// Shape is a bounded region: Circle, Capsule, Sector, Segment, Polygon, Rectangle, RegularPolygon,
// Box and Ellipse. Bounds is the axis-aligned bounding box, Contains is closed, DistanceTo is zero
// exactly where Contains holds and DistanceSquaredTo is its square, Nearest is the point DistanceTo
// measures to, the point itself inside, and Support is a point farthest along a direction of any
// length.
//
// Contains, Intersects, Distance, Nearest, Collide and Sweep take any two shapes, and Raycast a ray
// and one. A pair of this package's kinds with a named method is decided by it, and Intersects,
// Distance and Nearest take a Circle against any other shape by the distance of that shape to its
// center. Any other pair, an Ellipse or a shape of another package among them, is known by its
// Support, which sees a shape as convex, so a non-convex Polygon, and an integer RegularPolygon its
// rounding dented, is taken edge by edge and a Sector past half a turn as its two halves. Such a
// pair is measured in float64, two shapes touching within the tolerance may answer either way, and
// for an integer T only outlines meeting on the lattice touch. An empty polygon, here and in the
// functions that take shapes, is a Polygon or a RegularPolygon of no vertices.
//
// The functions take the shapes as type parameters, so a shape given as its own type stays where
// it is, and none of them allocates but for a dented RegularPolygon.
//
// Ray and Line have no Bounds and no Support, so they are no Shape: they test shapes by their own
// methods, and a Ray also through Raycast.
type Shape[T Number] interface {
	Bounds() Box[T]
	DistanceTo(point Point[T]) float64
	DistanceSquaredTo(point Point[T]) float64
	Nearest(point Point[T]) Point[T]
	Contains(point Point[T]) bool
	Support(direction Vector[float64]) Point[float64]
}

// Distance returns the distance between the nearest points of the shapes, zero where Intersects
// holds.
//
// Two of a kind with a distance of their own are measured by it: Circle, Capsule, Sector, Segment
// and Box. A Circle against any other shape is the distance from its center less its radius, a
// non-convex Polygon the least over its edges, so a shape in a notch is measured to the notch, and
// a Sector past half a turn the nearer of its halves. An empty polygon is infinitely far from
// everything. The other pairs are measured by their supports: two outlines to the rounding of the
// arithmetic, and a round shape to within the tolerance.
func Distance[T Number, A, B Shape[T]](a A, b B) float64 {
	return math.Sqrt(DistanceSquared[T](a, b))
}

// DistanceSquared returns the square of Distance.
func DistanceSquared[T Number, A, B Shape[T]](a A, b B) float64 {
	switch kind := any(a).(type) {
	case Circle[T]:
		if other, ok := any(b).(Circle[T]); ok {
			return kind.DistanceSquaredToCircle(other)
		}
	case Capsule[T]:
		if other, ok := any(b).(Capsule[T]); ok {
			return kind.DistanceSquaredToCapsule(other)
		}
	case Sector[T]:
		if other, ok := any(b).(Sector[T]); ok {
			return kind.DistanceSquaredToSector(other)
		}
	case Segment[T]:
		if other, ok := any(b).(Segment[T]); ok {
			return kind.DistanceSquaredToSegment(other)
		}
	case Box[T]:
		if other, ok := any(b).(Box[T]); ok {
			return kind.DistanceSquaredToBox(other)
		}
	}

	if Intersects[T](a, b) {
		return 0
	}

	if isEmpty(a) || isEmpty(b) {
		return math.Inf(1)
	}

	if circle, ok := any(a).(Circle[T]); ok {
		return circle.distanceSquaredToShape(b)
	}

	if circle, ok := any(b).(Circle[T]); ok {
		return circle.distanceSquaredToShape(a)
	}

	if polygon, ok := nonConvex(a); ok {
		return polygon.distanceSquaredSupport(b)
	}

	if polygon, ok := nonConvex(b); ok {
		return polygon.distanceSquaredSupport(a)
	}

	if sector, ok := reflex(a); ok {
		return sector.distanceSquaredHalves(b)
	}

	if sector, ok := reflex(b); ok {
		return sector.distanceSquaredHalves(a)
	}

	difference := minkowskiBetween[T](a, b)

	return difference.nearest(difference.precision(), difference.tolerance()).point.LengthSquared()
}

// Nearest returns the points Distance is measured between: the point of the first shape nearest the
// second, then the point of the second nearest the first. Shapes that intersect give one shared
// point twice, and where the nearest points are not single, as with two parallel sides, one pair is
// returned, which may differ with the shapes swapped. An empty polygon gives two zero points.
//
// Apart from a Circle, the pair is found by supports to within the tolerance, so it can differ by
// that much from a Distance measured in closed form.
func Nearest[T Number, A, B Shape[T]](a A, b B) (Point[T], Point[T]) {
	if isEmpty(a) || isEmpty(b) {
		return Point[T]{}, Point[T]{}
	}

	intersects := Intersects[T](a, b)

	if circle, ok := any(a).(Circle[T]); ok {
		return circle.nearestShape(b, intersects)
	}

	if circle, ok := any(b).(Circle[T]); ok {
		second, first := circle.nearestShape(a, intersects)

		return first, second
	}

	if polygon, ok := nonConvex(a); ok {
		return polygon.nearestSupport(b, intersects)
	}

	if polygon, ok := nonConvex(b); ok {
		second, first := polygon.nearestSupport(a, intersects)

		return first, second
	}

	if sector, ok := reflex(a); ok {
		halves := sector.halves()
		if DistanceSquared[T](halves[1], b) < DistanceSquared[T](halves[0], b) {
			return Nearest[T](halves[1], b)
		}

		return Nearest[T](halves[0], b)
	}

	if _, ok := reflex(b); ok {
		second, first := Nearest[T](b, a)

		return first, second
	}

	difference := minkowskiBetween[T](a, b)
	nearest := difference.nearest(difference.precision(), difference.tolerance())
	if intersects {
		point := nearest.from.Cast[T]()

		return point, point
	}

	return nearest.from.Add(nearest.point).Cast[T](), nearest.from.Cast[T]()
}

// Contains reports whether the inner shape lies entirely in the outer one, and false where either
// is an empty polygon.
//
// Where the outer shape is a kind of this package with a Contains method naming the kind of the
// inner one, it decides. Any other pair, an Ellipse or a shape of another package on either side,
// is decided by the supports, so a shape touching the other from inside may answer either way. A
// round shape that nears the boundary of the other all the way round is taken not to lie in it: an
// Ellipse holds one Equal to it, but not one a little smaller or the same ellipse turned by a half
// turn, and shapes clear of each other by a small part of their size are decided correctly. A shape
// in the notch of a non-convex Polygon or of a Sector past half a turn is not held.
func Contains[T Number, A, B Shape[T]](outer A, inner B) bool {
	switch kind := any(outer).(type) {
	case Circle[T]:
		return containsKinds[T](kind, inner)
	case Capsule[T]:
		return containsKinds[T](kind, inner)
	case Sector[T]:
		return containsKinds[T](kind, inner)
	case Polygon[T]:
		return containsKinds[T](kind, inner)
	case Rectangle[T]:
		return containsKinds[T](kind, inner)
	case RegularPolygon[T]:
		return containsKinds[T](kind, inner)
	case Box[T]:
		return containsKinds[T](kind, inner)
	}

	return contains[T](outer, inner)
}

// Intersects reports whether the shapes share a point. An empty polygon intersects nothing, and the
// notch of a non-convex Polygon or of a Sector past half a turn is not filled in. A pointer to a
// shape of this package counts as a shape of another package.
func Intersects[T Number, A, B Shape[T]](a A, b B) bool {
	switch kind := any(a).(type) {
	case Circle[T]:
		return intersectsKinds[T](kind, b)
	case Capsule[T]:
		return intersectsKinds[T](kind, b)
	case Sector[T]:
		return intersectsKinds[T](kind, b)
	case Segment[T]:
		return intersectsKinds[T](kind, b)
	case Polygon[T]:
		return intersectsKinds[T](kind, b)
	case Rectangle[T]:
		return intersectsKinds[T](kind, b)
	case RegularPolygon[T]:
		return intersectsKinds[T](kind, b)
	case Box[T]:
		return intersectsKinds[T](kind, b)
	}

	return intersects[T](a, b)
}

// Collide returns how two intersecting shapes meet, and false where Intersects does not hold: the
// unit normal from the second shape toward the first, the depth along it, and the points of the
// second shape they meet at. Shapes that only touch have a normal and no depth, and two single
// points have neither. The points are the two ends of the shared stretch where both sides are flat,
// a side within a thousandth of a radian of facing the normal counting as flat, and one point
// otherwise. Swapping the shapes gives the opposite normal and the same depth, except for a shape
// in the very middle of another.
//
// A Circle meets a Circle, a Capsule, a Segment, a Rectangle or a Box, and a Box meets a Box, in
// either order, exactly to the rounding of the arithmetic. The normal and depth of other pairs are
// measured on the supports to within the tolerance. A shape deep within another has many ways out
// of nearly one length, and one is returned: of equally short ways the one nearest the X axis, and
// in the very middle of a shape either of two opposite ones.
//
// A non-convex Polygon meets edge by edge, so a shape in a notch is parted from the sides of the
// notch: the contact is the deepest with the edges the other crosses, which may leave the two
// overlapping at another edge, and a shape inside crossing no edge parts from the hull. Of two such
// polygons the edges of one meet, the same one whichever is given first. A Sector past half a turn
// meets as its two halves, the deeper of the two, so a shape lying deep across the cut between them
// is parted from one half into the other.
func Collide[T Number, A, B Shape[T]](a A, b B) (Contact[T], bool) {
	switch kind := any(a).(type) {
	case Circle[T]:
		return collideKinds[T](kind, b)
	case Capsule[T]:
		return collideKinds[T](kind, b)
	case Sector[T]:
		return collideKinds[T](kind, b)
	case Segment[T]:
		return collideKinds[T](kind, b)
	case Polygon[T]:
		return collideKinds[T](kind, b)
	case Rectangle[T]:
		return collideKinds[T](kind, b)
	case RegularPolygon[T]:
		return collideKinds[T](kind, b)
	case Box[T]:
		return collideKinds[T](kind, b)
	}

	return collide[T](a, b, Intersects[T](a, b))
}

// Sweep returns where the first shape first touches the second while it moves by the motion, and
// false where it reaches nothing: the Point of the second shape touched, the unit Normal there
// facing the moving shape, and the Fraction of the motion made, in [0, 1]. Shapes that intersect
// before the move give false, and neither shape turns.
//
// The fraction stops within the tolerance short of the touch, which for an integer T is that of
// float64, and a motion along a side that never closes on it reaches nothing. Where two sides meet
// flat, the point is one point of the contact. A non-convex Polygon is swept edge by edge, a Sector
// past half a turn as its two halves, and an empty polygon reaches and is reached by nothing.
func Sweep[T Number, A, B Shape[T]](a A, motion Vector[T], b B) (Hit[T], bool) {
	var first Hit[T]

	found := false
	if Intersects[T](a, b) || isEmpty(a) || isEmpty(b) {
		return first, false
	}

	if polygon, ok := nonConvex(a); ok {
		for edge := range polygon.Edges() {
			if hit, ok := Sweep[T](edge, motion, b); ok && (!found || hit.Fraction < first.Fraction) {
				first, found = hit, true
			}
		}

		return first, found
	}

	if polygon, ok := nonConvex(b); ok {
		for edge := range polygon.Edges() {
			if hit, ok := Sweep[T](a, motion, edge); ok && (!found || hit.Fraction < first.Fraction) {
				first, found = hit, true
			}
		}

		return first, found
	}

	if sector, ok := reflex(a); ok {
		for _, half := range sector.halves() {
			if hit, ok := Sweep[T](half, motion, b); ok && (!found || hit.Fraction < first.Fraction) {
				first, found = hit, true
			}
		}

		return first, found
	}

	if sector, ok := reflex(b); ok {
		for _, half := range sector.halves() {
			if hit, ok := Sweep[T](a, motion, half); ok && (!found || hit.Fraction < first.Fraction) {
				first, found = hit, true
			}
		}

		return first, found
	}

	return minkowskiBetween[T](a, b).sweep(motion.Float())
}

// Raycast returns where the ray first reaches the shape from outside, and false where it does not,
// by the Hit method of the ray naming the kind. The Fraction is in units of Vector. An Origin in
// the shape hits nothing, unless the shape is a Polygon or a Sector past half a turn the ray comes
// back into after leaving it, so a ray reflected where it hit reaches the shape again across a
// notch. A shape of another package is reached as Sweep reaches it, within the tolerance, a touch
// in passing left out.
func Raycast[T Number, S Shape[T]](ray Ray[T], shape S) (Hit[T], bool) {
	switch kind := any(shape).(type) {
	case Circle[T]:
		return ray.HitCircle(kind)
	case Capsule[T]:
		return ray.HitCapsule(kind)
	case Sector[T]:
		return ray.HitSector(kind)
	case Segment[T]:
		return ray.HitSegment(kind)
	case Polygon[T]:
		return ray.HitPolygon(kind)
	case Rectangle[T]:
		return ray.HitRectangle(kind)
	case RegularPolygon[T]:
		return ray.HitRegularPolygon(kind)
	case Box[T]:
		return ray.HitBox(kind)
	case Ellipse[T]:
		return ray.HitEllipse(kind)
	}

	if shape.Contains(ray.Origin) {
		return Hit[T]{}, false
	}

	bounds := shape.Bounds()
	origin := minkowski[T, Shape[T], S]{b: shape, offset: ray.Origin.Float().Vector()}

	return ray.rescale(origin.sweep(ray.reach(bounds.Min, bounds.Max).Vector().Float()))
}

// intersector is a shape with an Intersects method for each of the eight kinds Intersects
// dispatches on, which every shape but Ellipse has. Intersects passes it only the kinds it switches
// on, so a shape of another package with the same methods is not taken for one.
type intersector[T Number] interface {
	Shape[T]
	IntersectsCircle(circle Circle[T]) bool
	IntersectsCapsule(capsule Capsule[T]) bool
	IntersectsSector(sector Sector[T]) bool
	IntersectsSegment(segment Segment[T]) bool
	IntersectsPolygon(polygon Polygon[T]) bool
	IntersectsRectangle(rectangle Rectangle[T]) bool
	IntersectsRegularPolygon(polygon RegularPolygon[T]) bool
	IntersectsBox(box Box[T]) bool
}

// container is a shape with a Contains method for each of the eight kinds Contains dispatches on,
// which every shape with an area but Ellipse has. Contains passes it only the kinds it switches on,
// so a shape of another package with the same methods is not taken for one.
type container[T Number] interface {
	Shape[T]
	ContainsCircle(circle Circle[T]) bool
	ContainsCapsule(capsule Capsule[T]) bool
	ContainsSector(sector Sector[T]) bool
	ContainsSegment(segment Segment[T]) bool
	ContainsPolygon(polygon Polygon[T]) bool
	ContainsRectangle(rectangle Rectangle[T]) bool
	ContainsRegularPolygon(polygon RegularPolygon[T]) bool
	ContainsBox(box Box[T]) bool
}

// collider is a shape with the Collide method for each of the eight kinds Collide dispatches on,
// which every kind Intersects names has. Collide passes it only the kinds it switches on.
type collider[T Number] interface {
	Shape[T]
	CollideCircle(circle Circle[T]) (Contact[T], bool)
	CollideCapsule(capsule Capsule[T]) (Contact[T], bool)
	CollideSector(sector Sector[T]) (Contact[T], bool)
	CollideSegment(segment Segment[T]) (Contact[T], bool)
	CollidePolygon(polygon Polygon[T]) (Contact[T], bool)
	CollideRectangle(rectangle Rectangle[T]) (Contact[T], bool)
	CollideRegularPolygon(polygon RegularPolygon[T]) (Contact[T], bool)
	CollideBox(box Box[T]) (Contact[T], bool)
}

// intersectsKinds reports whether the shapes share a point by the Intersects method of the first
// naming the kind of the second, and any other second shape on the supports.
func intersectsKinds[T Number, A intersector[T], B Shape[T]](a A, b B) bool {
	switch kind := any(b).(type) {
	case Circle[T]:
		return a.IntersectsCircle(kind)
	case Capsule[T]:
		return a.IntersectsCapsule(kind)
	case Sector[T]:
		return a.IntersectsSector(kind)
	case Segment[T]:
		return a.IntersectsSegment(kind)
	case Polygon[T]:
		return a.IntersectsPolygon(kind)
	case Rectangle[T]:
		return a.IntersectsRectangle(kind)
	case RegularPolygon[T]:
		return a.IntersectsRegularPolygon(kind)
	case Box[T]:
		return a.IntersectsBox(kind)
	}

	return intersects[T](a, b)
}

// intersects reports whether the shapes share a point on their supports, a segment and an Ellipse
// by the segment, a circle by its distance to the other, a non-convex Polygon edge by edge and a
// Sector past half a turn by its halves.
func intersects[T Number, A, B Shape[T]](a A, b B) bool {
	if segment, ellipse, ok := eitherSegmentEllipse[T](a, b); ok {
		return segment.IntersectsEllipse(ellipse)
	}

	if isEmpty(a) || isEmpty(b) {
		return false
	}

	if circle, ok := any(a).(Circle[T]); ok {
		return circle.intersectsShape(b)
	}

	if circle, ok := any(b).(Circle[T]); ok {
		return circle.intersectsShape(a)
	}

	if polygon, ok := nonConvex(a); ok {
		return polygon.intersectsSupport(b)
	}

	if polygon, ok := nonConvex(b); ok {
		return polygon.intersectsSupport(a)
	}

	if sector, ok := reflex(a); ok {
		return sector.intersectsHalves(b)
	}

	if sector, ok := reflex(b); ok {
		return sector.intersectsHalves(a)
	}

	return minkowskiBetween[T](a, b).intersects()
}

// containsKinds reports whether the inner shape lies in the outer one by the Contains method of the
// outer naming the kind of the inner, and any other inner shape on the supports.
func containsKinds[T Number, A container[T], B Shape[T]](outer A, inner B) bool {
	switch kind := any(inner).(type) {
	case Circle[T]:
		return outer.ContainsCircle(kind)
	case Capsule[T]:
		return outer.ContainsCapsule(kind)
	case Sector[T]:
		return outer.ContainsSector(kind)
	case Segment[T]:
		return outer.ContainsSegment(kind)
	case Polygon[T]:
		return outer.ContainsPolygon(kind)
	case Rectangle[T]:
		return outer.ContainsRectangle(kind)
	case RegularPolygon[T]:
		return outer.ContainsRegularPolygon(kind)
	case Box[T]:
		return outer.ContainsBox(kind)
	}

	return contains[T](outer, inner)
}

// contains reports whether the inner shape lies in the outer one on their supports, a non-convex
// Polygon and a Sector past half a turn edge by edge and half by half, and an Ellipse holding one
// Equal to it.
func contains[T Number, A, B Shape[T]](outer A, inner B) bool {
	if isEmpty(outer) || isEmpty(inner) {
		return false
	}

	if ellipse, ok := any(outer).(Ellipse[T]); ok {
		if other, ok := any(inner).(Ellipse[T]); ok && ellipse.Equal(other) {
			return true
		}
	}

	if polygon, ok := nonConvex(outer); ok {
		return polygon.containsSupport(inner)
	}

	if sector, ok := reflex(outer); ok {
		return sector.containsSupport(inner)
	}

	return containsSupport[T](outer, inner)
}

// collideKinds returns how the shapes meet by the Collide method of the first naming the kind of
// the second, and any other second shape on the supports.
func collideKinds[T Number, A collider[T], B Shape[T]](a A, b B) (Contact[T], bool) {
	switch kind := any(b).(type) {
	case Circle[T]:
		return a.CollideCircle(kind)
	case Capsule[T]:
		return a.CollideCapsule(kind)
	case Sector[T]:
		return a.CollideSector(kind)
	case Segment[T]:
		return a.CollideSegment(kind)
	case Polygon[T]:
		return a.CollidePolygon(kind)
	case Rectangle[T]:
		return a.CollideRectangle(kind)
	case RegularPolygon[T]:
		return a.CollideRegularPolygon(kind)
	case Box[T]:
		return a.CollideBox(kind)
	}

	return collide[T](a, b, Intersects[T](a, b))
}

// collide returns how the shapes meet on their supports, and false where they do not intersect as
// given: a non-convex Polygon edge by edge, a Sector past half a turn by the deeper of its halves,
// and any other pair on the difference of the two.
func collide[T Number, A, B Shape[T]](a A, b B, intersecting bool) (Contact[T], bool) {
	if !intersecting {
		return Contact[T]{}, false
	}

	first, walkFirst := nonConvex[T](a)
	second, walkSecond := nonConvex[T](b)
	if walkFirst && walkSecond {
		walkFirst = slices.CompareFunc(first.Points, second.Points, Point[T].Compare) <= 0
	}

	var contact Contact[T]

	found := false
	switch {
	case walkFirst:
		contact, found = first.collideSupport(b, false)
	case walkSecond:
		contact, found = second.collideSupport(a, true)
	}

	if found {
		return contact, true
	}

	if sector, ok := reflex[T](a); ok {
		for _, half := range sector.halves() {
			if deeper, ok := collideKinds[T](half, b); ok && (!found || deeper.Depth > contact.Depth) {
				contact, found = deeper, true
			}
		}
	} else if sector, ok := reflex[T](b); ok {
		for _, half := range sector.halves() {
			if deeper, ok := collideKinds[T](half, a); ok && (!found || deeper.Depth > contact.Depth) {
				contact, found = deeper.reverse(half, a), true
			}
		}
	}

	if found {
		return contact, true
	}

	difference := minkowskiBetween[T](a, b)
	normal, depth := difference.depth()

	return Contact[T]{normal, depth, difference.contact(normal)}, true
}

// isEmpty reports whether the shape is a polygon or regular polygon of no vertices, which is
// nowhere though its Support still gives a point.
func isEmpty[T Number](shape Shape[T]) bool {
	switch kind := shape.(type) {
	case Polygon[T]:
		return kind.IsEmpty()
	case RegularPolygon[T]:
		return kind.IsEmpty()
	}

	return false
}

// eitherSegmentEllipse returns the segment and the ellipse where the shapes are one of each, the
// one pair of an Ellipse with a named Intersects method.
func eitherSegmentEllipse[T Number](a, b Shape[T]) (Segment[T], Ellipse[T], bool) {
	if segment, ok := a.(Segment[T]); ok {
		ellipse, ok := b.(Ellipse[T])

		return segment, ellipse, ok
	}

	segment, ok := b.(Segment[T])
	ellipse, isEllipse := a.(Ellipse[T])

	return segment, ellipse, ok && isEllipse
}

// nonConvex returns the shape as a polygon that is not IsConvex, notched, self-crossing or
// enclosing no area, whose Support, that of its hull, would fill it in: a Polygon, or an integer
// RegularPolygon whose rounding dented it, as its Polygon. A float one is convex to within
// rounding, so it is never walked.
func nonConvex[T Number](shape Shape[T]) (Polygon[T], bool) {
	switch kind := shape.(type) {
	case Polygon[T]:
		return kind, !kind.IsConvex()
	case RegularPolygon[T]:
		if IsInteger[T]() && !kind.isConvex() {
			return kind.Polygon(), true
		}
	}

	return Polygon[T]{}, false
}

// reflex returns the shape as a sector past half a turn, whose Support, that of its hull, would
// fill in the notch between its radii.
func reflex[T Number](shape Shape[T]) (Sector[T], bool) {
	sector, ok := shape.(Sector[T])

	return sector, ok && sector.isReflex()
}
