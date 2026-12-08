package main

import (
	"bufio"
	"cmp"
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

func main() {
	parsed, err := parseResults(os.Stdin)
	if err != nil {
		log.Fatal(err)
	}

	for _, p := range pages {
		if err := p.write(parsed); err != nil {
			log.Fatal(err)
		}
	}
}

type page struct {
	path   string
	base   string
	groups []group
}

func (p page) write(r results) error {
	text, err := os.ReadFile(p.path)
	if err != nil {
		return err
	}

	before, rest, found := strings.Cut(string(text), startMarker)
	if !found {
		return fmt.Errorf("tables: %s has no %s", p.path, startMarker)
	}
	_, after, found := strings.Cut(rest, endMarker)
	if !found {
		return fmt.Errorf("tables: %s has no %s", p.path, endMarker)
	}

	var tables strings.Builder
	for _, g := range p.groups {
		if err := g.write(&tables, r, p.base); err != nil {
			return err
		}
	}

	return os.WriteFile(p.path, []byte(before+startMarker+"\n"+tables.String()+"\n"+endMarker+after), 0o644)
}

type group struct {
	benchmark   string
	title       string
	description string
	source      string
	notes       []string
}

func (g group) write(w io.Writer, r results, base string) error {
	inputs := r.inputs(g.benchmark)
	if len(inputs) == 0 {
		return nil
	}

	fmt.Fprintf(w, "\n### %s\n\n%s\n", g.title, wrap(fmt.Sprintf("%s The benchmark and the test that the libraries agree are in [%s](%s).", g.description, g.source, base+g.source)))
	for _, note := range g.notes {
		fmt.Fprintf(w, "\n%s\n", wrap(note))
	}
	if len(inputs) == 1 {
		fmt.Fprintln(w)
		r.writeTable(w, g.benchmark, inputs[0])
		return nil
	}

	for _, input := range inputs {
		m, found := descriptions[input]
		if !found {
			return fmt.Errorf("tables: input %s has no title", input)
		}

		fmt.Fprintf(w, "\n#### %s\n\n%s\n\n", m.title, wrap(m.description))
		r.writeTable(w, g.benchmark, input)
	}

	return nil
}

func wrap(text string) string {
	var lines []string
	line := ""
	for _, word := range strings.Fields(text) {
		if line != "" && utf8.RuneCountInString(line)+1+utf8.RuneCountInString(word) > lineWidth {
			lines = append(lines, line)
			line = ""
		}
		if line != "" {
			line += " "
		}
		line += word
	}

	return strings.Join(append(lines, line), "\n")
}

type inputInfo struct {
	title       string
	description string
}

type metric int

const (
	metricTime metric = iota
	metricMemory
	metricAllocations
)

func metrics() [3]metric {
	return [3]metric{metricTime, metricMemory, metricAllocations}
}

func (m metric) format(value float64) string {
	switch m {
	case metricTime:
		return scaled(value, 1000, []string{" ns", " µs", " ms", " s"})
	case metricMemory:
		return scaled(value, 1024, []string{" B", " KiB", " MiB", " GiB"})
	case metricAllocations:
		return scaled(value, 1000, []string{"", "k", "M", "G"})
	default:
		return ""
	}
}

func (m metric) String() string {
	switch m {
	case metricTime:
		return "Time"
	case metricMemory:
		return "Memory"
	case metricAllocations:
		return "Allocations"
	default:
		return ""
	}
}

func scaled(value, base float64, units []string) string {
	if value == 0 {
		return "0"
	}

	unit := 0
	for value >= base && unit < len(units)-1 {
		value /= base
		unit++
	}
	if unit > 0 && value < 10 {
		return strconv.FormatFloat(value, 'f', 1, 64) + units[unit]
	}

	return strconv.FormatFloat(value, 'f', 0, 64) + units[unit]
}

type results struct {
	keys    []key
	samples map[key][][3]float64
}

func parseResults(r io.Reader) (results, error) {
	parsed := results{samples: map[key][][3]float64{}}
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		match := benchmarkLine.FindStringSubmatch(scanner.Text())
		if match == nil {
			continue
		}

		var sample [3]float64
		for i := range sample {
			value, err := strconv.ParseFloat(match[4+i], 64)
			if err != nil {
				return results{}, err
			}
			sample[i] = value
		}

		k := key{match[1], match[2], match[3]}
		if _, seen := parsed.samples[k]; !seen {
			parsed.keys = append(parsed.keys, k)
		}
		parsed.samples[k] = append(parsed.samples[k], sample)
	}

	return parsed, scanner.Err()
}

func (r results) inputs(benchmark string) []string {
	var inputs []string
	for _, k := range r.keys {
		if k.benchmark == benchmark && !slices.Contains(inputs, k.input) {
			inputs = append(inputs, k.input)
		}
	}

	return inputs
}

func (r results) writeTable(w io.Writer, benchmark, input string) {
	var rows []row
	for _, l := range libraries {
		if medians, ok := r.medians(key{benchmark, input, l.key}); ok {
			rows = append(rows, row{l.name, medians})
		}
	}

	var best [3]float64
	for _, m := range metrics() {
		best[m] = slices.MinFunc(rows, func(a, b row) int {
			return cmp.Compare(a.medians[m], b.medians[m])
		}).medians[m]
	}

	cells := [][]string{{"Library"}}
	for _, m := range metrics() {
		cells[0] = append(cells[0], m.String())
		if m == metricTime {
			cells[0] = append(cells[0], "vs fastest")
		}
	}
	for _, row := range rows {
		line := []string{row.library}
		for _, m := range metrics() {
			value := m.format(row.medians[m])
			if row.medians[m] == best[m] {
				value = "**" + value + "**"
			}
			line = append(line, value)
			if m == metricTime {
				line = append(line, behind(row.medians[m], best[m]))
			}
		}
		cells = append(cells, line)
	}

	writeCells(w, cells)
}

// behind returns how much longer a time is than the fastest: a dash for the fastest, the share
// more up to twice it, and the multiple beyond, to a tenth below ten.
func behind(time, fastest float64) string {
	ratio := time / fastest
	switch {
	case ratio == 1:
		return "–"
	case ratio < 2:
		return "+" + strconv.FormatFloat((ratio-1)*100, 'f', 0, 64) + "%"
	case ratio < 10:
		return strconv.FormatFloat(ratio, 'f', 1, 64) + "×"
	default:
		return scaled(ratio, 1000, []string{"×", "k×", "M×"})
	}
}

func (r results) medians(k key) ([3]float64, bool) {
	samples := r.samples[k]
	if len(samples) == 0 {
		return [3]float64{}, false
	}

	var medians [3]float64
	for _, m := range metrics() {
		values := make([]float64, len(samples))
		for i, sample := range samples {
			values[i] = sample[m]
		}
		slices.Sort(values)

		middle := len(values) / 2
		medians[m] = values[middle]
		if len(values)%2 == 0 {
			medians[m] = (values[middle-1] + values[middle]) / 2
		}
	}

	return medians, true
}

func writeCells(w io.Writer, cells [][]string) {
	widths := make([]int, len(cells[0]))
	for _, line := range cells {
		for i, cell := range line {
			widths[i] = max(widths[i], utf8.RuneCountInString(cell))
		}
	}

	for i, line := range cells {
		padded := make([]string, len(line))
		for j, cell := range line {
			padded[j] = pad(cell, widths[j], j > 0)
		}
		fmt.Fprintf(w, "| %s |\n", strings.Join(padded, " | "))

		if i == 0 {
			rules := make([]string, len(line))
			for j := range line {
				rules[j] = rule(widths[j], j > 0)
			}
			fmt.Fprintf(w, "|%s|\n", strings.Join(rules, "|"))
		}
	}
}

func pad(cell string, width int, right bool) string {
	space := strings.Repeat(" ", width-utf8.RuneCountInString(cell))
	if right {
		return space + cell
	}

	return cell + space
}

func rule(width int, right bool) string {
	if right {
		return strings.Repeat("-", width+1) + ":"
	}

	return strings.Repeat("-", width+2)
}

type key struct {
	benchmark string
	input     string
	library   string
}

type row struct {
	library string
	medians [3]float64
}

type library struct {
	key  string
	name string
}

const (
	lineWidth   = 100
	startMarker = "<!-- benchmarks -->"
	endMarker   = "<!-- /benchmarks -->"
)

var (
	benchmarkLine = regexp.MustCompile(`^Benchmark(\w+)/([^/\s]+)/(\S+?)(?:-\d+)?\s+\d+\s+([\d.]+) ns/op\s+([\d.]+) B/op\s+([\d.]+) allocs/op`)

	libraries = []library{
		{key: "gravitton/geometry", name: "gravitton/geometry"},
		{key: "gopxl/pixel", name: "gopxl/pixel"},
		{key: "jakecoffman/cp", name: "jakecoffman/cp"},
		{key: "setanarut/coll", name: "setanarut/coll"},
		{key: "solarlune/resolv", name: "solarlune/resolv"},
	}

	descriptions = map[string]inputInfo{
		"box-box": {
			title:       "Box and box",
			description: "Two axis-aligned boxes overlapping by less across than along.",
		},
		"box-circle": {
			title:       "Box and circle",
			description: "An axis-aligned box and a circle of radius 1 over its corner.",
		},
		"polygon-circle": {
			title:       "Polygon and circle",
			description: "A regular octagon of radius 2 and a circle of radius 1 overlapping its edge.",
		},
		"polygon-polygon": {
			title:       "Polygon and polygon",
			description: "Two regular octagons of radius 2, the second turned by a sixteenth of a turn.",
		},
		"box": {
			title:       "Box",
			description: "A segment crossing an axis-aligned square of side 4.",
		},
		"circle": {
			title:       "Circle",
			description: "A segment crossing a circle of radius 2.",
		},
		"polygon": {
			title:       "Polygon",
			description: "A segment crossing a regular octagon of radius 2.",
		},
		"box-wall": {
			title:       "Box and wall",
			description: "A square of side 2 moving by a vector onto a tall box standing still.",
		},
		"circle-circle": {
			title:       "Circle and circle",
			description: "A circle of radius 1 moving by a vector onto a circle of radius 1 standing still.",
		},
		"polygon-8": {
			title:       "Octagon",
			description: "A regular octagon of radius 10.",
		},
		"polygon-64": {
			title:       "64-gon",
			description: "A regular polygon of 64 vertices and radius 10.",
		},
	}

	packageGroups = []group{
		{
			benchmark:   "Collide",
			title:       "Collide",
			description: "Whether two shapes overlap and by how much, the depth checked to a millionth.",
			source:      "collide_test.go",
			notes: []string{
				"`jakecoffman/cp` and `solarlune/resolv` are given the box as a polygon of its four corners, and `jakecoffman/cp` gives a signed distance, so the test compares its size. `gopxl/pixel` gives the vector that parts a circle from a rectangle, so the test compares its length.",
				"`setanarut/coll` and `gopxl/pixel` compare raw floats and give a normal and a depth alone, `setanarut/coll` for boxes held as a center and half sizes, so a test is a few instructions. `gravitton/geometry` takes a tolerance from the magnitude of what it compares, so shapes that touch meet, and places the points of contact, rounded once into the coordinate type. `jakecoffman/cp` computes the vertices and normals of a polygon once, when its shape is updated, and reads them in every query, where a `gravitton/geometry` polygon is its vertices alone and finds its edges again in each call; between two polygons both search the supports of the shapes, `gravitton/geometry` walking every vertex for each. `jakecoffman/cp` meets a box as any polygon, and it and `solarlune/resolv` allocate in every call.",
			},
		},
		{
			benchmark:   "Hit",
			title:       "Hit",
			description: "Where a segment first meets a shape, the fraction along it checked to a trillionth.",
			source:      "hit_test.go",
			notes: []string{
				"`gopxl/pixel` and `setanarut/coll` give the points where the segment crosses the boundary, so the test takes the fraction of the one nearest the start; `jakecoffman/cp` is given the box as a polygon of its four corners.",
				"`jakecoffman/cp` clips the segment by the lines of the edges it computed when its shape was updated. `gravitton/geometry` finds the edges again, passes over those the segment cannot reach, and tests the rest for a crossing on exact signs and a touch within the tolerance, placing the point on the boundary. `setanarut/coll` solves the circle with no tolerance, and it and `gopxl/pixel` return their points in a slice they allocate.",
			},
		},
	}

	moduleGroups = []group{
		{
			benchmark:   "Sweep",
			title:       "Sweep",
			description: "Where a shape moving by a vector first touches one standing still, the fraction of the motion checked to a ten-millionth.",
			source:      "sweep_test.go",
			notes: []string{
				"`setanarut/coll` stops a box a hundred-millionth of the motion short of the touch.",
				"`setanarut/coll` casts the center of the moving box at the other grown by its half sizes, and solves the circles by one quadratic, giving the time and the normal alone. `gravitton/geometry` first checks that the shapes do not intersect already, then casts within the tolerance and places the point touched on the boundary.",
			},
		},
		{
			benchmark:   "Contains",
			title:       "Contains",
			description: "Whether each of 256 points scattered over a square of side 22 is inside a polygon; the time is for all of them.",
			source:      "contains_test.go",
			notes: []string{
				"`jakecoffman/cp` answers through the signed distance of a point query, which also finds the nearest point of the boundary and allocates for each point, a point inside where the distance is not positive. `gravitton/geometry` walks the edges once for the distance to the boundary and the side of the point, and allocates nothing.",
			},
		},
	}

	pages = []page{
		{path: "README.md", groups: slices.Concat(packageGroups, moduleGroups)},
		{path: "../../README.md", base: "docs/benchmarks/", groups: packageGroups},
	}
)
