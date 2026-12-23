package geom

import (
	"iter"
	"math"
)

// Box is an axis-aligned box between a minimum and a maximum corner.
//
// Min is never past Max on either axis: the constructors order the corners. A box with Min past Max
// written as a struct literal or decoded from JSON gives no meaningful answers until Canonical
// repairs it. For integer T a box of width w spans w+1 lattice columns from Min to Max inclusive,
// while the image.Rectangle of its Rectangle is half-open and spans w pixels.
type Box[T Number] struct {
	Min Point[T] `json:"a"`
	Max Point[T] `json:"b"`
}

// Bx is shorthand for Box{min, max} between the opposite corners a and b, in either order, each
// axis ordered.
func Bx[T Number](a, b Point[T]) Box[T] {
	return Box[T]{Point[T]{min(a.X, b.X), min(a.Y, b.Y)}, Point[T]{max(a.X, b.X), max(a.Y, b.Y)}}
}

// BoxFromCenter returns the box of the size, taken absolute, with its Center at the point. For
// integer T an odd extent keeps the center nearer Min.
func BoxFromCenter[T Number](center Point[T], size Size[T]) Box[T] {
	return BoxFromSize(size).MoveTo(center)
}

// BoxFromMin returns the box with its min corner at a and the size. A negative extent measures the
// other way, so a is then a corner but not the minimum one.
func BoxFromMin[T Number](a Point[T], size Size[T]) Box[T] {
	return BoxFromMinMax(a, a.Add(size.Vector()))
}

// BoxFromMax returns the box with its max corner at b and the size. A negative extent measures the
// other way, so b is then a corner but not the maximum one.
func BoxFromMax[T Number](b Point[T], size Size[T]) Box[T] {
	return BoxFromMinMax(b.Add(size.Vector().Negate()), b)
}

// BoxFromMinMax returns the box between the opposite corners a and b, in either order.
func BoxFromMinMax[T Number](a, b Point[T]) Box[T] {
	return Bx(a, b)
}

// BoxFromSize returns the box with its min corner at the origin and the size. A negative extent
// measures the other way, so the origin is then a corner but not the minimum one.
func BoxFromSize[T Number](size Size[T]) Box[T] {
	w, h := size.XY()

	return Box[T]{Point[T]{min(w, 0), min(h, 0)}, Point[T]{max(w, 0), max(h, 0)}}
}

// Width returns the extent from Min to Max along X.
func (b Box[T]) Width() T {
	return b.Max.X - b.Min.X
}

// Height returns the extent from Min to Max along Y.
func (b Box[T]) Height() T {
	return b.Max.Y - b.Min.Y
}

// Size returns the width and height.
func (b Box[T]) Size() Size[T] {
	return Size[T]{b.Width(), b.Height()}
}

// Anchor returns the point of the boundary in the direction from the center: a corner for a
// diagonal, the midpoint of an edge for a cardinal, and the Center for DirectionNone. Top is the
// side of Min.Y, as drawn on a screen with Y pointing down.
func (b Box[T]) Anchor(direction Direction) Point[T] {
	center := b.Center()

	switch direction.normalize() {
	case TopLeft:
		return b.Min
	case Top:
		return Point[T]{center.X, b.Min.Y}
	case TopRight:
		return Point[T]{b.Max.X, b.Min.Y}
	case Right:
		return Point[T]{b.Max.X, center.Y}
	case BottomRight:
		return b.Max
	case Bottom:
		return Point[T]{center.X, b.Max.Y}
	case BottomLeft:
		return Point[T]{b.Min.X, b.Max.Y}
	case Left:
		return Point[T]{b.Min.X, center.Y}
	default:
		return center
	}
}

// Vertices returns an iterator over the corners from Min, clockwise as drawn on a screen with Y
// pointing down.
func (b Box[T]) Vertices() iter.Seq[Point[T]] {
	return func(yield func(Point[T]) bool) {
		for _, corner := range b.corners() {
			if !yield(corner) {
				return
			}
		}
	}
}

// Edges returns an iterator over the edges in the order of Vertices, each from a corner to the next
// and the last closing back to Min. Segment.Normal of an edge points inward.
func (b Box[T]) Edges() iter.Seq[Segment[T]] {
	return func(yield func(Segment[T]) bool) {
		corners := b.corners()

		edgesOf(corners[:])(yield)
	}
}

// Center returns the point halfway from Min to Max. For integer T half the size truncates toward
// Min, so the Rectangle of the box keeps its corners.
func (b Box[T]) Center() Point[T] {
	return Point[T]{b.Min.X + (b.Max.X-b.Min.X)/2, b.Min.Y + (b.Max.Y-b.Min.Y)/2}
}

// Centroid returns the Center.
func (b Box[T]) Centroid() Point[T] {
	return b.Center()
}

// Area returns the area (w·h).
func (b Box[T]) Area() float64 {
	return float64(b.Width()) * float64(b.Height())
}

// Perimeter returns the perimeter (2·(w+h)).
func (b Box[T]) Perimeter() T {
	return b.Size().Perimeter()
}

// Inertia returns the polar second moment of area about the center (w·h·(w²+h²)/12), the rotational
// inertia of the box at unit density.
func (b Box[T]) Inertia() float64 {
	w, h := b.Size().Float().XY()

	return w * h * (float64(w*w) + float64(h*h)) / 12
}

// AspectRatio returns the width divided by the height, and zero for a zero height.
func (b Box[T]) AspectRatio() float64 {
	return b.Size().AspectRatio()
}

// Bounds returns the box itself.
func (b Box[T]) Bounds() Box[T] {
	return b
}

// BoundingCircle returns the circle about Center through the farthest corner, the smallest
// enclosing the box. For integer T the radius is rounded up from the truncated center, so it still
// contains all four corners.
func (b Box[T]) BoundingCircle() Circle[T] {
	center := b.Center()
	midpoint := center.Float()
	reach := max(midpoint.DistanceSquaredTo(b.Min.Float()), midpoint.DistanceSquaredTo(b.Max.Float()))

	return Circle[T]{center, castUp[T](math.Sqrt(reach))}
}

// magnitude returns the largest absolute coordinate of the corners, the magnitude the tolerance of
// a comparison with the box is taken from.
func (b Box[T]) magnitude() float64 {
	return max(b.Min.magnitude(), b.Max.magnitude())
}

// corners returns the vertices as an array in the order of Vertices: the exact corners every
// outline pair of the box reads, where its Rectangle would place them an ulp off for float T.
func (b Box[T]) corners() [4]Point[T] {
	return [4]Point[T]{b.Min, {b.Max.X, b.Min.Y}, b.Max, {b.Min.X, b.Max.Y}}
}

// Translate returns the box moved by the vector.
func (b Box[T]) Translate(vector Vector[T]) Box[T] {
	return Box[T]{b.Min.Add(vector), b.Max.Add(vector)}
}

// MoveTo returns the box with its Center at the point. For integer T an odd extent keeps the center
// nearer Min.
func (b Box[T]) MoveTo(point Point[T]) Box[T] {
	return b.Translate(point.Subtract(b.Center()))
}

// AlignTo returns the box moved so that its Anchor in the direction lies at the point.
func (b Box[T]) AlignTo(direction Direction, point Point[T]) Box[T] {
	return b.Translate(point.Subtract(b.Anchor(direction)))
}

// Clamp returns the box moved by the least distance that brings it within the given one, the
// receiver when it already lies within. On an axis along which it is the larger, it is centered on
// the given box instead.
func (b Box[T]) Clamp(box Box[T]) Box[T] {
	return b.Translate(b.clampOffset(box))
}

// Scale returns the box with its size scaled by the factor about its Center, taken absolute.
func (b Box[T]) Scale(factor float64) Box[T] {
	return b.Resize(b.Size().Scale(factor))
}

// ScaleXY returns the box with its size scaled by the factors about its Center, taken absolute.
func (b Box[T]) ScaleXY(factorX, factorY float64) Box[T] {
	return b.Resize(b.Size().ScaleXY(factorX, factorY))
}

// Unscale returns the box with its size divided by the factor about its Center, taken absolute. It
// panics for a zero factor.
func (b Box[T]) Unscale(factor float64) Box[T] {
	return b.Resize(b.Size().Unscale(factor))
}

// UnscaleXY returns the box with its size divided by the factors about its Center, taken absolute.
// It panics for a zero factor.
func (b Box[T]) UnscaleXY(factorX, factorY float64) Box[T] {
	return b.Resize(b.Size().UnscaleXY(factorX, factorY))
}

// Resize returns the box with the size about its Center, taken absolute. For integer T the corners
// are those of its Rectangle resized, so an odd extent keeps the center nearer Min.
func (b Box[T]) Resize(size Size[T]) Box[T] {
	size = size.Abs()
	w, h := b.Size().XY()
	a := Point[T]{b.Min.X + (w/2 - size.Width/2), b.Min.Y + (h/2 - size.Height/2)}

	return Box[T]{a, Point[T]{b.Max.X + ((size.Width - size.Width/2) - (w - w/2)), b.Max.Y + ((size.Height - size.Height/2) - (h - h/2))}}
}

// Grow returns the box with each extent increased by the amount, clamped at zero, so each side
// moves out by half of it; a negative amount shrinks it. For integer T an odd amount moves one side
// a unit farther than the other; Outset moves a side by a whole amount, every one with PadU, as a
// circle grows.
func (b Box[T]) Grow(amount T) Box[T] {
	return b.Resize(b.Size().Grow(amount).AtLeastZero())
}

// GrowXY returns the box with its extents increased by the amounts, clamped at zero; a negative
// amount shrinks that extent. For integer T an odd amount moves one side a unit farther than the
// other.
func (b Box[T]) GrowXY(amountX, amountY T) Box[T] {
	return b.Resize(b.Size().GrowXY(amountX, amountY).AtLeastZero())
}

// Shrink returns the box with each extent decreased by the amount, clamped at zero, so each side
// moves in by half of it until that extent collapses onto its Center; a negative amount grows it.
// For integer T an odd amount moves one side a unit farther than the other; Inset moves a side by a
// whole amount, every one with PadU, as a circle shrinks.
func (b Box[T]) Shrink(amount T) Box[T] {
	return b.Resize(b.Size().Shrink(amount).AtLeastZero())
}

// ShrinkXY returns the box with its extents decreased by the amounts, clamped at zero; a negative
// amount grows that extent. For integer T an odd amount moves one side a unit farther than the
// other.
func (b Box[T]) ShrinkXY(amountX, amountY T) Box[T] {
	return b.Resize(b.Size().ShrinkXY(amountX, amountY).AtLeastZero())
}

// Inset returns the box with each edge moved in by its padding. An edge pushed past its opposite
// stops there, so too much Left collapses the box onto its right edge; where both paddings of an
// axis over-run, Left and Top win. A negative padding moves the edge out.
func (b Box[T]) Inset(padding Padding[T]) Box[T] {
	a := Point[T]{min(b.Min.X+padding.Left, b.Max.X), min(b.Min.Y+padding.Top, b.Max.Y)}

	return Box[T]{a, Point[T]{max(b.Max.X-padding.Right, a.X), max(b.Max.Y-padding.Bottom, a.Y)}}
}

// Outset returns the box with each edge moved out by its padding, the inverse of Inset while
// nothing was clamped.
func (b Box[T]) Outset(padding Padding[T]) Box[T] {
	return b.Inset(padding.Negate())
}

// Lerp returns the box interpolated toward the given one, both corners together, and extrapolated
// outside [0, 1]. The corners are ordered again, so an extrapolation never turns the box inside
// out.
func (b Box[T]) Lerp(box Box[T], t float64) Box[T] {
	return Box[T]{b.Min.Lerp(box.Min, t), b.Max.Lerp(box.Max, t)}.Canonical()
}

// Canonical returns the box with its corners ordered on each axis, the receiver when they already
// are.
func (b Box[T]) Canonical() Box[T] {
	return Box[T]{Point[T]{min(b.Min.X, b.Max.X), min(b.Min.Y, b.Max.Y)}, Point[T]{max(b.Min.X, b.Max.X), max(b.Min.Y, b.Max.Y)}}
}

// clampOffset returns the move Clamp makes, which Rectangle.Clamp also takes in its own frame.
func (b Box[T]) clampOffset(box Box[T]) Vector[T] {
	c1, c2 := b.Center(), box.Center()

	return Vector[T]{
		b.clampAxis(b.Min.X, b.Max.X, c1.X, box.Min.X, box.Max.X, c2.X),
		b.clampAxis(b.Min.Y, b.Max.Y, c1.Y, box.Min.Y, box.Max.Y, c2.Y),
	}
}

// clampAxis returns the move along one axis from the extent a1 to b1 with center c1 into the extent
// a2 to b2 with center c2: the difference of the centers where the first is the larger, the least
// move otherwise. It reads only its arguments, so the receiver is unnamed.
func (Box[T]) clampAxis(a1, b1, c1, a2, b2, c2 T) T {
	switch {
	case b1-a1 > b2-a2:
		return c2 - c1
	case a1 < a2:
		return a2 - a1
	case b1 > b2:
		return b2 - b1
	default:
		return 0
	}
}

// DistanceTo returns the distance from the point to the box, zero inside.
func (b Box[T]) DistanceTo(point Point[T]) float64 {
	return math.Sqrt(b.DistanceSquaredTo(point))
}

// DistanceSquaredTo returns the square of DistanceTo.
func (b Box[T]) DistanceSquaredTo(point Point[T]) float64 {
	return b.DistanceSquaredToBox(Box[T]{point, point})
}

// DistanceToBox returns the distance between the nearest points of the boxes, zero where they share
// a point.
func (b Box[T]) DistanceToBox(box Box[T]) float64 {
	return math.Sqrt(b.DistanceSquaredToBox(box))
}

// DistanceSquaredToBox returns the square of DistanceToBox.
func (b Box[T]) DistanceSquaredToBox(box Box[T]) float64 {
	a1, b1, a2, b2 := b.Min.Float(), b.Max.Float(), box.Min.Float(), box.Max.Float()
	dx := max(a2.X-b1.X, a1.X-b2.X, 0)
	dy := max(a2.Y-b1.Y, a1.Y-b2.Y, 0)

	distance := float64(dx*dx) + float64(dy*dy)
	if lessOrEqualSquared(distance, 0, EpsilonAt[T](max(b.magnitude(), box.magnitude()))) {
		return 0
	}

	return distance
}

// Nearest returns the point of the box nearest to the given point, the point itself inside and
// otherwise the point clamped onto the box on each axis.
func (b Box[T]) Nearest(point Point[T]) Point[T] {
	if b.Contains(point) {
		return point
	}

	return Point[T]{Clamp(point.X, b.Min.X, b.Max.X), Clamp(point.Y, b.Min.Y, b.Max.Y)}
}

// Support returns the corner farthest along the direction, the first in the order of Vertices where
// two reach alike.
func (b Box[T]) Support(direction Vector[float64]) Point[float64] {
	corners := b.corners()

	return supportOf(corners[:], direction)
}

// Contains reports whether the point lies in the box.
func (b Box[T]) Contains(point Point[T]) bool {
	return b.DistanceSquaredTo(point) == 0
}

// ContainsCircle reports whether the circle lies entirely in the box.
func (b Box[T]) ContainsCircle(circle Circle[T]) bool {
	if !b.Contains(circle.Center) {
		return false
	}

	a, c, center := b.Min.Float(), b.Max.Float(), circle.Center.Float()
	gap := max(min(center.X-a.X, c.X-center.X, center.Y-a.Y, c.Y-center.Y), 0)

	return greaterOrEqualSquared(float64(gap*gap), float64(circle.Radius), circle.epsilonWith(b.magnitude()))
}

// ContainsEllipse reports whether the ellipse lies entirely in the box.
func (b Box[T]) ContainsEllipse(ellipse Ellipse[T]) bool {
	return ellipse.withinBounds(b.Min.Float(), b.Max.Float(), ellipse.epsilon(b.magnitude()))
}

// ContainsCapsule reports whether the capsule lies entirely in the box.
func (b Box[T]) ContainsCapsule(capsule Capsule[T]) bool {
	return b.ContainsCircle(Circle[T]{capsule.Segment.Start, capsule.Radius}) && b.ContainsCircle(Circle[T]{capsule.Segment.End, capsule.Radius})
}

// ContainsSector reports whether the sector lies entirely in the box.
func (b Box[T]) ContainsSector(sector Sector[T]) bool {
	outer, inner := b.Float(), sector.Float()
	for _, corner := range inner.corners() {
		if !outer.Contains(corner) {
			return false
		}
	}

	for _, direction := range CardinalOffsets[float64]() {
		if !outer.Contains(inner.Support(direction)) {
			return false
		}
	}

	return true
}

// ContainsSegment reports whether the segment lies entirely in the box.
func (b Box[T]) ContainsSegment(segment Segment[T]) bool {
	return b.Contains(segment.Start) && b.Contains(segment.End)
}

// ContainsPolyline reports whether the path lies entirely in the box, false for an empty one.
func (b Box[T]) ContainsPolyline(polyline Polyline[T]) bool {
	return b.ContainsPolygon(Polygon[T](polyline))
}

// ContainsPolygon reports whether the polygon lies entirely in the box.
func (b Box[T]) ContainsPolygon(polygon Polygon[T]) bool {
	if polygon.IsEmpty() {
		return false
	}

	for vertex := range polygon.Vertices() {
		if !b.Contains(vertex) {
			return false
		}
	}

	return true
}

// ContainsRectangle reports whether the rectangle lies entirely in the box.
func (b Box[T]) ContainsRectangle(rectangle Rectangle[T]) bool {
	for vertex := range rectangle.Vertices() {
		if !b.Contains(vertex) {
			return false
		}
	}

	return true
}

// ContainsRegularPolygon reports whether the regular polygon lies entirely in the box.
func (b Box[T]) ContainsRegularPolygon(polygon RegularPolygon[T]) bool {
	if polygon.IsEmpty() {
		return false
	}

	for vertex := range polygon.Vertices() {
		if !b.Contains(vertex) {
			return false
		}
	}

	return true
}

// ContainsBox reports whether the given box lies entirely in this one.
func (b Box[T]) ContainsBox(box Box[T]) bool {
	return b.Contains(box.Min) && b.Contains(box.Max)
}

// IntersectsCircle reports whether the box and the circle share a point.
func (b Box[T]) IntersectsCircle(circle Circle[T]) bool {
	return circle.IntersectsBox(b)
}

// IntersectsEllipse reports whether the box and the ellipse share a point.
func (b Box[T]) IntersectsEllipse(ellipse Ellipse[T]) bool {
	return ellipse.IntersectsBox(b)
}

// IntersectsCapsule reports whether the box and the capsule share a point.
func (b Box[T]) IntersectsCapsule(capsule Capsule[T]) bool {
	return capsule.IntersectsBox(b)
}

// IntersectsSector reports whether the box and the sector share a point.
func (b Box[T]) IntersectsSector(sector Sector[T]) bool {
	return sector.IntersectsBox(b)
}

// IntersectsSegment reports whether the box and the segment share a point.
func (b Box[T]) IntersectsSegment(segment Segment[T]) bool {
	return segment.IntersectsBox(b)
}

// IntersectsRay reports whether the box and the ray share a point.
func (b Box[T]) IntersectsRay(ray Ray[T]) bool {
	return ray.IntersectsBox(b)
}

// IntersectsLine reports whether the box and the line share a point.
func (b Box[T]) IntersectsLine(line Line[T]) bool {
	return line.IntersectsBox(b)
}

// IntersectsPolyline reports whether the box and the path share a point.
func (b Box[T]) IntersectsPolyline(polyline Polyline[T]) bool {
	return polyline.IntersectsBox(b)
}

// IntersectsPolygon reports whether the box and the polygon share a point.
func (b Box[T]) IntersectsPolygon(polygon Polygon[T]) bool {
	return polygon.IntersectsBox(b)
}

// IntersectsRectangle reports whether the box and the rectangle share a point.
func (b Box[T]) IntersectsRectangle(rectangle Rectangle[T]) bool {
	return rectangle.IntersectsBox(b)
}

// IntersectsRegularPolygon reports whether the box and the regular polygon share a point.
func (b Box[T]) IntersectsRegularPolygon(polygon RegularPolygon[T]) bool {
	return polygon.IntersectsBox(b)
}

// IntersectsBox reports whether the boxes share a point.
func (b Box[T]) IntersectsBox(box Box[T]) bool {
	return b.DistanceSquaredToBox(box) == 0
}

// IntersectionSegment returns the points where the segment crosses the boundary, from Start to End.
func (b Box[T]) IntersectionSegment(segment Segment[T]) Pair[Point[T]] {
	return segment.IntersectionBox(b)
}

// IntersectionRay returns the points where the ray crosses the boundary, from its Origin on.
func (b Box[T]) IntersectionRay(ray Ray[T]) Pair[Point[T]] {
	return ray.IntersectionBox(b)
}

// IntersectionLine returns the points where the line crosses the boundary, in order along its
// Vector.
func (b Box[T]) IntersectionLine(line Line[T]) Pair[Point[T]] {
	return line.IntersectionBox(b)
}

// IntersectionPolyline returns the points where the path crosses the boundary, in order along the
// path.
func (b Box[T]) IntersectionPolyline(polyline Polyline[T]) []Point[T] {
	return polyline.IntersectionBox(b)
}

// CollideCircle returns how the box meets the circle, as Collide does, and false where they do not
// intersect: Circle.CollideBox the other way round, the points those of the circle facing the box.
func (b Box[T]) CollideCircle(circle Circle[T]) (Contact[T], bool) {
	contact, ok := circle.CollideBox(b)

	return contact.reverseCircle(circle), ok
}

// CollideEllipse returns how the box meets the ellipse, as Collide does, and false where they do
// not intersect.
func (b Box[T]) CollideEllipse(ellipse Ellipse[T]) (Contact[T], bool) {
	return collide[T](b, ellipse, b.IntersectsEllipse(ellipse))
}

// CollideCapsule returns how the box meets the capsule, as Collide does, and false where they do
// not intersect.
func (b Box[T]) CollideCapsule(capsule Capsule[T]) (Contact[T], bool) {
	return collide[T](b, capsule, b.IntersectsCapsule(capsule))
}

// CollideSector returns how the box meets the sector, as Collide does, and false where they do not
// intersect.
func (b Box[T]) CollideSector(sector Sector[T]) (Contact[T], bool) {
	return collide[T](b, sector, b.IntersectsSector(sector))
}

// CollideSegment returns how the box meets the segment, as Collide does, and false where they do
// not intersect.
func (b Box[T]) CollideSegment(segment Segment[T]) (Contact[T], bool) {
	return collide[T](b, segment, b.IntersectsSegment(segment))
}

// CollidePolygon returns how the box meets the polygon, as Collide does, and false where they do
// not intersect.
func (b Box[T]) CollidePolygon(polygon Polygon[T]) (Contact[T], bool) {
	return collide[T](b, polygon, b.IntersectsPolygon(polygon))
}

// CollideRectangle returns how the box meets the rectangle, as Collide does, and false where they
// do not intersect.
func (b Box[T]) CollideRectangle(rectangle Rectangle[T]) (Contact[T], bool) {
	return collide[T](b, rectangle, b.IntersectsRectangle(rectangle))
}

// CollideRegularPolygon returns how the box meets the regular polygon, as Collide does, and false
// where they do not intersect.
func (b Box[T]) CollideRegularPolygon(polygon RegularPolygon[T]) (Contact[T], bool) {
	return collide[T](b, polygon, b.IntersectsRegularPolygon(polygon))
}

// CollideBox returns how the box meets the given one, as Collide does, and false where they do not
// intersect: out along the axis they overlap less on, X where both are alike, toward positive X or
// Y where both ways along it are alike, at the ends of the side of the given box it reaches, as far
// as this box spans it. Boxes that are both single points meet with no normal.
func (b Box[T]) CollideBox(box Box[T]) (Contact[T], bool) {
	if !b.IntersectsBox(box) {
		return Contact[T]{}, false
	}

	if b.Min == b.Max && box.Min == box.Max {
		return contactAt[T](Vector[float64]{}, 0, box.Min.Float()), true
	}

	a1, b1, a2, b2 := b.Min.Float(), b.Max.Float(), box.Min.Float(), box.Max.Float()
	low := Point[float64]{max(a1.X, a2.X), max(a1.Y, a2.Y)}
	high := Point[float64]{min(b1.X, b2.X), min(b1.Y, b2.Y)}

	right, left, up, down := b2.X-a1.X, b1.X-a2.X, b2.Y-a1.Y, b1.Y-a2.Y
	least := min(right, left, up, down)
	if least == right {
		return contactAlong[T](Vector[float64]{1, 0}, right, Point[float64]{b2.X, low.Y}, Point[float64]{b2.X, high.Y}), true
	}
	if least == left {
		return contactAlong[T](Vector[float64]{-1, 0}, left, Point[float64]{a2.X, high.Y}, Point[float64]{a2.X, low.Y}), true
	}
	if least == up {
		return contactAlong[T](Vector[float64]{0, 1}, up, Point[float64]{high.X, b2.Y}, Point[float64]{low.X, b2.Y}), true
	}

	return contactAlong[T](Vector[float64]{0, -1}, down, Point[float64]{low.X, a2.Y}, Point[float64]{high.X, a2.Y}), true
}

// ClipBox returns the box common to both, and false where they share no point. Boxes touching at an
// edge clip to a zero width or height, and at a corner to the zero-sized box there.
func (b Box[T]) ClipBox(box Box[T]) (Box[T], bool) {
	if !b.IntersectsBox(box) {
		return Box[T]{}, false
	}

	a := Point[T]{max(b.Min.X, box.Min.X), max(b.Min.Y, box.Min.Y)}

	return Box[T]{a, Point[T]{max(min(b.Max.X, box.Max.X), a.X), max(min(b.Max.Y, box.Max.Y), a.Y)}}, true
}

// Union returns the smallest box containing both.
func (b Box[T]) Union(box Box[T]) Box[T] {
	return Box[T]{
		Point[T]{min(b.Min.X, box.Min.X), min(b.Min.Y, box.Min.Y)},
		Point[T]{max(b.Max.X, box.Max.X), max(b.Max.Y, box.Max.Y)},
	}
}

// Wrap returns the point moved by whole extents of the box on each axis into the box, from Min up
// to but not including Max, as on a world whose opposite edges meet: a point on Max gives Min. An
// axis of no extent gives Min on it; on any other, an infinite coordinate gives NaN.
func (b Box[T]) Wrap(point Point[T]) Point[T] {
	return Point[T]{Wrap(point.X, b.Min.X, b.Max.X), Wrap(point.Y, b.Min.Y, b.Max.Y)}
}

// WrapBox returns the given box moved by whole extents of this one on each axis so that its Min
// lies in it, as Wrap moves a point; its size is kept, so it may reach past Max. A box already
// within it is returned unchanged.
func (b Box[T]) WrapBox(box Box[T]) Box[T] {
	return box.Translate(b.Wrap(box.Min).Subtract(box.Min))
}

// sweptByBox returns where the moving box first touches this one while it moves by the motion: the
// path of its Min cast at this box grown back by its size, and the point touched its center there
// clamped into this box, which lies on both where they touch, so on the stretch two flat sides
// share.
func (b Box[T]) sweptByBox(moving Box[T], motion Vector[float64]) (Hit[T], bool) {
	from, size := moving.Min.Float(), moving.Max.Float().Subtract(moving.Min.Float())
	a, c := b.Min.Float(), b.Max.Float()

	path := Segment[float64]{from, from.Add(motion)}
	fraction, normal, ok := Box[float64]{a.Add(size.Negate()), c}.enter(path)
	if !ok {
		return Hit[T]{}, false
	}

	center := path.PointAt(fraction).Add(size.Multiply(0.5))
	point := Point[float64]{Clamp(center.X, a.X, c.X), Clamp(center.Y, a.Y, c.Y)}

	return Hit[T]{point.Cast[T](), normal, fraction}, true
}

// hitGrown returns where the path of the point moving by the motion first reaches the box grown by
// the radius, as hitRounded reaches it.
func (b Box[T]) hitGrown(point Point[T], motion Vector[float64], radius float64) (Hit[float64], bool) {
	start := point.Float()

	return b.hitRounded(Segment[float64]{start, start.Add(motion)}, radius)
}

// hitRounded returns where the path first reaches the box grown by the radius, its corners rounded:
// where it enters the box grown on both axes beside a side, there, and where it enters by a corner,
// where it reaches the circle at that corner. Leaving that corner for a side, it crosses the edge
// from the corner of the box out to the radius, which lies in the circle, so it reaches the circle
// first or nothing. A path starting in the rounded box is no concern: its shapes intersect.
func (b Box[T]) hitRounded(path Segment[float64], radius float64) (Hit[float64], bool) {
	a, c := b.Min.Float(), b.Max.Float()

	fraction, normal, ok := Box[float64]{a.AddXY(-radius, -radius), c.AddXY(radius, radius)}.enter(path)
	if !ok {
		return Hit[float64]{}, false
	}

	point := path.PointAt(fraction)
	corner := Point[float64]{Clamp(point.X, a.X, c.X), Clamp(point.Y, a.Y, c.Y)}
	if corner.X == point.X || corner.Y == point.Y {
		return Hit[float64]{point, normal, fraction}, true
	}

	return path.HitCircle(Circle[float64]{corner, radius})
}

// enter returns the fraction where the path enters the box and the unit normal of the side it
// enters by, facing the path; zero and no normal where it starts in the box, and false where it
// misses it. Unlike HitBox it reads no tolerance, for the boxes a sweep grows.
func (b Box[T]) enter(path Segment[float64]) (float64, Vector[float64], bool) {
	a, c, motion := b.Min.Float(), b.Max.Float(), path.Vector()
	nearX, farX := slab(path.Start.X, motion.X, a.X, c.X)
	nearY, farY := slab(path.Start.Y, motion.Y, a.Y, c.Y)
	near, far := max(nearX, nearY, 0), min(farX, farY, 1)

	switch {
	case near > far || math.IsNaN(near) || math.IsNaN(far):
		return 0, Vector[float64]{}, false
	case near == 0:
		return 0, Vector[float64]{}, true
	case near == nearX:
		return near, Vector[float64]{-math.Copysign(1, motion.X), 0}, true
	}

	return near, Vector[float64]{0, -math.Copysign(1, motion.Y)}, true
}

// slab returns the fractions of a motion along one axis at which the origin enters and leaves the
// span from low to high: all of them for no motion from inside the span, and none, an empty
// interval, for no motion from outside it.
func slab(origin, motion, low, high float64) (float64, float64) {
	if motion == 0 {
		if low <= origin && origin <= high {
			return math.Inf(-1), math.Inf(1)
		}

		return math.Inf(1), math.Inf(-1)
	}

	near, far := (low-origin)/motion, (high-origin)/motion

	return min(near, far), max(near, far)
}

// Equal reports whether the boxes have equal corners.
func (b Box[T]) Equal(box Box[T]) bool {
	return b.Min.Equal(box.Min) && b.Max.Equal(box.Max)
}

// IsZero reports whether the box is the zero value.
func (b Box[T]) IsZero() bool {
	return b.Equal(Box[T]{})
}

// Polygon returns the box as a polygon of its Vertices.
func (b Box[T]) Polygon() Polygon[T] {
	corners := b.corners()

	return Polygon[T]{corners[:]}
}

// Rectangle returns the box as a rectangle with no angle, the inverse of Rectangle.Bounds for a
// rectangle that is not turned. For float T its corners, placed again from the center and the size,
// can move by an ulp.
func (b Box[T]) Rectangle() Rectangle[T] {
	return Rectangle[T]{b.Center(), b.Size(), 0}
}

// Matrix returns the matrix that maps the square of side one centered on the origin onto the box.
func (b Box[T]) Matrix() Matrix[float64] {
	f := b.Float()
	center, size := f.Center(), f.Size()

	return Matrix[float64]{size.Width, 0, center.X, 0, size.Height, center.Y}
}

// Cast converts the box to a Box of another number type, rounding each corner as Cast does.
func (b Box[T]) Cast[R Number]() Box[R] {
	return Box[R]{b.Min.Cast[R](), b.Max.Cast[R]()}
}

// Int converts the box to a Box[int], rounding each corner on its own, so the size can change by a
// unit. Round the Rectangle of the box instead where the size must be kept.
func (b Box[T]) Int() Box[int] {
	return Box[int]{b.Min.Int(), b.Max.Int()}
}

// Float converts the box to a Box[float64].
func (b Box[T]) Float() Box[float64] {
	return Box[float64]{b.Min.Float(), b.Max.Float()}
}

// String returns the box as (x,y)-(x,y), Min then Max, the form image.Rectangle prints.
func (b Box[T]) String() string {
	buf := make([]byte, 0, stringSize)
	buf = b.Min.appendString(buf)
	buf = append(buf, '-')
	buf = b.Max.appendString(buf)

	return string(buf)
}
