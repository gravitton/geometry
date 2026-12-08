# Benchmarks

`gravitton/geometry` against the maintained collision libraries of Go for games, on the queries
where they answer the same question. Every benchmark has a test beside it that checks each library
gives `gravitton/geometry`'s answer on the same input, so a timing never compares different work.

```sh
cd docs/benchmarks
go test .                                                    # the answers agree
go test -run '^$' -bench . -benchmem -count 10 > bench.txt   # the timings
go run ./tables < bench.txt                                  # the tables, medians of the runs
```

`go run ./tables` writes the tables below and those of the package's README between their
`benchmarks` markers. This is its own module, so `gravitton/geometry` gains no dependency. CI runs
the agreement tests, under the race detector, and never compares timings.

## Compared

| Library                                                 | Last release | Compared on                         |
|---------------------------------------------------------|--------------|-------------------------------------|
| [gopxl/pixel](https://github.com/gopxl/pixel)           | 2024         | box and circle collisions, hits     |
| [jakecoffman/cp](https://github.com/jakecoffman/cp)     | 2025         | collisions, hits, containment       |
| [setanarut/coll](https://github.com/setanarut/coll)     | 2026         | box collisions, circle hits, sweeps |
| [solarlune/resolv](https://github.com/solarlune/resolv) | 2024         | collisions                          |

`jakecoffman/cp` is the Go port of the Chipmunk physics engine, whose collision tests are the
closest to `gravitton/geometry`'s; `solarlune/resolv` is a collision library for games, unchanged
since its last release; `gopxl/pixel` is the maintained fork of the Pixel game library, with
intersections of its circles, rectangles and lines; and `setanarut/coll` tests boxes, circles and
segments for overlaps and sweeps in closed form.

## Left out

| Library                                                                   | Why                                                                                 |
|---------------------------------------------------------------------------|-------------------------------------------------------------------------------------|
| [ByteArena/box2d](https://github.com/ByteArena/box2d)                     | Unchanged since 2020.                                                               |
| [tidwall/geometry](https://github.com/tidwall/geometry)                   | Archived in 2022.                                                                   |
| [paulmach/orb](https://github.com/paulmach/orb)                           | Geometry of maps: features and simplification of geographic data.                   |
| [peterstace/simplefeatures](https://github.com/peterstace/simplefeatures) | Geometry of maps: the OGC simple features and their overlays.                       |
| [twpayne/go-geom](https://github.com/twpayne/go-geom)                     | Geometry of maps: geospatial features and their encodings.                          |
| [tdewolff/canvas](https://github.com/tdewolff/canvas)                     | Paths of vector graphics, built for drawing.                                        |
| [golang/geo](https://github.com/golang/geo)                               | Geometry on the sphere; its planar `r2` holds points and rectangles alone.          |
| [go-gl/mathgl](https://github.com/go-gl/mathgl)                           | Vectors and matrices alone.                                                         |
| [quasilyte/gmath](https://github.com/quasilyte/gmath)                     | Vectors and rectangles alone.                                                       |
| [gonum `spatial/r2`](https://pkg.go.dev/gonum.org/v1/gonum/spatial/r2)    | Vectors, boxes and triangles alone.                                                 |
| [hajimehoshi/ebiten](https://github.com/hajimehoshi/ebiten)'s `GeoM`      | A matrix alone, in a package that brings the whole engine and its graphics drivers. |
| `setanarut/coll`'s `BoxCircleSweep2`                                      | Stops a box at the bounds of the circle, before its corner reaches the circle.      |

No maintained game library has a capsule, ellipse, arc or sector, or a polygon that is not convex.

## Results

Go 1.27, medians of the runs, a call each; the best of each column is in bold, and "vs fastest"
is how much longer a call takes than the fastest library's.

<!-- benchmarks -->

### Collide

Whether two shapes overlap and by how much, the depth checked to a millionth. The benchmark and the
test that the libraries agree are in [collide_test.go](collide_test.go).

`jakecoffman/cp` and `solarlune/resolv` are given the box as a polygon of its four corners, and
`jakecoffman/cp` gives a signed distance, so the test compares its size. `gopxl/pixel` gives the
vector that parts a circle from a rectangle, so the test compares its length.

`setanarut/coll` and `gopxl/pixel` compare raw floats and give a normal and a depth alone,
`setanarut/coll` for boxes held as a center and half sizes, so a test is a few instructions.
`gravitton/geometry` takes a tolerance from the magnitude of what it compares, so shapes that touch
meet, and places the points of contact, rounded once into the coordinate type. `jakecoffman/cp`
computes the vertices and normals of a polygon once, when its shape is updated, and reads them in
every query, where a `gravitton/geometry` polygon is its vertices alone and finds its edges again in
each call; between two polygons both search the supports of the shapes, `gravitton/geometry` walking
every vertex for each. `jakecoffman/cp` meets a box as any polygon, and it and `solarlune/resolv`
allocate in every call.

#### Box and box

Two axis-aligned boxes overlapping by less across than along.

| Library            |     Time | vs fastest |  Memory | Allocations |
|--------------------|---------:|-----------:|--------:|------------:|
| gravitton/geometry |    12 ns |       4.8× |   **0** |       **0** |
| jakecoffman/cp     |   231 ns |        92× |   272 B |           2 |
| setanarut/coll     | **3 ns** |          – |   **0** |       **0** |
| solarlune/resolv   |   1.2 µs |       468× | 2.9 KiB |          41 |

#### Box and circle

An axis-aligned box and a circle of radius 1 over its corner.

| Library            |     Time | vs fastest |  Memory | Allocations |
|--------------------|---------:|-----------:|--------:|------------:|
| gravitton/geometry |    41 ns |        14× |   **0** |       **0** |
| gopxl/pixel        |    24 ns |       8.0× |   **0** |       **0** |
| jakecoffman/cp     |   176 ns |        60× |   272 B |           2 |
| setanarut/coll     | **3 ns** |          – |   **0** |       **0** |
| solarlune/resolv   |   598 ns |       202× | 1.3 KiB |          24 |

#### Polygon and circle

A regular octagon of radius 2 and a circle of radius 1 overlapping its edge.

| Library            |       Time | vs fastest |  Memory | Allocations |
|--------------------|-----------:|-----------:|--------:|------------:|
| gravitton/geometry |     318 ns |       +48% |   **0** |       **0** |
| jakecoffman/cp     | **215 ns** |          – |   272 B |           2 |
| solarlune/resolv   |     1.3 µs |       6.0× | 3.8 KiB |          43 |

#### Polygon and polygon

Two regular octagons of radius 2, the second turned by a sixteenth of a turn.

| Library            |       Time | vs fastest | Memory | Allocations |
|--------------------|-----------:|-----------:|-------:|------------:|
| gravitton/geometry |     922 ns |       2.3× |  **0** |       **0** |
| jakecoffman/cp     | **401 ns** |          – |  784 B |           4 |
| solarlune/resolv   |     3.9 µs |       9.8× | 13 KiB |         125 |

### Hit

Where a segment first meets a shape, the fraction along it checked to a trillionth. The benchmark
and the test that the libraries agree are in [hit_test.go](hit_test.go).

`gopxl/pixel` and `setanarut/coll` give the points where the segment crosses the boundary, so the
test takes the fraction of the one nearest the start; `jakecoffman/cp` is given the box as a polygon
of its four corners.

`jakecoffman/cp` clips the segment by the lines of the edges it computed when its shape was updated.
`gravitton/geometry` finds the edges again, passes over those the segment cannot reach, and tests
the rest for a crossing on exact signs and a touch within the tolerance, placing the point on the
boundary. `setanarut/coll` solves the circle with no tolerance, and it and `gopxl/pixel` return
their points in a slice they allocate.

#### Box

A segment crossing an axis-aligned square of side 4.

| Library            |      Time | vs fastest | Memory | Allocations |
|--------------------|----------:|-----------:|-------:|------------:|
| gravitton/geometry |    129 ns |       +69% |  **0** |       **0** |
| gopxl/pixel        |    169 ns |       2.2× |   36 B |           1 |
| jakecoffman/cp     | **77 ns** |          – |  144 B |           3 |

#### Circle

A segment crossing a circle of radius 2.

| Library            |      Time | vs fastest | Memory | Allocations |
|--------------------|----------:|-----------:|-------:|------------:|
| gravitton/geometry |     62 ns |       4.3× |  **0** |       **0** |
| gopxl/pixel        |     54 ns |       3.8× |   32 B |           1 |
| jakecoffman/cp     |     50 ns |       3.5× |  144 B |           3 |
| setanarut/coll     | **14 ns** |          – |   32 B |           1 |

#### Polygon

A segment crossing a regular octagon of radius 2.

| Library            |       Time | vs fastest | Memory | Allocations |
|--------------------|-----------:|-----------:|-------:|------------:|
| gravitton/geometry |     161 ns |       +35% |  **0** |       **0** |
| jakecoffman/cp     | **119 ns** |          – |  144 B |           3 |

### Sweep

Where a shape moving by a vector first touches one standing still, the fraction of the motion
checked to a ten-millionth. The benchmark and the test that the libraries agree are in
[sweep_test.go](sweep_test.go).

`setanarut/coll` stops a box a hundred-millionth of the motion short of the touch.

`setanarut/coll` casts the center of the moving box at the other grown by its half sizes, and solves
the circles by one quadratic, giving the time and the normal alone. `gravitton/geometry` first
checks that the shapes do not intersect already, then casts within the tolerance and places the
point touched on the boundary.

#### Box and wall

A square of side 2 moving by a vector onto a tall box standing still.

| Library            |     Time | vs fastest | Memory | Allocations |
|--------------------|---------:|-----------:|-------:|------------:|
| gravitton/geometry |    28 ns |       5.5× |  **0** |       **0** |
| setanarut/coll     | **5 ns** |          – |  **0** |       **0** |

#### Circle and circle

A circle of radius 1 moving by a vector onto a circle of radius 1 standing still.

| Library            |     Time | vs fastest | Memory | Allocations |
|--------------------|---------:|-----------:|-------:|------------:|
| gravitton/geometry |   117 ns |        15× |  **0** |       **0** |
| setanarut/coll     | **8 ns** |          – |  **0** |       **0** |

### Contains

Whether each of 256 points scattered over a square of side 22 is inside a polygon; the time is for
all of them. The benchmark and the test that the libraries agree are in
[contains_test.go](contains_test.go).

`jakecoffman/cp` answers through the signed distance of a point query, which also finds the nearest
point of the boundary and allocates for each point, a point inside where the distance is not
positive. `gravitton/geometry` walks the edges once for the distance to the boundary and the side of
the point, and allocates nothing.

#### Octagon

A regular octagon of radius 10.

| Library            |      Time | vs fastest | Memory | Allocations |
|--------------------|----------:|-----------:|-------:|------------:|
| gravitton/geometry | **16 µs** |          – |  **0** |       **0** |
| jakecoffman/cp     |     31 µs |       +95% | 12 KiB |         256 |

#### 64-gon

A regular polygon of 64 vertices and radius 10.

| Library            |       Time | vs fastest | Memory | Allocations |
|--------------------|-----------:|-----------:|-------:|------------:|
| gravitton/geometry | **104 µs** |          – |  **0** |       **0** |
| jakecoffman/cp     |     172 µs |       +65% | 12 KiB |         256 |

<!-- /benchmarks -->
