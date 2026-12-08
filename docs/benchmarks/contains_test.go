package benchmarks

import (
	"fmt"
	"testing"

	"github.com/jakecoffman/cp/v2"

	"github.com/gravitton/assert"
	geom "github.com/gravitton/geometry"
)

func TestContains(t *testing.T) {
	testImplementations(t, containsInputs(), assertContains)
}

func BenchmarkContains(b *testing.B) {
	benchmarkImplementations(b, containsInputs())
}

func assertContains(t *testing.T, got, want []bool) {
	t.Helper()

	for i, at := range containsQueries {
		if !assert.Equal(t, got[i], want[i], at.String()+": ") {
			return
		}
	}
}

func containsInputs() []input[[]bool] {
	inputs := make([]input[[]bool], 0, len(polygonSizes))
	for _, n := range polygonSizes {
		vertices := regular(geom.Pt(0.0, 0.0), 10, 0, n)
		inputs = append(inputs, input[[]bool]{
			name: fmt.Sprintf("polygon-%d", n),
			implementations: func() []implementation[[]bool] {
				return []implementation[[]bool]{
					geomContains(vertices),
					cpContains(vertices),
				}
			},
		})
	}

	return inputs
}

func geomContains(vertices []point) implementation[[]bool] {
	polygon := geom.Pol(vertices)

	return containment(gravittonGeometry, polygon.Contains)
}

func cpContains(vertices []point) implementation[[]bool] {
	shape := cpPolygon(vertices)

	return containment(jakecoffmanCp, func(at point) bool {
		return shape.PointQuery(cp.Vector{X: at.X, Y: at.Y}).Distance <= 0
	})
}

func containment(library string, contains func(at point) bool) implementation[[]bool] {
	return implementation[[]bool]{
		library: library,
		measure: func() {
			for _, at := range containsQueries {
				if contains(at) {
					sink++
				}
			}
		},
		answer: func() []bool {
			inside := make([]bool, len(containsQueries))
			for i, at := range containsQueries {
				inside[i] = contains(at)
			}

			return inside
		},
	}
}

var (
	polygonSizes    = []int{8, 64}
	containsQueries = scattered(256, 11)
)
