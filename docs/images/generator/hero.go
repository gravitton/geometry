package main

import (
	"fmt"
	"math"
	"math/rand/v2"

	geom "github.com/gravitton/geometry"
)

const (
	heroSeed   = 203238
	heroTurn   = 90.0
	heroRays   = 3
	heroHits   = 9
	heroDim    = 0.8
	heroThrows = 26000
	heroGap    = 0.36
	heroSkim   = 0.12
	heroReach  = 27.0
	heroStroke = 5.0
)

type body struct {
	shape  geom.Shape[float64]
	center point
	reach  float64
}

func hero(t theme) []*panel {
	center := geom.Pt(16.1, 7.3)
	mass := geom.RegularPolygonWithOrientation(center, geom.SzU(1.25), 6, geom.OrientationPointyTop)
	halo := mass.Scale(1.32)
	bodies := scatter(center, halo)
	light := map[int]float64{}
	var paths [][]point
	for i := range heroRays {
		ray := rayFrom(center, halo, i)
		path, hits := bounce(bodies, ray.Origin, ray.Vector)
		paths = append(paths, path)
		for i, hit := range hits {
			light[hit] = max(light[hit], strengthOf(i))
		}
	}

	p := newPanel(t, "Raycast(ray, shape), vector.Reflect(hit.Normal)")
	sheet := geom.Bx(geom.Pt(0.0, 0.0), geom.Pt(48.0, 16.0))
	p.clip(heroArea().MoveTo(p.scaled(geom.Pt(23.8, 7.5))))
	p.grid(sheet)
	for i, b := range bodies {
		near := fade(b.center.DistanceTo(center), heroReach)
		strength := 0.16 + float64(0.84*near*math.Sqrt(near))
		strength += float64((1 - strength) * math.Sqrt(light[i]))
		p.solid(b.shape, blend(t.page, blend(t.accent, t.cool, light[i]), strength))
	}
	p.solid(halo, t.page)
	for _, path := range paths {
		for i := len(path) - 2; i >= 0; i-- {
			p.line(path[i], path[i+1], style{stroke: blend(t.page, t.cool, strengthOf(i)), width: widthOfRay(i)})
		}
	}
	p.solid(mass, t.ink)

	return []*panel{p}
}

func rayFrom(center point, halo geom.RegularPolygon[float64], i int) geom.Ray[float64] {
	vector := geom.VectorFromAngle(geom.ToRadians(heroTurn+float64(i)*360/heroRays), 1.0)

	return geom.Ray[float64]{Origin: center.Add(vector.Multiply(halo.Radius.Width)), Vector: vector}
}

func widthOfRay(hit int) float64 {
	return 3 * strengthOf(hit)
}

func strengthOf(hit int) float64 {
	strength := 1.0
	for range hit {
		strength *= heroDim
	}

	return strength
}

func blend(from, to string, share float64) string {
	var a, b [3]int
	for i, color := range []string{from, to} {
		channels := []*[3]int{&a, &b}[i]
		if _, err := fmt.Sscanf(color, "#%02x%02x%02x", &channels[0], &channels[1], &channels[2]); err != nil {
			panic(fmt.Sprintf("diagrams: color %s: %v", color, err))
		}
	}

	mixed := [3]int{}
	for i := range mixed {
		mixed[i] = geom.Lerp(a[i], b[i], share)
	}

	return fmt.Sprintf("#%02x%02x%02x", mixed[0], mixed[1], mixed[2])
}

func bounce(bodies []body, from point, vector geom.Vector[float64]) ([]point, []int) {
	path := []point{from}
	var hits []int
	last := -1
	for range heroHits {
		var nearest geom.Hit[float64]
		next := -1
		for i, b := range bodies {
			hit, ok := geom.Raycast(geom.Ray[float64]{Origin: from, Vector: vector}, b.shape)
			if ok && i != last && (next < 0 || hit.Fraction < nearest.Fraction) {
				nearest, next = hit, i
			}
		}
		if next < 0 {
			break
		}
		from, vector, last = nearest.Point, vector.Reflect(nearest.Normal), next
		gap := widthOfRay(len(hits)) / 2
		if _, thin := bodies[next].shape.(geom.Segment[float64]); thin {
			gap += heroStroke / 2
		}
		path = append(path, from.Add(nearest.Normal.Multiply(gap/unit)))
		hits = append(hits, next)
	}

	return path, hits
}

func (p *panel) solid(shape geom.Shape[float64], color string) {
	switch shape := shape.(type) {
	case geom.Circle[float64]:
		p.circle(p.scaled(shape.Center), hundredths(shape.Radius*unit), style{fill: color})
	case geom.Segment[float64]:
		p.line(shape.Start, shape.End, style{stroke: color, width: heroStroke})
	case geom.Capsule[float64]:
		p.area(shape.Polygon(tolerance/10).Points, style{fill: color})
	case geom.Ellipse[float64]:
		p.area(shape.Polygon(tolerance/10).Points, style{fill: color})
	case geom.Sector[float64]:
		p.area(shape.Polygon(tolerance/10).Points, style{fill: color})
	default:
		p.area(outline(shape), style{fill: color})
	}
}

// scatter throws the bodies the rays bounce off, one hit of every ray in turn, and then the rest of
// the crowd around them, as close to the rays as to each other.
func scatter(center point, halo geom.RegularPolygon[float64]) []body {
	random := rand.New(rand.NewPCG(heroSeed, 3))
	var bodies []body
	var trail []geom.Segment[float64]
	free := func(b body) bool {
		if apart(b.shape, halo) < heroGap || touches(b, bodies) {
			return false
		}
		for _, step := range trail {
			if apart(b.shape, step) < heroSkim-heroStroke/unit/2 {
				return false
			}
		}

		return true
	}

	var rays [heroRays]geom.Ray[float64]
	for i := range rays {
		rays[i] = rayFrom(center, halo, i)
	}
	for range heroHits {
		for i, ray := range rays {
			b, hit := target(random, ray, center, free, func(step geom.Segment[float64]) bool {
				return step.DistanceTo(center) > 0.99*halo.Radius.Width && clear(step, bodies, trail)
			})
			bodies = append(bodies, b)
			trail = append(trail, geom.Seg(ray.Origin, hit.Point))
			rays[i] = geom.Ray[float64]{Origin: hit.Point, Vector: ray.Vector.Reflect(hit.Normal)}
		}
	}

	for range heroThrows {
		at := geom.Pt(float64(random.Float64()*(heroWidth/unit+2))-1, float64(random.Float64()*(heroDepth/unit+2))-1)
		if random.Float64() > max(0.4*density(at, center), 0.012) {
			continue
		}
		if b := bodyAt(random, at, center); free(b) {
			bodies = append(bodies, b)
		}
	}

	return bodies
}

func target(random *rand.Rand, ray geom.Ray[float64], center point, free func(body) bool, open func(geom.Segment[float64]) bool) (body, geom.Hit[float64]) {
	view := geom.Bx(geom.Pt(1.3, 1.1), geom.Pt(46.3, 13.9))
	for range 400 {
		far := 1.2 + float64(5*random.Float64()*random.Float64())
		at := ray.Origin.Add(ray.Vector.Multiply(far)).Add(geom.VectorFromAngle(random.Float64()*2*math.Pi, 0.7*random.Float64()))
		b := bodyAt(random, at, center)
		hit, ok := geom.Raycast(ray, b.shape)
		if !ok || !view.Contains(at) || !free(b) || ray.Origin.DistanceTo(hit.Point) < 1.1 {
			continue
		}
		facing := -ray.Vector.Dot(hit.Normal)
		side := hit.Normal.Normal().Multiply(0.16)
		flat := b.shape.DistanceTo(hit.Point.Add(side)) < 0.05 && b.shape.DistanceTo(hit.Point.Add(side.Negate())) < 0.05
		next := hit.Point.Add(ray.Vector.Reflect(hit.Normal).Multiply(2.2))
		if facing > 0.3 && facing < 0.92 && flat && view.Contains(next) && open(geom.Seg(ray.Origin, hit.Point)) && open(geom.Seg(hit.Point, next)) {
			return b, hit
		}
	}

	panic("diagrams: a ray of the hero has nowhere to go")
}

func clear(step geom.Segment[float64], bodies []body, trail []geom.Segment[float64]) bool {
	for _, b := range bodies {
		if apart(b.shape, step) < heroSkim-heroStroke/unit/2 && b.shape.DistanceTo(step.Start) > 1e-6 {
			return false
		}
	}
	for _, other := range trail {
		if other.End != step.Start && geom.Distance[float64](step, other) < 3*heroSkim {
			return false
		}
	}

	return true
}

// apart returns how far the drawn shapes are apart: a segment is drawn as a stroke around it.
func apart(a, b geom.Shape[float64]) float64 {
	away := geom.Distance(a, b)
	for _, shape := range []geom.Shape[float64]{a, b} {
		if _, thin := shape.(geom.Segment[float64]); thin {
			away -= heroStroke / unit / 2
		}
	}

	return away
}

func density(at, center point) float64 {
	far := at.DistanceTo(center) / 11

	return 1 / (1 + float64(far*far*far))
}

func bodyAt(random *rand.Rand, at, center point) body {
	size := 0.44 + float64(0.6*random.Float64()*random.Float64()) + float64(0.1*density(at, center))

	return body{shape: shapeOf(random, at, size), center: at, reach: 1.2 * size}
}

func shapeOf(random *rand.Rand, center point, size float64) geom.Shape[float64] {
	angle := random.Float64() * 2 * math.Pi
	switch random.IntN(9) {
	case 0:
		return geom.Circ(center, 0.8*size)
	case 1:
		half := geom.VectorFromAngle(angle, 0.75*size)
		return geom.Cap(center.Add(half), center.Add(half.Negate()), 0.42*size)
	case 2:
		return geom.Rect(center, geom.Sz(1.75*size, 1.05*size), angle)
	case 3:
		return geom.Rect(center, geom.SzU(1.4*size), angle)
	case 4:
		return geom.RegPol(center, geom.SzU(size), 3, 0, angle)
	case 5:
		return geom.RegPol(center, geom.SzU(0.95*size), 5, 0, angle)
	case 6:
		return geom.Ell(center, geom.Sz(1.1*size, 0.6*size), angle)
	case 7:
		half := geom.VectorFromAngle(angle, 1.05*size)
		return geom.Seg(center.Add(half), center.Add(half.Negate()))
	default:
		return geom.Sect(center, 1.1*size, angle, geom.ToRadians(60+float64(115*random.Float64())))
	}
}

func touches(b body, bodies []body) bool {
	for _, other := range bodies {
		if b.center.DistanceTo(other.center) < b.reach+other.reach+heroGap && apart(b.shape, other.shape) < heroGap {
			return true
		}
	}

	return false
}
