package geom

import (
	"math"
	"slices"
)

// variant is a shape held as the kind it is, so the functions over shapes are compiled once for T
// rather than once for every pair of kinds, and a kind of this package is never boxed. A shape of
// another package, or a pointer to a kind of this one, is held as other, which boxes a value once.
type variant[T Number] struct {
	kind      variantKind
	circle    Circle[T]
	ellipse   Ellipse[T]
	capsule   Capsule[T]
	sector    Sector[T]
	segment   Segment[T]
	polygon   Polygon[T]
	rectangle Rectangle[T]
	regular   RegularPolygon[T]
	box       Box[T]
	other     Shape[T]
}

// variantOf returns the shape held as the kind it is.
func variantOf[T Number, S Shape[T]](shape S) variant[T] {
	switch kind := any(shape).(type) {
	case Circle[T]:
		return variant[T]{kind: variantCircle, circle: kind}
	case Ellipse[T]:
		return variant[T]{kind: variantEllipse, ellipse: kind}
	case Capsule[T]:
		return variant[T]{kind: variantCapsule, capsule: kind}
	case Sector[T]:
		return variant[T]{kind: variantSector, sector: kind}
	case Segment[T]:
		return variant[T]{kind: variantSegment, segment: kind}
	case Polygon[T]:
		return variant[T]{kind: variantPolygon, polygon: kind}
	case Rectangle[T]:
		return variant[T]{kind: variantRectangle, rectangle: kind}
	case RegularPolygon[T]:
		return variant[T]{kind: variantRegularPolygon, regular: kind}
	case Box[T]:
		return variant[T]{kind: variantBox, box: kind}
	}

	return variant[T]{kind: variantOther, other: shape}
}

// Bounds returns the Bounds of the shape held.
func (v *variant[T]) Bounds() Box[T] {
	switch v.kind {
	case variantCircle:
		return v.circle.Bounds()
	case variantEllipse:
		return v.ellipse.Bounds()
	case variantCapsule:
		return v.capsule.Bounds()
	case variantSector:
		return v.sector.Bounds()
	case variantSegment:
		return v.segment.Bounds()
	case variantPolygon:
		return v.polygon.Bounds()
	case variantRectangle:
		return v.rectangle.Bounds()
	case variantRegularPolygon:
		return v.regular.Bounds()
	case variantBox:
		return v.box.Bounds()
	}

	return v.other.Bounds()
}

// DistanceSquaredTo returns the DistanceSquaredTo of the shape held, asked by a circle of any other
// shape, so never of a circle.
func (v *variant[T]) DistanceSquaredTo(point Point[T]) float64 {
	switch v.kind {
	case variantCapsule:
		return v.capsule.DistanceSquaredTo(point)
	case variantSector:
		return v.sector.DistanceSquaredTo(point)
	case variantSegment:
		return v.segment.DistanceSquaredTo(point)
	case variantPolygon:
		return v.polygon.DistanceSquaredTo(point)
	case variantRectangle:
		return v.rectangle.DistanceSquaredTo(point)
	case variantRegularPolygon:
		return v.regular.DistanceSquaredTo(point)
	case variantBox:
		return v.box.DistanceSquaredTo(point)
	case variantEllipse:
		return v.ellipse.DistanceSquaredTo(point)
	}

	return v.other.DistanceSquaredTo(point)
}

// Nearest returns the Nearest of the shape held.
func (v *variant[T]) Nearest(point Point[T]) Point[T] {
	switch v.kind {
	case variantCircle:
		return v.circle.Nearest(point)
	case variantEllipse:
		return v.ellipse.Nearest(point)
	case variantCapsule:
		return v.capsule.Nearest(point)
	case variantSector:
		return v.sector.Nearest(point)
	case variantSegment:
		return v.segment.Nearest(point)
	case variantPolygon:
		return v.polygon.Nearest(point)
	case variantRectangle:
		return v.rectangle.Nearest(point)
	case variantRegularPolygon:
		return v.regular.Nearest(point)
	case variantBox:
		return v.box.Nearest(point)
	}

	return v.other.Nearest(point)
}

// Contains reports the Contains of the shape held, asked of a shape of another package alone, which
// no Intersects method names.
func (v *variant[T]) Contains(point Point[T]) bool {
	return v.other.Contains(point)
}

// Support returns the Support of the shape held.
func (v *variant[T]) Support(direction Vector[float64]) Point[float64] {
	switch v.kind {
	case variantCircle:
		return v.circle.Support(direction)
	case variantEllipse:
		return v.ellipse.Support(direction)
	case variantCapsule:
		return v.capsule.Support(direction)
	case variantSector:
		return v.sector.Support(direction)
	case variantSegment:
		return v.segment.Support(direction)
	case variantPolygon:
		return v.polygon.Support(direction)
	case variantRectangle:
		return v.rectangle.Support(direction)
	case variantRegularPolygon:
		return v.regular.Support(direction)
	case variantBox:
		return v.box.Support(direction)
	}

	return v.other.Support(direction)
}

// containsKinds reports whether the inner shape lies in the outer one by the Contains method of the
// outer naming the kind of the inner, and any other inner shape on the supports.
func containsKinds[T Number, A container[T], B Shape[T]](outer A, inner B) bool {
	switch kind := any(inner).(type) {
	case Circle[T]:
		return outer.ContainsCircle(kind)
	case Ellipse[T]:
		return outer.ContainsEllipse(kind)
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

	first, second := variantOf[T](outer), variantOf[T](inner)

	return first.containsAny(&second)
}

// intersectsKinds reports whether the shapes share a point by the Intersects method of the first
// naming the kind of the second, and any other second shape on the supports.
func intersectsKinds[T Number, A intersector[T], B Shape[T]](a A, b B) bool {
	switch kind := any(b).(type) {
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
	case Polygon[T]:
		return a.IntersectsPolygon(kind)
	case Rectangle[T]:
		return a.IntersectsRectangle(kind)
	case RegularPolygon[T]:
		return a.IntersectsRegularPolygon(kind)
	case Box[T]:
		return a.IntersectsBox(kind)
	}

	first, second := variantOf[T](a), variantOf[T](b)

	return first.intersectsAny(&second)
}

// collideKinds returns how the shapes meet by the Collide method of the first naming the kind of
// the second, and any other second shape on the supports.
func collideKinds[T Number, A collider[T], B Shape[T]](a A, b B) (Contact[T], bool) {
	switch kind := any(b).(type) {
	case Circle[T]:
		return a.CollideCircle(kind)
	case Ellipse[T]:
		return a.CollideEllipse(kind)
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

// distanceSquared returns the square of Distance between the shape held and the other one. Two
// of a kind with a distance of their own are measured by it before they are held, but for the
// halves of a Sector and the edges of a Polygon, which meet their own kind here.
func (v *variant[T]) distanceSquared(other *variant[T]) float64 {
	if v.kind == other.kind {
		switch v.kind {
		case variantSector:
			return v.sector.DistanceSquaredToSector(other.sector)
		case variantSegment:
			return v.segment.DistanceSquaredToSegment(other.segment)
		}
	}

	if v.intersects(other) {
		return 0
	}

	if v.isEmpty() || other.isEmpty() {
		return math.Inf(1)
	}

	if v.kind == variantCircle {
		return v.circle.distanceSquaredToShape(other)
	}

	if other.kind == variantCircle {
		return other.circle.distanceSquaredToShape(v)
	}

	if polygon, ok := v.nonConvex(); ok {
		return polygon.distanceSquaredSupport(other)
	}

	if polygon, ok := other.nonConvex(); ok {
		return polygon.distanceSquaredSupport(v)
	}

	if sector, ok := v.reflex(); ok {
		return sector.distanceSquaredHalves(other)
	}

	if sector, ok := other.reflex(); ok {
		return sector.distanceSquaredHalves(v)
	}

	difference := minkowskiBetween(v, other)

	return difference.nearest(difference.precision(), difference.tolerance()).point.LengthSquared()
}

// nearest returns the points of Nearest between the shape held and the other one.
func (v *variant[T]) nearest(other *variant[T]) (Point[T], Point[T]) {
	if v.isEmpty() || other.isEmpty() {
		return Point[T]{}, Point[T]{}
	}

	intersects := v.intersects(other)

	if v.kind == variantCircle {
		return v.circle.nearestShape(other, intersects)
	}

	if other.kind == variantCircle {
		second, first := other.circle.nearestShape(v, intersects)

		return first, second
	}

	if polygon, ok := v.nonConvex(); ok {
		return polygon.nearestSupport(other, intersects)
	}

	if polygon, ok := other.nonConvex(); ok {
		second, first := polygon.nearestSupport(v, intersects)

		return first, second
	}

	if sector, ok := v.reflex(); ok {
		halves := sector.halves()
		first, second := variantOf[T](halves[0]), variantOf[T](halves[1])
		if second.distanceSquared(other) < first.distanceSquared(other) {
			return second.nearest(other)
		}

		return first.nearest(other)
	}

	if _, ok := other.reflex(); ok {
		second, first := other.nearest(v)

		return first, second
	}

	difference := minkowskiBetween(v, other)
	nearest := difference.nearest(difference.precision(), difference.tolerance())
	if intersects {
		point := nearest.from.Cast[T]()

		return point, point
	}

	return nearest.from.Add(nearest.point).Cast[T](), nearest.from.Cast[T]()
}

// containsAny reports whether the inner shape lies in the shape held on their supports, a
// non-convex Polygon and a Sector past half a turn edge by edge and half by half, and an Ellipse
// holding one Equal to it.
func (v *variant[T]) containsAny(inner *variant[T]) bool {
	if v.isEmpty() || inner.isEmpty() {
		return false
	}

	if v.kind == variantEllipse && inner.kind == variantEllipse && v.ellipse.Equal(inner.ellipse) {
		return true
	}

	if polygon, ok := v.nonConvex(); ok {
		return polygon.containsSupport(inner)
	}

	if sector, ok := v.reflex(); ok {
		return sector.containsSupport(inner)
	}

	return containsSupport(v, inner)
}

// intersects reports whether the shape held and the other one share a point, by the Intersects
// method of the shape held naming the kind of the other where it has one, and on the supports
// otherwise.
func (v *variant[T]) intersects(other *variant[T]) bool {
	switch v.kind {
	case variantCircle:
		return intersectsHeld(v.circle, v, other)
	case variantEllipse:
		return intersectsHeld(v.ellipse, v, other)
	case variantCapsule:
		return intersectsHeld(v.capsule, v, other)
	case variantSector:
		return intersectsHeld(v.sector, v, other)
	case variantSegment:
		return intersectsHeld(v.segment, v, other)
	case variantPolygon:
		return intersectsHeld(v.polygon, v, other)
	case variantRectangle:
		return intersectsHeld(v.rectangle, v, other)
	case variantRegularPolygon:
		return intersectsHeld(v.regular, v, other)
	case variantBox:
		return intersectsHeld(v.box, v, other)
	}

	return v.intersectsAny(other)
}

// intersectsHeld is intersectsKinds for a second shape held: the Intersects method of the first
// naming the kind of the second, and any other second shape on the supports of the first as held.
func intersectsHeld[T Number, A intersector[T]](a A, held, other *variant[T]) bool {
	switch other.kind {
	case variantCircle:
		return a.IntersectsCircle(other.circle)
	case variantEllipse:
		return a.IntersectsEllipse(other.ellipse)
	case variantCapsule:
		return a.IntersectsCapsule(other.capsule)
	case variantSector:
		return a.IntersectsSector(other.sector)
	case variantSegment:
		return a.IntersectsSegment(other.segment)
	case variantPolygon:
		return a.IntersectsPolygon(other.polygon)
	case variantRectangle:
		return a.IntersectsRectangle(other.rectangle)
	case variantRegularPolygon:
		return a.IntersectsRegularPolygon(other.regular)
	case variantBox:
		return a.IntersectsBox(other.box)
	}

	return held.intersectsAny(other)
}

// intersectsAny reports whether the shape held and the other one share a point on their supports,
// a circle by its distance to the other, a non-convex Polygon edge by edge and a Sector past half a
// turn by its halves.
func (v *variant[T]) intersectsAny(other *variant[T]) bool {
	if v.isEmpty() || other.isEmpty() {
		return false
	}

	if v.kind == variantCircle {
		return v.circle.intersectsShape(other)
	}

	if other.kind == variantCircle {
		return other.circle.intersectsShape(v)
	}

	if polygon, ok := v.nonConvex(); ok {
		return polygon.intersectsSupport(other)
	}

	if polygon, ok := other.nonConvex(); ok {
		return polygon.intersectsSupport(v)
	}

	if sector, ok := v.reflex(); ok {
		return sector.intersectsHalves(other)
	}

	if sector, ok := other.reflex(); ok {
		return sector.intersectsHalves(v)
	}

	return minkowskiBetween(v, other).intersects()
}

// collide returns how the shapes meet on their supports, held as variants, and false where they do
// not intersect as given, so the Collide methods of pairs with no closed form share one walk.
func collide[T Number, A, B Shape[T]](a A, b B, intersecting bool) (Contact[T], bool) {
	first, second := variantOf[T](a), variantOf[T](b)

	return first.collideAny(&second, intersecting)
}

// intersect reports whether the shapes share a point on their supports, held as variants, so the
// Intersects methods of pairs with no closed form share one walk.
func intersect[T Number, A, B Shape[T]](a A, b B) bool {
	first, second := variantOf[T](a), variantOf[T](b)

	return first.intersectsAny(&second)
}

// contain reports whether the inner shape lies in the outer one on their supports, held as
// variants, so the Contains methods of pairs with no closed form share one walk.
func contain[T Number, A, B Shape[T]](outer A, inner B) bool {
	first, second := variantOf[T](outer), variantOf[T](inner)

	return first.containsAny(&second)
}

// collideHeld is collideKinds for a second shape held: the Collide method of the first naming the
// kind of the second, and any other second shape on the supports of the first as held.
func collideHeld[T Number, A collider[T]](a A, held, other *variant[T]) (Contact[T], bool) {
	switch other.kind {
	case variantCircle:
		return a.CollideCircle(other.circle)
	case variantEllipse:
		return a.CollideEllipse(other.ellipse)
	case variantCapsule:
		return a.CollideCapsule(other.capsule)
	case variantSector:
		return a.CollideSector(other.sector)
	case variantSegment:
		return a.CollideSegment(other.segment)
	case variantPolygon:
		return a.CollidePolygon(other.polygon)
	case variantRectangle:
		return a.CollideRectangle(other.rectangle)
	case variantRegularPolygon:
		return a.CollideRegularPolygon(other.regular)
	case variantBox:
		return a.CollideBox(other.box)
	}

	return held.collideAny(other, held.intersects(other))
}

// collideAny returns how the shape held and the other one meet on their supports, and false where
// they do not intersect as given: a non-convex Polygon edge by edge, a Sector past half a turn by
// the deeper of its halves, and any other pair on the difference of the two.
func (v *variant[T]) collideAny(other *variant[T], intersecting bool) (Contact[T], bool) {
	if !intersecting {
		return Contact[T]{}, false
	}

	first, walkFirst := v.nonConvex()
	second, walkSecond := other.nonConvex()
	if walkFirst && walkSecond {
		walkFirst = slices.CompareFunc(first.Points, second.Points, Point[T].Compare) <= 0
	}

	var (
		contact Contact[T]
		held    variant[T]
	)

	found := false
	switch {
	case walkFirst:
		contact, found = first.collideSupport(other, false)
	case walkSecond:
		contact, found = second.collideSupport(v, true)
	}

	if found {
		return contact, true
	}

	if sector, ok := v.reflex(); ok {
		for _, half := range sector.halves() {
			held = variantOf[T](half)
			if deeper, ok := collideHeld(half, &held, other); ok && (!found || deeper.Depth > contact.Depth) {
				contact, found = deeper, true
			}
		}
	} else if sector, ok := other.reflex(); ok {
		for _, half := range sector.halves() {
			held = variantOf[T](half)
			if deeper, ok := collideHeld(half, &held, v); ok && (!found || deeper.Depth > contact.Depth) {
				contact, found = deeper.reverse(&held, v), true
			}
		}
	}

	if found {
		return contact, true
	}

	difference := minkowskiBetween(v, other)
	normal, depth := difference.depth()

	return Contact[T]{normal, depth, difference.contact(normal)}, true
}

// sweep returns where the shape held first touches the other one while it moves by the motion, a
// non-convex Polygon edge by edge and a Sector past half a turn by its halves.
func (v *variant[T]) sweep(motion Vector[float64], other *variant[T]) (Hit[T], bool) {
	var (
		first Hit[T]
		held  variant[T]
	)

	found := false
	if v.intersects(other) || v.isEmpty() || other.isEmpty() {
		return first, false
	}

	if polygon, ok := v.nonConvex(); ok {
		for edge := range polygon.Edges() {
			held = variantOf[T](edge)
			if hit, ok := held.sweep(motion, other); ok && (!found || hit.Fraction < first.Fraction) {
				first, found = hit, true
			}
		}

		return first, found
	}

	if polygon, ok := other.nonConvex(); ok {
		for edge := range polygon.Edges() {
			held = variantOf[T](edge)
			if hit, ok := v.sweep(motion, &held); ok && (!found || hit.Fraction < first.Fraction) {
				first, found = hit, true
			}
		}

		return first, found
	}

	if sector, ok := v.reflex(); ok {
		for _, half := range sector.halves() {
			held = variantOf[T](half)
			if hit, ok := held.sweep(motion, other); ok && (!found || hit.Fraction < first.Fraction) {
				first, found = hit, true
			}
		}

		return first, found
	}

	if sector, ok := other.reflex(); ok {
		for _, half := range sector.halves() {
			held = variantOf[T](half)
			if hit, ok := v.sweep(motion, &held); ok && (!found || hit.Fraction < first.Fraction) {
				first, found = hit, true
			}
		}

		return first, found
	}

	switch {
	case v.kind == variantCircle && other.growsByCircle():
		return other.sweptByCircle(v.circle, motion, false)
	case other.kind == variantCircle && v.growsByCircle():
		return v.sweptByCircle(other.circle, motion, true)
	case v.kind == variantBox && other.kind == variantBox:
		return other.box.sweptByBox(v.box, motion)
	}

	return minkowskiBetween(v, other).sweep(motion)
}

// growsByCircle reports whether the shape held, grown by the radius of a circle, is a shape a path
// is cast at in closed form: a circle, capsule, segment, rectangle or box.
func (v *variant[T]) growsByCircle() bool {
	switch v.kind {
	case variantCircle, variantCapsule, variantSegment, variantRectangle, variantBox:
		return true
	}

	return false
}

// sweptByCircle returns where the circle moving by the motion first touches the shape held, one
// growsByCircle names: the path of the center cast at the shape grown by the radius, so the point
// touched is the one reached less the radius along the normal. Where the circle is the second
// shape, the shape held moves and the circle is swept the other way, its normal turned round and
// the point, of the circle now, carried on by the motion made, rounded once.
func (v *variant[T]) sweptByCircle(circle Circle[T], motion Vector[float64], second bool) (Hit[T], bool) {
	if second {
		motion = motion.Negate()
	}

	radius := float64(circle.Radius)
	hit, ok := v.hitGrown(circle.Center, motion, radius)
	if !ok {
		return Hit[T]{}, false
	}

	point := hit.Point.Add(hit.Normal.Multiply(-radius))
	if second {
		return Hit[T]{point.Add(motion.Multiply(-hit.Fraction)).Cast[T](), hit.Normal.Negate(), hit.Fraction}, true
	}

	return Hit[T]{point.Cast[T](), hit.Normal, hit.Fraction}, true
}

// hitGrown returns where the path of the point moving by the motion first reaches the shape held
// grown by the radius: a circle and a capsule of the summed radius, a segment as the capsule about
// it, and a rectangle or a box with its corners rounded.
func (v *variant[T]) hitGrown(point Point[T], motion Vector[float64], radius float64) (Hit[float64], bool) {
	start := point.Float()
	path := Segment[float64]{start, start.Add(motion)}

	switch v.kind {
	case variantCircle:
		return path.HitCircle(Circle[float64]{v.circle.Center.Float(), float64(v.circle.Radius) + radius})
	case variantCapsule:
		return path.HitCapsule(Capsule[float64]{v.capsule.Segment.Float(), float64(v.capsule.Radius) + radius})
	case variantSegment:
		return path.HitCapsule(Capsule[float64]{v.segment.Float(), radius})
	case variantRectangle:
		return v.rectangle.hitRounded(point, motion, radius)
	}

	return v.box.hitRounded(path, radius)
}

// isEmpty reports whether the shape held is a polygon or regular polygon of no vertices, which is
// nowhere though its Support still gives a point.
func (v *variant[T]) isEmpty() bool {
	switch v.kind {
	case variantPolygon:
		return v.polygon.IsEmpty()
	case variantRegularPolygon:
		return v.regular.IsEmpty()
	}

	return false
}

// nonConvex returns the shape held as a polygon that is not IsConvex, notched, self-crossing or
// enclosing no area, whose Support, that of its hull, would fill it in: a Polygon, or an integer
// RegularPolygon whose rounding dented it, as its Polygon. A float one is convex to within
// rounding, so it is never walked.
func (v *variant[T]) nonConvex() (Polygon[T], bool) {
	switch v.kind {
	case variantPolygon:
		return v.polygon, !v.polygon.IsConvex()
	case variantRegularPolygon:
		if IsInteger[T]() && !v.regular.isConvex() {
			return v.regular.Polygon(), true
		}
	}

	return Polygon[T]{}, false
}

// reflex returns the shape held as a sector past half a turn, whose Support, that of its hull,
// would fill in the notch between its radii.
func (v *variant[T]) reflex() (Sector[T], bool) {
	return v.sector, v.kind == variantSector && v.sector.isReflex()
}

// intersector is a shape with an Intersects method for each of the nine kinds Intersects
// dispatches on, which every shape of the package has.
type intersector[T Number] interface {
	Shape[T]
	IntersectsCircle(circle Circle[T]) bool
	IntersectsEllipse(ellipse Ellipse[T]) bool
	IntersectsCapsule(capsule Capsule[T]) bool
	IntersectsSector(sector Sector[T]) bool
	IntersectsSegment(segment Segment[T]) bool
	IntersectsPolygon(polygon Polygon[T]) bool
	IntersectsRectangle(rectangle Rectangle[T]) bool
	IntersectsRegularPolygon(polygon RegularPolygon[T]) bool
	IntersectsBox(box Box[T]) bool
}

// container is a shape with a Contains method for each of the nine kinds Contains dispatches on,
// which every shape with an area has.
type container[T Number] interface {
	Shape[T]
	ContainsCircle(circle Circle[T]) bool
	ContainsEllipse(ellipse Ellipse[T]) bool
	ContainsCapsule(capsule Capsule[T]) bool
	ContainsSector(sector Sector[T]) bool
	ContainsSegment(segment Segment[T]) bool
	ContainsPolygon(polygon Polygon[T]) bool
	ContainsRectangle(rectangle Rectangle[T]) bool
	ContainsRegularPolygon(polygon RegularPolygon[T]) bool
	ContainsBox(box Box[T]) bool
}

// collider is a shape with the Collide method for each of the nine kinds Collide dispatches on,
// which every kind Intersects names has.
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

// variantKind is the kind of shape a variant holds.
type variantKind int

const (
	variantOther variantKind = iota
	variantCircle
	variantEllipse
	variantCapsule
	variantSector
	variantSegment
	variantPolygon
	variantRectangle
	variantRegularPolygon
	variantBox
)
