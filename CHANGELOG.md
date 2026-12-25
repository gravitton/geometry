# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](http://keepachangelog.com/en/1.0.0/)
and this project follows [Semantic Versioning](http://semver.org/spec/v2.0.0.html) with one deliberate exception:

**a breaking change may ship in a minor release.** Breaking changes are avoided where the cost is reasonable, but a
Go major version changes the import path for every user, and for a package with a small user base that is often the
more expensive of the two. A breaking change opens its entry with **breaking**, and a release summarized by theme
opens with a **Breaking** group. Renames land as a rename; no deprecated alias is kept.


## [Unreleased](https://github.com/gravitton/geometry/compare/v1.28.0...main)


## [v1.22.0](https://github.com/gravitton/geometry/compare/v1.26.0...v1.27.0) (2026-12-25)

### Added
- `Star` returns the polygon of a star, its tips on one circle and its notches on another

## [v1.27.0](https://github.com/gravitton/geometry/compare/v1.26.0...v1.27.0) (2026-12-14)

### Added
- `Padding.ScaleXY` and `Padding.UnscaleXY` return the padding with its horizontal and vertical amounts scaled or divided by factors of their own
- `Padding.Grow`, `Padding.GrowXY`, `Padding.Shrink` and `Padding.ShrinkXY` return the padding with an amount added to or subtracted from every edge, or one of its own on each axis
- `Padding.Fit`, `Padding.Fill`, `Padding.FitFactor` and `Padding.FillFactor` scale the padding in proportion so that its totals fit in or cover a size, an axis of zero total limiting nothing
- `Padding.AtLeast`, `Padding.AtMost` and `Padding.AtLeastZero` return the padding with each amount clamped to the one of another padding, or raised to zero

## [v1.26.0](https://github.com/gravitton/geometry/compare/v1.25.0...v1.26.0) (2026-12-13)

### Added
- `BoxFromCenter` returns the box with its center at a point and a size

## [v1.25.0](https://github.com/gravitton/geometry/compare/v1.24.0...v1.25.0) (2026-12-08)

### Added
- `Pow` returns a number raised to a power with the same bits on every architecture, an integer power of an integer exactly
- `IntersectsPolyline` and `ContainsPolyline` on `Circle`, `Capsule`, `Sector`, `Polygon`, `Rectangle`, `RegularPolygon` and `Box`, `IntersectsPolyline` on `Segment`, `Ray` and `Line`, and `Polyline.Intersects<Kind>` for each of them and another path, meet a path with the shapes and walls edge by edge, and an arc or a curve through its `Polyline`
- `Polyline.Intersection<Kind>` and its `Append` form for `Circle`, `Capsule`, `Sector`, `Arc`, `Polyline`, `QuadraticBezier`, `CubicBezier`, `Polygon`, `Rectangle`, `RegularPolygon` and `Box`, with `IntersectionPolyline` on each of them, return the points where a path crosses them in order along the path
- `Ellipse` joins the shape families: `Contains<Kind>`, `Intersects<Kind>` and `Collide<Kind>` for every kind, `ContainsEllipse`, `IntersectsEllipse` and `CollideEllipse` on every other shape and `Polyline.IntersectionEllipse` with its `Append` form, exact against a circle, a capsule, a path and the outlines, and on the supports within the tolerance against a sector or another ellipse and where a round shape holds one or lies in one

### Changed
- `Intersects` decides an `Ellipse` against a capsule or an outline, and `Contains` an outline in an `Ellipse` or an `Ellipse` in a box, a rectangle or a convex polygon, exactly, where the supports answered to within the tolerance
- `Ellipse` comes after `Circle` in every family over kinds, where it came last: its methods, the cases of `Intersects`, `Contains`, `Collide` and `Raycast`, and the lists of the docs, the round shapes together
- `Polygon.Triangulate` and `AppendTriangulate` fan a convex polygon from its first vertex, in time linear in its vertices where it grew with their square
- **breaking** `Distance`, `DistanceSquared`, `Nearest`, `Contains`, `Intersects`, `Collide`, `Sweep` and `Raycast` take their shapes as type parameters, so shapes of this package given as values allocate nothing where each call boxed both, and a non-convex `Polygon` or a `Sector` past half a turn met by supports allocated for every edge or half; a caller naming one as a function value instantiates it in full, `Distance[float64, Shape[float64], Shape[float64]]` being the function it was
- `Sweep` meets a circle against a circle, a capsule, a segment, a rectangle or a box, in either order, and a box against a box in closed form, the fraction at the touch where it stopped within the tolerance short of it, four to twenty-five times faster
- `Circle.CollideBox` measures the box once, the center clamped into it, about five times faster, and `Box`, `Capsule`, `Rectangle` and `Segment` `CollideCircle` take the point of the circle from its center and radius, about eight times faster for the box
- `Circle.CollidePolygon` and `Polygon.CollideCircle` meet a convex polygon in closed form, as `CollideRectangle` meets a rectangle, exactly where the supports answered to within the tolerance, about three times faster
- `Segment`, `Ray` and `Line` `Hit<Kind>`, `Intersection<Kind>` and `Clip<Kind>` against a polygon, rectangle, regular polygon or box pass over the edges wholly to one side of them, `HitPolygon` about 1.7 times faster against an octagon

### Fixed
- A float `Ray` leaving a segment or an outline at a shallow angle from beside a corner of its bounds meets it, in `IntersectionSegment`, `HitSegment` and the other ray pairs, where its cast rounded parallel to the edge and missed the origin on it

## [v1.24.0](https://github.com/gravitton/geometry/compare/v1.23.0...v1.24.0) (2026-12-02)

### Added
- `IsInteger` reports whether a number type is an integer type, decided at compile time for each instantiation
- `EpsilonAt` returns the boundary tolerance of a number type at a magnitude, Epsilon near the origin and a few ulps far from it
- `Box.WrapBox` returns a box moved by whole extents of the box so that its Min lies in it, as `Box.Wrap` moves a point, its size kept

### Changed
- `FloorDiv` takes any number type, flooring the quotient of a float

### Fixed
- `Wrap` and `Box.Wrap` return a value already within the range unchanged, where taking it out of the range and back moved one float in two by an ulp

## [v1.23.0](https://github.com/gravitton/geometry/compare/v1.22.1...v1.23.0) (2026-12-01)

### Added
- `Wrap` returns a value moved by whole extents into [min, max), as on a range whose ends meet
- `Box.Wrap` returns a point moved by whole extents into the box, from Min up to but not including Max, as on a world whose opposite edges meet

### Changed
- `NormalizeAngle` returns zero for a negative zero, where it kept the sign

### Fixed
- `Vector.Length`, `Vector.Angle`, `Rotate` and every measure taken through a length, an angle, a sine or a cosine give the same bits on every architecture, where `math.Hypot`, `math.Atan2`, `math.Acos` and `math.Sincos` fused products into multiply-adds on arm64 and on amd64 built for v3, a last bit apart

## [v1.22.1](https://github.com/gravitton/geometry/compare/v1.22.0...v1.22.1) (2026-11-29)

### Fixed
- `Point.RotateAround`, and the `Rotate` of `Capsule`, `Segment` and `Polygon`, return the receiver for a zero angle, and the `Scale`, `ScaleXY`, `Unscale` and `UnscaleXY` of `Capsule`, `Segment` and `Polygon` for a unit factor, where taking the points to the pivot and back could round them away
- `Ellipse.Transform` and `RegularPolygon.Transform` compose a matrix that turns, scales uniformly or mirrors with the frame directly, so the identity and a translation keep the angles and semi-axes exactly and a uniform scale the angles, three to five times faster, where decomposing the result moved them by an ulp
- `Lerp`, every `Lerp` built on it save the angles `LerpAngle` turns, and `Vector.Slerp` return the given end exactly at a t of one, where the sum could round past it

## [v1.22.0](https://github.com/gravitton/geometry/compare/v1.21.0...v1.22.0) (2026-11-27)

### Added
- `Collide<Kind>` on every shape but `Ellipse`, one for each such kind, return what `Collide` returns without either shape escaping to the heap

### Changed
- **breaking** `HitPolygon`, `HitSector`, `HitArc` and `HitPolyline` of a segment or a ray, and `Raycast` through them, reach the shape again from a Start inside or on it where the cast comes back, as across a notch, where they gave nothing
- `Collide` meets a circle and a circle, capsule, segment, rectangle or box, and two boxes, exactly and four to a hundred times faster, where the supports were within the tolerance, or a part in a thousand deep in a large round shape; of equally short ways out it takes the one along X, toward positive X or Y

## [v1.21.0](https://github.com/gravitton/geometry/compare/v1.20.1...v1.21.0) (2026-11-26)

### Added
- `Matrix.MaxScale` returns the greatest factor a matrix stretches a length by, over every direction, which a shear makes more than either axis

## [v1.20.1](https://github.com/gravitton/geometry/compare/v1.20.0...v1.20.1) (2026-11-22)

### Changed
- Require `assert` v1.9.0 for the tests

## [v1.20.0](https://github.com/gravitton/geometry/compare/v1.19.0...v1.20.0) (2026-11-18)

### Added
- `FloorDiv[T Integer](n, m T) T` – the quotient of a floored division, the one whose remainder `FloorMod` returns
- `Circle.Matrix`, `Capsule.Matrix`, `Rectangle.Matrix`, `RegularPolygon.Matrix`, `Box.Matrix` and `Ellipse.Matrix` return the matrix that maps the square of side one centered on the origin onto the frame around the shape

### Changed
- **breaking** `Mod` is `FloorMod`, named for its rounding beside `FloorDiv`
- `Point.Compare` is within the inlining budget, so a direct call is inlined and a sort by it pays one call a comparison where it paid two

### Fixed
- Shapes measured by their supports touch whichever is given first where the gap is within the tolerance, where a long flat ellipse resting on a rectangle touched it from one side only
- An integer `RegularPolygon` its rounding dented is measured to its outline by `Intersects`, `Distance`, `Nearest`, `Collide` and `Sweep` against a shape known by its supports, where a shape in the dent was at no distance without intersecting it
- An integer `Polygon.Clip<Kind>` and `Shrink` round their corners once, where each cut rounded the outline the last one left, so a corner landed several units outside both polygons and the two orders of a pair differed
- `Arc` and `Sector` measure a point the sweep covers along its direction from the center, so a segment crossing the arc reaches it at any radius, where past a radius of about a billion `HitSector` missed some; off the arc `Nearest` is `PointAt(NearestFraction)` within the tolerance rather than exactly, and the distance takes about 40% less time
- `HitPolygon` of a segment or a ray reaches the tip of a spike of no width running along it, and `HitRegularPolygon`, `IntersectionRegularPolygon` and `ClipRegularPolygon` meet a regular polygon whose vertices are exactly collinear along its line, the hit facing the cast, where they gave nothing
- `Segment.IntersectionSegment` places a crossing along the shorter segment, so a short segment crossed by one far longer contains the point, where it could lie outside its tolerance; a long integer crossing on a half unit rounds half away from zero, where it could round the other way
- `Circle.IntersectionCircle` gives the crossings of circles with a radius past about 1e77, where the product of their squares overflowed to points at infinity

## [v1.19.0](https://github.com/gravitton/geometry/compare/v1.18.0...v1.19.0) (2026-11-18)

### Added
- `Size.FitFactor` and `Size.FillFactor` return the factors `Fit` and `Fill` scale a size by, the largest that fits it in another and the smallest that covers it

## [v1.18.0](https://github.com/gravitton/geometry/compare/v1.17.0...v1.18.0) (2026-11-04)

### Added
- `ErrDivisionByZero`, `ErrSingularMatrix`, `ErrNonFinite`, `ErrCountMismatch` and `ErrUnknownOrientation` – the sentinels every panic matches with `errors.Is`
- `Direction.TurnsTo` returns the fewest eighth-turns from one direction to another, the inverse of `Turn`

### Changed
- Require `assert` v1.7.0 for the tests
- `Sector` and `Arc` leave a zero sweep out of their JSON, and their `String` drops trailing zeros as `RegularPolygon.String` does
- **breaking** Every panic value is an `error` rather than a string; a `recover` that asserted a string must assert an `error`
- CI runs the shared workflow of `gravitton/.github`, with the same steps, and can be started by hand

### Fixed
- `Pair` methods read a `Count` below zero as no item and one above two as both, where they panicked
- `Contact.String` and `geomtest.AssertContact` read an out-of-range `Count` as `Pair` does, where they panicked
- `Vector.AngleBetween` returns zero for the zero vector against any vector, where one with both components negative gave π
- `EqualRelative` and `EpsilonRelative` keep the tolerance of `Epsilon` for an infinity, which equalled every value
- `Mod` panics with `ErrDivisionByZero` for a zero `m`, where it panicked with a runtime error
- `ClipPolygon` on `Segment`, `Ray` and `Line` gives the stretch along a flat polygon, where it gave none or a part of zero length
- `Arc.Nearest` and `Arc.NearestFraction` give Start for the center, where rounding could give End
- `Intersects`, `Contains`, `Distance` and `Nearest` of an integer polygon that is not convex against an `Ellipse` or a shape of another package read the shape's point unrounded, where rounding it to the lattice could miss a shape within the polygon or hold one outside it
- `ClipEllipse` and `IntersectionEllipse` on `Segment`, `Ray` and `Line` give the stretch along a turned degenerate ellipse, where rounding of the turn read it as a tangent at the center
- `Polygon.Union` gives one corner where a vertex lies a rounding off a vertex of the other polygon or off its own neighbour, where one order of the polygons gave an outline crossing itself with the corner twice
- The package doc names the `ErrNonFinite` panic of an integer `Sector` or `Arc` with a non-finite `Angle` or a NaN `Sweep`

## [v1.17.0](https://github.com/gravitton/geometry/compare/v1.16.0...v1.17.0) (2026-10-15)

Seven new kinds and the queries a game loop makes between any two shapes. `Line`, `Polyline`, `Capsule`, `Arc`, `Sector` and the two Bezier curves join the package with their pairs against every kind, and `Distance`, `Nearest`, `Contains`, `Raycast`, `Sweep` and `Collide` answer for any two shapes, an `Ellipse` or a shape of another package by its supports.
A result of at most two points is a `Pair` that allocates nothing, `Shape` is the one collision interface, and every pair of axes is taken X first.

Every entry, with breaking changes marked, is in [docs/releases/v1.17.0.md](docs/releases/v1.17.0.md).

### Breaking
- `Ray.Direction` is the field `Ray.Vector`, and `Ray.Direction()` the 8-way enum, as on `Segment`
- `Ellipse.Size` and `RegularPolygon.Size` are `Radius`
- `Rect` takes the angle as its third argument; `RectangleFromCenter` builds the aligned rectangle
- `Shape` requires `Support` and `Intersects` takes two `Shape`; `Collider` and `Body` are removed
- Every `Intersection<Kind>` of at most two points returns a `Pair`, and their `Append` forms are removed but `AppendIntersectionPolygon`
- `Rectangle.IntersectionRectangle` and `Box.IntersectionBox` are `ClipRectangle` and `ClipBox`, and `Encloses<Kind>` is `Contains<Kind>`
- `PadXY`, `Padding`, `Pad` and `DirectionFromAxes` take X first; a call compiles unchanged and must be reordered by hand
- `Rectangle.Min`, `Max` and `MinMax` are removed, for `Bounds` and the corners `TopLeft` and `BottomRight`

### Added
- `Line`, `Polyline`, `Capsule`, `Arc`, `Sector`, `QuadraticBezier` and `CubicBezier`, with `Intersects`, `Intersection`, `Contains`, `Clip` and `Hit` against the kinds they meet
- `Pair` – a result of at most two items held in the value
- `Segment`, `Ray` and `Line` intersect and clip an `Ellipse` in closed form
- `Hit<Kind>` on `Segment` and `Ray`, with `Raycast` and `Sweep` over any shape
- `Collide` with `Contact`, and `Distance`, `DistanceSquared`, `Nearest` and `Contains` over two shapes of any kind
- `Support` and `BoundingCircle` on every shape
- `Polygon` clipping, `Split`, `Union`, `Triangulate`, `Grow`, `Shrink` and `Reverse`
- `Circle.Union`, the tangents of a circle, `CircleBetween` and `CircleThrough`, and the `Polygon` outline of a circle and an ellipse
- `MoveToward`, `RotateToward`, `Snap`, `InverseLerp`, `Remap` and `IsFinite`
- `TRSMatrix`, `RotationMatrixAround`, `ScaleMatrixAround` and the pivot forms on `Matrix`
- `Box` sizing, mass properties, anchors, vertices and `Lerp` as `Rectangle` has them, with `BoxFromMax` and `BoxFromImage`
- `NearestFraction`, `Lerp`, `Split` and `IsPoint` on `Segment`, `Ray.Normal`, `Ray.Lerp`, `Size.IsPositive` and `ZeroSize`
- `geomtest` assertions for the new kinds, `Hit` and `Contact`

### Changed
- `Multiply` and `Divide` on a number inline on arm64, so a chain of scalings takes about half the time
- Doc comments are shorter and in one vocabulary, the shared rules stated once in the package doc

### Fixed
- `Circle.IntersectionCircle` places the points on both circles where the radii differ by orders of magnitude
- Rectangles a quarter turn apart share a frame, so `ClipRectangle` and `Union` find their common and smallest rectangle


## [v1.16.0](https://github.com/gravitton/geometry/compare/v1.15.0...v1.16.0) (2026-10-07)

### Added
- `RoundHalfUp` – the nearest integer with a tie rounded toward positive infinity, where `Round` rounds it away from zero, so rounding commutes with a shift by an integer: the rounding a lattice needs for every cell to own the same edges
- `DirectionOffsets`, `CardinalOffsets` and `DiagonalOffsets` – the lattice steps of `Directions`, `CardinalDirections` and `DiagonalDirections` in the same order, as `Vector[T]` for any `T`, so a step and its direction share an index
- `Polygon.IsSimple` – whether the outline goes around without touching itself: no two edges meet but neighbours at their shared vertex, and no edge doubles back

### Changed
- The `geomtest` helpers take `geomtest.Testing`, declared in the package with the `Helper` and `Errorf` methods they call, rather than `assert.Testing`, so no signature names the assertion library; a `*testing.T` and any `assert.Testing` still pass as they are
- `String` on every type and the package `String` append into a buffer on the stack rather than going through `fmt.Sprintf`, so each allocates the string it returns and nothing else, a polygon of many vertices its growing buffer besides; the text printed is unchanged

### Removed
- **breaking** `Triangle`, `Square` and `Hexagon` – `RegularPolygonWithOrientation` with 3, 4 or 6 vertices; `Square` of unequal semi-axes drew a rhombus or a rectangle rather than a square, and the three took generic names at package level

### Fixed
- `Circle.IntersectionSegment`, `Segment.ClipCircle` and the ray forms gave a segment and its `Reverse` different crossings where an endpoint on the boundary lay inside the chord
- `Segment.ClipPolygon` and `Ray.ClipPolygon` lost the inside part where the entry crossing rounded onto a `Start` just outside the polygon
- `Matrix.Scaling` and `Matrix.Angle` gave zero for a matrix collapsing only the X axis, so `Rectangle.Transform` shrank to a point
- `Ellipse.Foci` and `Ellipse.Nearest` panicked for an integer ellipse with a negative semi-axis
- `Ellipse.Contains` rejected an integer point lying exactly on the boundary where dividing by the semi-axes rounded the quadratic form above one
- For an integer T past 2^17, a segment and its `Reverse` rounded a crossing on a half unit to different neighbours in every `Intersection` and `Clip` form
- `Segment.IntersectionRectangle`, `IntersectionRegularPolygon` and `IntersectionBox` and their ray forms could list three points where an endpoint lay within the band of a long edge just past a corner; they now return the ends their `Clip` form clips to, never more than two
- A ray could end its reach beside a vertex and list a touch there that no longer segment along it gave; the reach now ends past the shape


## [v1.15.0](https://github.com/gravitton/geometry/compare/v1.14.0...v1.15.0) (2026-10-04)

Two new kinds and the queries between shapes. `Box` is the axis-aligned box every `Bounds` now returns, and `Ray` the half-line cast through every collider; shapes enclose, clip and find their nearest point, and every slice result has an `Append` form.
The boundary tolerance widens with the coordinates, the same inputs give the same bits on every architecture, and a regular polygon takes a phase that keeps its orientation and every transform exact.

Every entry, with breaking changes marked, is in [docs/releases/v1.15.0.md](docs/releases/v1.15.0.md).

### Breaking
- `Bounds` returns a `Box` on every shape and in `Shape`; `Box.Rectangle` converts it back
- `Collider` requires `IntersectsBox` and `IntersectsRay`
- `Outline`, `Transformable` and `Rectangle.MinMaxString` are removed
- `Rectangle.Clamp(point)` is `Nearest`, read off the edge walk
- `RegPol` takes a phase, and the orientation constructors set it rather than the angle; `RegularPolygonOrientationAngle` is `RegularPolygonOrientationPhase`
- `Ellipse.RegularPolygon` takes an `Orientation`, as `Circle.RegularPolygon` does
- The `Assert*` helpers moved to `geomtest`, taking `assert.Testing`; `geom.Testing` is removed

### Added
- `Box` – the axis-aligned box as `Min` and `Max`, a `Shape` and a `Collider`, with `Bx`
- `Ray` – a half-line from `Origin` along `Direction`, a `Collider` deciding every pair on the `Segment` tests
- `Clip` on `Segment` and `Ray` against every bounded collider, allocation-free on the convex shapes
- `Encloses` on every container for every bounded kind but `Ellipse`
- `Nearest(point)` on every shape, and `Rectangle.Clamp(rectangle)` at any two angles
- `Polygon.Winding`, `IsConvex`, `ConvexHull`, `Simplify` and `Lerp`
- `Append` forms of every slice result, so a loop reusing its buffer allocates nothing
- `Vector.Slerp` and `ParsePoint`
- `RegularPolygon.Phase`, placing the vertices before the stretch, so a flat-top polygon of unequal semi-axes is stretched across its edges

### Changed
- The boundary tolerance widens to two ulps of `T` far from the origin, so a rounded float32 point stays on its boundary
- `Point.Transform` and `Vector.Transform` are about 7% faster, and parse errors start with `geom:`
- `github.com/gravitton/x` is dropped; `github.com/gravitton/assert` is the only dependency, at v1.6.0
- `RegularPolygon.Transform` and `Ellipse.Transform` are exact for every matrix, shears included
- The package doc states the supported range of each `T`: `int8` and `int16` never panic or hang but may wrap

### Fixed
- Every product is rounded before it is added, so arm64 and amd64 v3 no longer fuse it into a multiply-add, and CI fails on a new one
- Nearly collinear float segments no longer cross off both of them
- Float32 and narrow integer shapes convert before subtracting, so far coordinates measure true
- Narrow integer crossings are ordered from `Start`, and `Mod` no longer overflows near the end of the range
- Long rectangles turned a hair apart are no longer tested as parallel
- Integer regular polygons contain their own vertices, and polygons on one line enclose no area
- A segment along an edge or past a vertex crosses at most twice, and a crossing on a half unit rounds alike at any length and from either side
- An integer circle tangent to an edge intersects it across the supported range
- Rectangles half a turn apart share a frame, and a pair of one angle answers alike in either order


## [v1.14.0](https://github.com/gravitton/geometry/compare/v1.13.0...v1.14.0) (2026-09-20)

Oriented shapes and one normalized surface. `Rectangle` carries an `Angle` that turns it about its center, `RegularPolygon.Angle` turns the polygon rather than phasing its vertices, and `Ellipse` is the continuous shape an affine matrix makes of a circle.
Every shape pair has one name and one holder, every closed shape walks the same edges, the outlines are `iter.Seq`, and five interfaces name what the shapes share.

Every entry, with breaking changes marked, is in [docs/releases/v1.14.0.md](docs/releases/v1.14.0.md).

### Breaking
- A rotated `Rectangle` answers from its vertices: `Min`, `Max`, `MinMax` and `Bounds` are their extent, `Clamp` snaps to the nearest turned edge, and `DistanceSquaredTo` returns `float64`
- Rectangles of different angles have no common rectangle, so `IntersectionRectangle` declines and `Union` gives the box around both `Bounds`
- `RegularPolygon.Angle` turns the polygon instead of phasing its vertices along a fixed ellipse
- `Vertices` and `Edges` return an `iter.Seq` instead of a slice
- `Line` is `Segment`, the same-kind `Intersects` and `Intersection` carry the shape name, `Circle.Circumference` is `Perimeter`, and `Polygon.Vertices` is the `Points` field
- A size is signed throughout: `Size.Grow` and `Shrink` no longer clamp, and `Vector.Size` keeps the sign of each component
- `Segment.MoveTo` places the midpoint, and `Rectangle.Rectangle` spans exactly `Size.Int` pixels
- `String` and JSON change form for `Polygon` and a turned `RegularPolygon`
- `Rectangle.Area` returns `float64`, like every product, so the rectangle is a `Body`
- Names settle on one vocabulary: `Empty` is `IsEmpty`, `FlatTop` is `OrientationFlatTop`, `Segment.Lerp` is `PointAt`, `Axis.Cross` is `Perpendicular`, `Direction.Rotate` is `Turn` and `Polygon.Center` is `Centroid`
- `Rectangle` keeps its corner getters alone: the edge midpoints `Top` and its siblings and the edge getters `TopEdge` and its siblings are gone, since `Anchor(Top)` names the point on every shape and `Edges` yields the edges

### Added
- `Ellipse` – the continuous shape of two semi-axes and an angle, with the foci, the Ramanujan perimeter and a boundary distance found by bisection
- `Rectangle.Angle`, `Rotate` and `IsAligned` – the oriented box, with corners, edges, anchors and `Inset` named in the frame before the turn
- The conversions between a curved boundary and the polygon of the wanted resolution, in both directions and exact
- `Shape`, `Outline`, `Collider`, `Body` and `Transformable`, with the `Intersects(a, b)` package function over two colliders and `Centroid` with `Inertia` on every shape that encloses an area
- `Transform` on `Rectangle` and `RegularPolygon`, `Rotate` on `Circle`, and `Cast[R]()` on every type
- `Intersects` between every remaining pair of shapes, `RegularPolygon` included on both sides
- `Canonical` snapping an angle residue, the `Orientation` text encoding, and `AssertEllipse` with `AssertAngle`
- `RegularPolygon.IsAligned`, the exact-zero angle test `Rectangle` and `Ellipse` already have
- `RegularPolygon.Anchor` and `AlignTo` on the point where the ray leaves the polygon, with `Resize`, `Grow` and `Shrink` as on `Ellipse`, and `Size.AtLeastZero`, the clamp behind every `Grow`

### Changed
- Every boundary is one squared-distance comparison, and every closed shape walks its own `Edges` through the shared `edge.go` accumulators
- Every shape pair is held by one shape and delegated to from the other, in the order `Circle`, `Segment`, `Polygon`, `Rectangle`, `RegularPolygon`
- Only a method whose result is a slice allocates: the outline iterators and the intersection walks allocate nothing, and `Circle.IntersectionSegment` allocates its result once

### Fixed
- A point with a NaN coordinate is inside no shape, where it was inside every rectangle and polygon


## [v1.13.0](https://github.com/gravitton/geometry/compare/v1.12.0...v1.13.0) (2026-09-18)

One rule for every boundary: closed within `Epsilon[T]()`, `DistanceTo` zero exactly where `Contains` holds, and collision as methods on the shapes rather than free functions.
Arithmetic computes in `float64`, no shape stores a negative extent, and an input with no meaning panics.

Every entry, with breaking changes marked, is in [docs/releases/v1.13.0.md](docs/releases/v1.13.0.md).

### Breaking
- Boundaries are closed, so touching shapes collide and an edge is inside
- No negative size or radius; the empty circle of a negative radius is gone
- `float64` arithmetic rounded back into `T` changes narrow integer and large `int64` results
- A non-finite `Cast`, a zero divisor and a singular `Inverse` panic
- `Collision*` become methods, `AssertRect` is `AssertRectangle`, and `Assert*` take a shape value
- `String`, `Line` JSON keys and the `Direction` and `Axis` encodings change form
- `Polygon.Center` is the area centroid
- `Directions` and `Axes` are functions; `Normalize` and `Direction.Unit` give an axis-aligned unit vector
- Fixed answers change: `Circle.Bounds`, `Rectangle.Inset`, `FlatTop` and `Matrix.Unscale`

### Added
- `Intersects` and `Intersection` between shapes, and `Contains`, `DistanceTo` and `DistanceSquaredTo` on every shape
- `Polygon` measurement and transforms: `Area`, `Perimeter`, `Edges`, `Bounds`, `Rotate`, `Transform`
- `Unscale`, `Lerp`, `Canonical` and `AlignTo` across the shapes, with gaps filled on `Line`, `Vector` and `Size`
- `ShearMatrix`, `ReflectionMatrix` and the matrix queries
- Tolerance, angle and parsing helpers in `math.go`

### Changed
- `RegularPolygon` measures without building its vertices
- Every shape's `String` and JSON follow one form

### Fixed
- `Circle.Bounds`, `Rectangle.Inset`, `Axis.Project`, `Vector.Normalize`, `NormalizeAngle`, `Matrix.Unscale`, `Polygon.UnmarshalJSON` and `Cast` on defined integer types


## [v1.12.0](https://github.com/gravitton/geometry/compare/v1.11.0...v1.12.0) (2026-08-26)

### Added
- `Point.Compare(point) int` – orders points by X and then by Y in the `cmp.Compare` convention, for `slices.SortFunc` and `slices.BinarySearchFunc`. The comparison is exact and does not apply the `Delta` tolerance `Point.Equal` uses, since a tolerant comparison is not transitive and would leave a sort no valid ordering


## [v1.11.0](https://github.com/gravitton/geometry/compare/v1.10.0...v1.11.0) (2026-08-26)

### Changed
- **breaking** `Direction` constants are renumbered to run by increasing angle — `Right`, `DownRight`, `Down`, `DownLeft`, `Left`, `UpLeft`, `Up`, `UpRight` — so a positive `Rotate` step turns the same way as a positive `Vector.Rotate` angle: counterclockwise in math coordinates, clockwise as drawn on a screen with Y pointing down. Previously the order ran the opposite way and `DirectionFromAngle` negated its input to compensate
- **breaking** `Directions`, `CardinalDirections`, and `DiagonalDirections` follow the new order
- **breaking** `Rectangle.Vertices` and `Rectangle.Edges` now wind by increasing angle, matching `Directions` and `RegularPolygon.Vertices` — clockwise as drawn on a screen with Y pointing down. `Rectangle.Polygon()` winds the same way as a result
- **breaking** `Rectangle.TopEdge`, `RightEdge`, `BottomEdge`, and `LeftEdge` are reversed so the edges still form a closed chain in the new winding
- `DirectionFromAngle` no longer negates its argument, now that direction numbering follows the angle directly

### Fixed
- `Direction.Rotate` documentation had the screen sense inverted — it claimed positive steps appear clockwise while the old ordering made them appear counterclockwise
- `RegularPolygon.Vertices` documentation claimed counter-clockwise winding; it winds by increasing angle, which is clockwise as drawn
- `Direction.Angle`, `Vector.Rotate`, `VectorFromAngle`, `Rectangle.Vertices`, and `Rectangle.Edges` now state which convention their angles and winding use


## [v1.10.0](https://github.com/gravitton/geometry/compare/v1.9.0...v1.10.0) (2026-08-26)

### Added
- `Integer` and `Float` constraints – split out of `Number`, which is now `Integer | Float`
- `Mod[T Integer](n, m T) T` – wraps `n` into `[0, m)`, correctly for negative `n`
- `Axis` – names one of the two coordinate axes, or `AxisNone`, with methods for writing orientation-agnostic code in terms of "along" and "across"
- `Direction` – one of the eight neighbor directions on a square lattice, or `DirectionNone`, ordered counterclockwise from `DirectionRight`
- `East`/`North`/`West`/`South` (and diagonals) and `Top`/`Bottom`/`Left`/`Right`/`TopLeft`/`TopRight`/`BottomLeft`/`BottomRight` – aliases for lattice code and edge/corner aliases for rectangle anchors
- `Directions`, `CardinalDirections`, `DiagonalDirections`, `Axes` – the direction and axis sets in counterclockwise order
- `DirectionFromAngle(angle float64) Direction` – returns the direction nearest to an angle
- `Vector.Direction() Direction` – returns the direction nearest to a vector, or `DirectionNone` for the zero vector
- `Rectangle.Anchor(direction Direction) Point[T]` – returns a corner for diagonals and an edge midpoint for cardinals, unifying `TopLeft`, `TopRight`, `BottomLeft`, and `BottomRight`
- `Rectangle.Top()`, `Rectangle.Bottom()`, `Rectangle.Left()`, `Rectangle.Right()` – edge-midpoint accessors completing the corner accessor family
- `Rectangle.TopEdge()`, `Rectangle.BottomEdge()`, `Rectangle.LeftEdge()`, `Rectangle.RightEdge()` – dedicated edge accessors, which `Edges()` now composes
- `Circle.Anchor(direction Direction) Point[T]` – returns the boundary point in the given direction from the center, or the center for `DirectionNone`
- `VectorFromAngleSize[T](angle float64, size Size[T]) Vector[T]` – returns the point at the given angle on an ellipse with the given semi-axes, `(width*cos, height*sin)`; `VectorFromAngle` is now the square-size case of it

### Changed
- **breaking** `Direction[T](x T) T` renamed to `Sign[T](x T) T`, freeing the name for the new `Direction` type
- **breaking** `Line.Direction() Vector[T]` renamed to `Line.Vector()`, since it returns the start-to-end vector rather than a `Direction`
- **breaking** `Line.Reversed()` renamed to `Line.Reverse()`, matching the imperative naming of every other immutable method
- **breaking** `DirectionFromAxes(up, down, left, right bool)` now returns `Direction` instead of `Vector[float64]`
- **breaking** `RectFromMin`, `RectFromMax`, `RectFromMinMax`, `RectFromSize`, `RectFromImage` renamed to `RectangleFrom…`, so every `From` constructor uses its full type name like `PointFromImage` and `VectorFromAngle`
- Require Go 1.27
- `Assert*` helpers take `assert.Testing` instead of `*testing.T`, matching the interface `gravitton/assert` already uses; existing calls passing `*testing.T` are unaffected

### Removed
- **breaking** `UpVector`, `DownVector`, `LeftVector`, `RightVector`, `UpLeftVector`, `UpRightVector`, `DownLeftVector`, `DownRightVector` removed – superseded by `DirectionX.Unit[T]()`

### Fixed
- `Matrix.Int()` now rounds to the nearest integer via `Cast` instead of truncating toward zero, matching every other `Int()` conversion
- `RegularPolygon.Vertices` now rounds after scaling by the size instead of rounding a unit vector first, so integer vertices land within half a unit of the exact position (previously up to 1.5 units off at non-right angles)


## [v1.9.0](https://github.com/gravitton/geometry/compare/v1.8.1...v1.9.0) (2026-05-29)

### Added
- `Parse[T Number](s string) (T, error)` – parses a string into any `Number` type using `strconv.ParseInt` (with correct bit size) for integer types and `strconv.ParseFloat` for float types
- `ParseSize[T Number](s string) (Size[T], error)` – parses a size string in `"WxH"` form into `Size[T]`


## [v1.8.1](https://github.com/gravitton/geometry/compare/v1.8.0...v1.8.1) (2026-05-22)

### Fixed
- `RegularPolygonOrientationAngle` with `PointyTop` now returns `-π/2` instead of `π/2`, correctly placing the first vertex at the visual top in the library's +Y-down coordinate system


## [v1.8.0](https://github.com/gravitton/geometry/compare/v1.7.0...v1.8.0) (2026-05-12)

### Added
- `DirectionFromAxes(up, down, left, right bool) Vector[float64]` – returns the unit direction vector for the given axis inputs; cancels opposite directions, normalizes diagonals
- `Line.Vertices() []Point[T]` – returns `[Start, End]` as a slice


## [v1.7.0](https://github.com/gravitton/geometry/compare/v1.6.0...v1.7.0) (2026-05-09)

### Added
- `RectFromMax` – constructor for `Rectangle` from max (bottom-right) point and size
- `Direction[T](x T) T` – returns the sign of a number: `1`, `-1`, or `0`
- `Vector.Round() Vector[T]` – returns a new vector with each component rounded to the nearest integer
- `Vector.Floor() Vector[T]` – returns a new vector with each component rounded down
- `Vector.Ceil() Vector[T]` – returns a new vector with each component rounded up


## [v1.6.0](https://github.com/gravitton/geometry/compare/v1.5.0...v1.6.0) (2026-05-03)

### Added
- `RegPolWithOrientation` – constructor for `RegularPolygon` with orientation

### Changed
- **breaking** `Matrix[T Number]` — `Matrix` is now generic over the full `Number` constraint (was restricted to `float64`), so every use of the bare type name takes a type argument


## [v1.5.0](https://github.com/gravitton/geometry/compare/v1.4.0...v1.5.0) (2026-04-25)

### Added
- `Point.ChebyshevDistanceTo(point Point[T]) T` — returns the Chebyshev (chessboard) distance: `max(|dx|, |dy|)`
- `Point.OctileDistanceTo(point Point[T]) float64` — returns the Octile distance for grid pathfinding where diagonals cost √2: `max(dx, dy) + (√2-1) * min(dx, dy)`
- `Round[T]`, `Floor[T]`, `Ceil[T]` generic free functions in `math.go` (same pattern as `Abs[T]`)

### Changed
- `Point.Round`, `Point.Floor`, `Point.Ceil` now delegate to the new `Round`, `Floor`, `Ceil` free functions


## [v1.4.0](https://github.com/gravitton/geometry/compare/v1.3.0...v1.4.0) (2026-04-25)

### Added
- `Point.ManhattanDistanceTo(point Point[T]) T` — returns the Manhattan (taxicab) distance between two points


## [v1.3.0](https://github.com/gravitton/geometry/compare/v1.2.0...v1.3.0) (2026-04-25)

### Added
- `NormalizeAngle(angle float64) float64` utility function — normalizes any angle to `[0, 2π)`
- `GOEXPERIMENT=jsonv2` requirement documented in `README.md`; `json:",inline"` struct tags are intentional and valid under jsonv2

### Fixed
- `RegularPolygon.Bounds` now computes the exact bounding rectangle from actual vertices instead of always returning the full bounding circle
- `RegularPolygon.Rotate` normalizes the stored angle to `[0, 2π)` after each rotation to prevent floating-point drift
- `Size.AspectRatio` returns `0` when `Height` is zero (previously returned `+Inf`)

### Changed
- Methods that produce imprecise results for integer `T` are now documented with a note in their comments: `Vector.Normalize`, `Vector.Rotate`, `Vector.Resize`, `VectorFromAngle`, `Point.Transform`, `Vector.Transform`, `RegularPolygon.Vertices`, `Polygon.Center`
- `Rectangle.Max` comment clarifies the `w-w/2` formula used for correct pixel span with odd integer sizes


## [v1.2.0](https://github.com/gravitton/geometry/compare/v1.1.1...v1.2.0) (2026-04-19)

### Added
- `Point.Abs()`, `Point.Round()`, `Point.Floor()`, `Point.Ceil()` methods
- `Size.Unscale(factor)`, `Size.UnscaleXY(factorX, factorY)`, `Size.AtLeast(size)`, `Size.AtMost(size)` methods
- `RegularPolygon.Translate(vector)` method
- `Pol[T]` shorthand constructor for `Polygon`
- `Sqrt3` and `OneOverSqrt2` constants
- `Polygon.UnmarshalJSON` support

### Changed
- **breaking** Renamed `PointTop` → `PointyTop` in `RegularPolygon` orientation constants
- **breaking** `Shrink` and `ShrinkXY` now clamp to `0` — negative dimensions are no longer possible
- Updated minimum Go version to 1.26

### Fixed
- `PadXY` parameter order corrected
- Logic errors and typos in comments across multiple files


## [v1.1.1](https://github.com/gravitton/geometry/compare/v1.1.0...v1.1.1) (2025-10-27)

### Fixed
- Move Assert helper methods to `geom` package


## [v1.1.0](https://github.com/gravitton/geometry/compare/v1.0.0...v1.1.0) (2025-10-27)

### Updated
- Make Assert helper methods public


## [v1.0.0](https://github.com/gravitton/geometry/commits/v1.0.0) (2025-10-17)

### Added
- Added new generic geometry primitives:
  - `Point`
  - `Vector`
  - `Size`
  - `Line`
  - `Circle`
  - `Rectangle`
  - `Polygon`
  - `RegularPolygon`
  - `Matrix`
  - `Padding`
- Added type alias packages `ints` for `Int` and `floats` as `float64`
- Added collision detection functions
