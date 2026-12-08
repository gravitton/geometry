package geom

import "math"

// Shape is a bounded region: Circle, Ellipse, Capsule, Sector, Segment, Polygon, Rectangle,
// RegularPolygon and Box. Bounds is the axis-aligned bounding box, Contains is closed, DistanceTo
// is zero exactly where Contains holds and DistanceSquaredTo is its square, Nearest is the point
// DistanceTo measures to, the point itself inside, and Support is a point farthest along a
// direction of any length.
//
// Contains, Intersects, Distance, Nearest, Collide and Sweep take any two shapes, and Raycast a ray
// and one. Contains, Intersects and Collide decide a pair of this package's kinds by the method of
// the first naming the second, and Intersects, Distance and Nearest take a Circle against any other
// shape by the distance of that shape to its center. A shape of another package, and what no named
// method measures in closed form, is known by its Support, which sees a shape as convex, so a
// non-convex Polygon, and an integer RegularPolygon its rounding dented, is taken edge by edge and
// a Sector past half a turn as its two halves. Such a pair is measured in float64, two shapes
// touching within the tolerance may answer either way, and for an integer T only outlines meeting
// on the lattice touch. An empty polygon, here and in the
// functions that take shapes, is a Polygon or a RegularPolygon of no vertices.
//
// The functions take the shapes as type parameters, so a shape of this package given as its own
// type is never boxed: none of them allocates but for a dented RegularPolygon, and a shape of
// another package given as a value, boxed once.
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

	first, second := variantOf[T](a), variantOf[T](b)

	return first.distanceSquared(&second)
}

// Nearest returns the points Distance is measured between: the point of the first shape nearest the
// second, then the point of the second nearest the first. Shapes that intersect give one shared
// point twice, and where the nearest points are not single, as with two parallel sides, one pair is
// returned, which may differ with the shapes swapped. An empty polygon gives two zero points.
//
// Apart from a Circle, the pair is found by supports to within the tolerance, so it can differ by
// that much from a Distance measured in closed form.
func Nearest[T Number, A, B Shape[T]](a A, b B) (Point[T], Point[T]) {
	first, second := variantOf[T](a), variantOf[T](b)

	return first.nearest(&second)
}

// Contains reports whether the inner shape lies entirely in the outer one, and false where either
// is an empty polygon.
//
// Where both shapes are kinds of this package, the Contains method of the outer naming the inner
// decides. A shape of another package on either side is decided by the supports, as are the pairs
// the Ellipse methods name as within the tolerance, so a shape touching the other from inside may
// answer either way. A
// round shape that nears the boundary of the other all the way round is taken not to lie in it: an
// Ellipse holds one Equal to it, but not one a little smaller or the same ellipse turned by a half
// turn, and shapes clear of each other by a small part of their size are decided correctly. A shape
// in the notch of a non-convex Polygon or of a Sector past half a turn is not held.
func Contains[T Number, A, B Shape[T]](outer A, inner B) bool {
	switch kind := any(outer).(type) {
	case Circle[T]:
		return containsKinds[T](kind, inner)
	case Ellipse[T]:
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

	first, second := variantOf[T](outer), variantOf[T](inner)

	return first.containsAny(&second)
}

// Intersects reports whether the shapes share a point. An empty polygon intersects nothing, and the
// notch of a non-convex Polygon or of a Sector past half a turn is not filled in. A pointer to a
// shape of this package counts as a shape of another package.
func Intersects[T Number, A, B Shape[T]](a A, b B) bool {
	switch kind := any(a).(type) {
	case Circle[T]:
		return intersectsKinds[T](kind, b)
	case Ellipse[T]:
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

	first, second := variantOf[T](a), variantOf[T](b)

	return first.intersectsAny(&second)
}

// Collide returns how two intersecting shapes meet, and false where Intersects does not hold: the
// unit normal from the second shape toward the first, the depth along it, and the points of the
// second shape they meet at. Shapes that only touch have a normal and no depth, and two single
// points have neither. The points are the two ends of the shared stretch where both sides are flat,
// a side within a thousandth of a radian of facing the normal counting as flat, and one point
// otherwise. Swapping the shapes gives the opposite normal and the same depth, except for a shape
// in the very middle of another.
//
// A Circle meets a Circle, a Capsule, a Segment, a Rectangle, a Box or a Polygon convex by
// IsConvex, and a Box meets a Box, in either order, exactly to the rounding of the arithmetic. The
// normal and depth of other pairs are measured on the supports to within the tolerance. A shape
// deep within another has many ways out of nearly one length, and one is returned: of equally short
// ways the one nearest the X axis, and in the very middle of a shape either of two opposite ones.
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
	case Ellipse[T]:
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
// The fraction is that of the touch to within the tolerance, which for an integer T is that of
// float64, and a motion along a side that never closes on it reaches nothing. Where two sides meet
// flat, the point is one point of the contact. A non-convex Polygon is swept edge by edge, a Sector
// past half a turn as its two halves, and an empty polygon reaches and is reached by nothing.
func Sweep[T Number, A, B Shape[T]](a A, motion Vector[T], b B) (Hit[T], bool) {
	if hit, ok, decided := sweepKinds[T](a, motion.Float(), b); decided {
		return hit, ok
	}

	first, second := variantOf[T](a), variantOf[T](b)

	return first.sweep(motion.Float(), &second)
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
	case Ellipse[T]:
		return ray.HitEllipse(kind)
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
	}

	if shape.Contains(ray.Origin) {
		return Hit[T]{}, false
	}

	bounds, held := shape.Bounds(), variantOf[T](shape)
	origin := minkowski[T]{b: &held, offset: ray.Origin.Float().Vector()}

	return ray.rescale(origin.sweep(ray.reach(bounds.Min, bounds.Max).Vector().Float()))
}
