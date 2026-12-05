/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"fmt"
	"maps"
	"math"
	"slices"

	"github.com/pschlump/pluto/g_lib"
	"github.com/pschlump/pluto/r_tree"
)

func validateGeoField(field Field) error {
	if field.Text != "" || field.Number != 0 {
		return fmt.Errorf("%w: %q mixes spatial and other values", ErrInvalidField, field.Name)
	}
	expected := 0
	switch field.Kind {
	case GeoPointKind, XYPointKind:
		expected = 2
	case GeoBoxKind, XYBoxKind:
		expected = 4
	default:
		if len(field.Vector) < 6 || len(field.Vector)%2 != 0 {
			return fmt.Errorf("%w: polygon %q needs at least three vertices", ErrInvalidField, field.Name)
		}
	}
	if expected != 0 && len(field.Vector) != expected {
		return fmt.Errorf("%w: spatial field %q has %d values, want %d", ErrInvalidField, field.Name, len(field.Vector), expected)
	}
	for _, value := range field.Vector {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return fmt.Errorf("%w: non-finite spatial field %q", ErrInvalidField, field.Name)
		}
	}
	if isGeoKind(field.Kind) {
		for index := 0; index < len(field.Vector); index += 2 {
			if field.Vector[index] < -90 || field.Vector[index] > 90 || field.Vector[index+1] < -180 || field.Vector[index+1] > 180 {
				return fmt.Errorf("%w: geographic field %q is outside latitude/longitude limits", ErrInvalidField, field.Name)
			}
		}
	}
	if field.Kind == GeoBoxKind && field.Vector[0] > field.Vector[2] || field.Kind == XYBoxKind && field.Vector[0] > field.Vector[2] || field.Kind == XYBoxKind && field.Vector[1] > field.Vector[3] {
		return fmt.Errorf("%w: unordered box %q", ErrInvalidField, field.Name)
	}
	if field.Kind == GeoSpherePolygonKind {
		return validateSphericalPolygon(field.Vector)
	}
	return nil
}

func indexSpatialField(field *fieldData, document int, input Field) error {
	if field.spatial == nil {
		field.spatial = r_tree.New[int]()
		field.spatialShapes = make(map[int][]Field)
	}
	for _, bounds := range spatialBoundsList(input) {
		if err := field.spatial.Insert(bounds, document); err != nil {
			return err
		}
	}
	field.spatialShapes[document] = append(field.spatialShapes[document], cloneField(input))
	return nil
}

func spatialBounds(field Field) g_lib.RectHV {
	values := field.Vector
	if field.Kind == XYPointKind || field.Kind == XYBoxKind || field.Kind == XYPolygonKind {
		values = make([]float64, len(values))
		for index := 0; index < len(values); index += 2 {
			values[index], values[index+1] = field.Vector[index+1], field.Vector[index]
		}
	}
	switch field.Kind {
	case GeoPointKind, XYPointKind:
		longitude, latitude := values[1], values[0]
		return g_lib.RectHV{Xmin: longitude, Ymin: latitude, Xmax: longitude, Ymax: latitude}
	case GeoBoxKind, XYBoxKind:
		return g_lib.RectHV{Xmin: values[1], Ymin: values[0], Xmax: values[3], Ymax: values[2]}
	default:
		bounds := g_lib.RectHV{Xmin: values[1], Ymin: values[0], Xmax: values[1], Ymax: values[0]}
		for index := 2; index < len(values); index += 2 {
			bounds.Xmin = min(bounds.Xmin, values[index+1])
			bounds.Xmax = max(bounds.Xmax, values[index+1])
			bounds.Ymin = min(bounds.Ymin, values[index])
			bounds.Ymax = max(bounds.Ymax, values[index])
		}
		return bounds
	}
}

func spatialBoundsList(field Field) []g_lib.RectHV {
	bounds := spatialBounds(field)
	if field.Kind == GeoBoxKind && field.Vector[1] > field.Vector[3] {
		return []g_lib.RectHV{
			{Xmin: field.Vector[1], Ymin: field.Vector[0], Xmax: 180, Ymax: field.Vector[2]},
			{Xmin: -180, Ymin: field.Vector[0], Xmax: field.Vector[3], Ymax: field.Vector[2]},
		}
	}
	return []g_lib.RectHV{bounds}
}

// GeoWithin returns documents whose geographic shapes intersect the query box.
// Polygon candidates receive exact vertex, containment, and edge-intersection
// checks. Antimeridian-crossing boxes are split at longitude +/-180.
func (i *Index[ID]) GeoWithin(field string, minLatitude, minLongitude, maxLatitude, maxLongitude float64, k int) ([]Hit[ID], error) {
	box := GeoBox(field, minLatitude, minLongitude, maxLatitude, maxLongitude, false)
	if err := validateGeoField(box); err != nil {
		return nil, err
	}
	if i != nil {
		if indexed := i.fields[field]; indexed != nil && !isGeoKind(indexed.kind) {
			return nil, fmt.Errorf("%w: geographic query on Cartesian field %q", ErrInvalidQuery, field)
		}
	}
	return i.geoQueryBoxes(field, spatialBoundsList(box), nil, k)
}

// GeoContainsPoint returns points, boxes, or polygons containing the coordinate.
// Polygon boundaries are included.
func (i *Index[ID]) GeoContainsPoint(field string, latitude, longitude float64, k int) ([]Hit[ID], error) {
	point := Point{Latitude: latitude, Longitude: longitude}
	query := GeoPoint(field, latitude, longitude, false)
	if err := validateGeoField(query); err != nil {
		return nil, err
	}
	if i != nil {
		if indexed := i.fields[field]; indexed != nil && !isGeoKind(indexed.kind) {
			return nil, fmt.Errorf("%w: geographic query on Cartesian field %q", ErrInvalidQuery, field)
		}
	}
	return i.geoQuery(field, spatialBounds(query), &point, k)
}

func (i *Index[ID]) geoQuery(fieldName string, bounds g_lib.RectHV, point *Point, k int) ([]Hit[ID], error) {
	return i.geoQueryBoxes(fieldName, []g_lib.RectHV{bounds}, point, k)
}

func (i *Index[ID]) geoQueryBoxes(fieldName string, bounds []g_lib.RectHV, point *Point, k int) ([]Hit[ID], error) {
	if k <= 0 || i == nil {
		return nil, nil
	}
	field := i.fields[fieldName]
	if field == nil {
		return nil, fmt.Errorf("%w: %q", ErrUnknownField, fieldName)
	}
	if !isSpatialKind(field.kind) {
		return nil, fmt.Errorf("%w: geographic query requires spatial field %q", ErrInvalidQuery, fieldName)
	}
	candidates := make(map[int]struct{})
	for _, box := range bounds {
		if field.spatial != nil {
			collectSpatialCandidates(field.spatial, box, nil, candidates)
		}
		for _, segment := range field.spatialSegments {
			collectSpatialCandidates(segment.tree, box, segment.documents, candidates)
		}
	}
	documents := slices.Sorted(maps.Keys(candidates))
	hits := make([]Hit[ID], 0, min(k, len(documents)))
	for _, document := range documents {
		matched := false
		for _, shape := range field.spatialShapes[document] {
			if point != nil {
				matched = shapeContainsPoint(shape, *point)
			} else {
				matched = shapeIntersectsBoxes(shape, bounds)
			}
			if matched {
				break
			}
		}
		if matched {
			hits = append(hits, Hit[ID]{ID: i.documents[document].id, Score: 1})
			if len(hits) == k {
				break
			}
		}
	}
	return hits, nil
}

func collectSpatialCandidates(tree *r_tree.Tree[int], query g_lib.RectHV, mapping []int, result map[int]struct{}) {
	for _, document := range tree.Overlaps(query) {
		if mapping == nil || mapping[document] >= 0 {
			if mapping == nil {
				result[document] = struct{}{}
			} else {
				result[mapping[document]] = struct{}{}
			}
		}
	}
}

func planarShape(shape Field) Field {
	if shape.Kind != XYPointKind && shape.Kind != XYBoxKind && shape.Kind != XYPolygonKind {
		return shape
	}
	values := make([]float64, len(shape.Vector))
	for index := 0; index < len(values); index += 2 {
		values[index], values[index+1] = shape.Vector[index+1], shape.Vector[index]
	}
	shape.Vector = values
	return shape
}

func shapeContainsPoint(shape Field, point Point) bool {
	if shape.Kind == GeoSpherePolygonKind {
		return sphericalPolygonContainsPoint(shape.Vector, point)
	}
	shape = planarShape(shape)
	switch shape.Kind {
	case GeoPointKind:
		return shape.Vector[0] == point.Latitude && shape.Vector[1] == point.Longitude
	case GeoBoxKind:
		return pointInBox(point, spatialBounds(shape))
	default:
		return polygonContainsPoint(shape.Vector, point)
	}
}

func shapeIntersectsBoxes(shape Field, boxes []g_lib.RectHV) bool {
	for _, box := range boxes {
		if shapeIntersectsBox(shape, box) {
			return true
		}
	}
	return false
}

func shapeIntersectsBox(shape Field, box g_lib.RectHV) bool {
	if shape.Kind == GeoSpherePolygonKind {
		return false
	}
	if shape.Kind == GeoBoxKind && shape.Vector[1] > shape.Vector[3] {
		for _, shapeBox := range spatialBoundsList(shape) {
			if shapeBox.Intersects(box) {
				return true
			}
		}
		return false
	}
	shape = planarShape(shape)
	switch shape.Kind {
	case GeoPointKind:
		return pointInBox(Point{Latitude: shape.Vector[0], Longitude: shape.Vector[1]}, box)
	case GeoBoxKind:
		return spatialBounds(shape).Intersects(box)
	default:
		return polygonIntersectsBox(shape.Vector, box)
	}
}

func pointInBox(point Point, box g_lib.RectHV) bool {
	return point.Longitude >= box.Xmin && point.Longitude <= box.Xmax && point.Latitude >= box.Ymin && point.Latitude <= box.Ymax
}

func polygonContainsPoint(vertices []float64, point Point) bool {
	inside := false
	for current := 0; current < len(vertices); current += 2 {
		previous := len(vertices) - 2
		if current != 0 {
			previous = current - 2
		}
		a := Point{Latitude: vertices[previous], Longitude: vertices[previous+1]}
		b := Point{Latitude: vertices[current], Longitude: vertices[current+1]}
		if pointOnSegment(point, a, b) {
			return true
		}
		if (a.Latitude > point.Latitude) != (b.Latitude > point.Latitude) {
			intersectionLongitude := a.Longitude + (point.Latitude-a.Latitude)*(b.Longitude-a.Longitude)/(b.Latitude-a.Latitude)
			if point.Longitude < intersectionLongitude {
				inside = !inside
			}
		}
	}
	return inside
}

func polygonIntersectsBox(vertices []float64, box g_lib.RectHV) bool {
	for index := 0; index < len(vertices); index += 2 {
		point := Point{Latitude: vertices[index], Longitude: vertices[index+1]}
		if pointInBox(point, box) {
			return true
		}
	}
	corners := []Point{
		{Latitude: box.Ymin, Longitude: box.Xmin}, {Latitude: box.Ymin, Longitude: box.Xmax},
		{Latitude: box.Ymax, Longitude: box.Xmax}, {Latitude: box.Ymax, Longitude: box.Xmin},
	}
	for _, corner := range corners {
		if polygonContainsPoint(vertices, corner) {
			return true
		}
	}
	for current := 0; current < len(vertices); current += 2 {
		previous := len(vertices) - 2
		if current != 0 {
			previous = current - 2
		}
		a := Point{Latitude: vertices[previous], Longitude: vertices[previous+1]}
		b := Point{Latitude: vertices[current], Longitude: vertices[current+1]}
		for edge := range corners {
			if segmentsIntersect(a, b, corners[edge], corners[(edge+1)%len(corners)]) {
				return true
			}
		}
	}
	return false
}

func segmentsIntersect(a, b, c, d Point) bool {
	abC := cross(a, b, c)
	abD := cross(a, b, d)
	cdA := cross(c, d, a)
	cdB := cross(c, d, b)
	if (abC > 0 && abD < 0 || abC < 0 && abD > 0) && (cdA > 0 && cdB < 0 || cdA < 0 && cdB > 0) {
		return true
	}
	return abC == 0 && pointOnSegment(c, a, b) || abD == 0 && pointOnSegment(d, a, b) || cdA == 0 && pointOnSegment(a, c, d) || cdB == 0 && pointOnSegment(b, c, d)
}

func cross(a, b, point Point) float64 {
	return (b.Longitude-a.Longitude)*(point.Latitude-a.Latitude) - (b.Latitude-a.Latitude)*(point.Longitude-a.Longitude)
}

func pointOnSegment(point, a, b Point) bool {
	return cross(a, b, point) == 0 && point.Longitude >= min(a.Longitude, b.Longitude) && point.Longitude <= max(a.Longitude, b.Longitude) && point.Latitude >= min(a.Latitude, b.Latitude) && point.Latitude <= max(a.Latitude, b.Latitude)
}

func isCartesianField[ID comparable](index *Index[ID], field string) bool {
	if index == nil {
		return true
	}
	indexed := index.fields[field]
	return indexed == nil || indexed.kind >= XYPointKind && indexed.kind <= XYPolygonKind
}

// CartesianWithin returns Cartesian shapes intersecting the ordered query box.
func (i *Index[ID]) CartesianWithin(field string, minX, minY, maxX, maxY float64, k int) ([]Hit[ID], error) {
	box := XYBox(field, minX, minY, maxX, maxY, false)
	if err := validateGeoField(box); err != nil {
		return nil, err
	}
	if !isCartesianField(i, field) {
		return nil, fmt.Errorf("%w: Cartesian query on geographic field %q", ErrInvalidQuery, field)
	}
	return i.geoQueryBoxes(field, spatialBoundsList(box), nil, k)
}

// CartesianContainsPoint returns Cartesian shapes containing x/y, boundaries included.
func (i *Index[ID]) CartesianContainsPoint(field string, x, y float64, k int) ([]Hit[ID], error) {
	query := XYPoint(field, x, y, false)
	if err := validateGeoField(query); err != nil {
		return nil, err
	}
	if !isCartesianField(i, field) {
		return nil, fmt.Errorf("%w: Cartesian query on geographic field %q", ErrInvalidQuery, field)
	}
	point := Point{Latitude: y, Longitude: x}
	return i.geoQuery(field, spatialBounds(query), &point, k)
}

type sphericalVector struct{ x, y, z float64 }

func sphericalPoint(point Point) sphericalVector {
	latitude := point.Latitude * math.Pi / 180
	longitude := point.Longitude * math.Pi / 180
	cosLatitude := math.Cos(latitude)
	return sphericalVector{
		x: cosLatitude * math.Cos(longitude), y: cosLatitude * math.Sin(longitude), z: math.Sin(latitude),
	}
}

func sphericalCross(a, b sphericalVector) sphericalVector {
	return sphericalVector{x: a.y*b.z - a.z*b.y, y: a.z*b.x - a.x*b.z, z: a.x*b.y - a.y*b.x}
}

func sphericalDot(a, b sphericalVector) float64 { return a.x*b.x + a.y*b.y + a.z*b.z }

func sphericalCenter(vertices []float64) (sphericalVector, error) {
	center := sphericalVector{}
	for index := 0; index < len(vertices); index += 2 {
		point := sphericalPoint(Point{Latitude: vertices[index], Longitude: vertices[index+1]})
		center.x += point.x
		center.y += point.y
		center.z += point.z
	}
	length := math.Sqrt(sphericalDot(center, center))
	if length < 1e-12 {
		return center, fmt.Errorf("%w: spherical polygon has no stable interior center", ErrInvalidField)
	}
	center.x /= length
	center.y /= length
	center.z /= length
	return center, nil
}

func validateSphericalPolygon(vertices []float64) error {
	center, err := sphericalCenter(vertices)
	if err != nil {
		return err
	}
	orientation := 0.0
	for index := 0; index < len(vertices); index += 2 {
		next := (index + 2) % len(vertices)
		a := sphericalPoint(Point{Latitude: vertices[index], Longitude: vertices[index+1]})
		b := sphericalPoint(Point{Latitude: vertices[next], Longitude: vertices[next+1]})
		normal := sphericalCross(a, b)
		if math.Sqrt(sphericalDot(normal, normal)) < 1e-12 {
			return fmt.Errorf("%w: degenerate spherical edge", ErrInvalidField)
		}
		value := sphericalDot(normal, center)
		if math.Abs(value) < 1e-12 {
			return fmt.Errorf("%w: spherical polygon is not strictly convex", ErrInvalidField)
		}
		if orientation == 0 {
			orientation = math.Copysign(1, value)
		} else if value*orientation < 0 {
			return fmt.Errorf("%w: spherical polygon is not convex", ErrInvalidField)
		}
	}
	return nil
}

func sphericalPolygonContainsPoint(vertices []float64, point Point) bool {
	center, err := sphericalCenter(vertices)
	if err != nil {
		return false
	}
	candidate := sphericalPoint(point)
	for index := 0; index < len(vertices); index += 2 {
		next := (index + 2) % len(vertices)
		a := sphericalPoint(Point{Latitude: vertices[index], Longitude: vertices[index+1]})
		b := sphericalPoint(Point{Latitude: vertices[next], Longitude: vertices[next+1]})
		normal := sphericalCross(a, b)
		expected := sphericalDot(normal, center)
		actual := sphericalDot(normal, candidate)
		if expected*actual < -1e-12 {
			return false
		}
	}
	return true
}
