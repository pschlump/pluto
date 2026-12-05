/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package vector_search

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
)

// ProductQuantizer is a deterministic product-quantization codebook. Each vector
// is split into equal-width subvectors and encoded as one byte per subvector.
type ProductQuantizer struct {
	dim        int
	subvectors int
	clusters   int
	width      int
	centers    [][][]float64
}

// TrainProductQuantizer trains a codebook with deterministic Lloyd iterations.
// Dimensions must be divisible by subvectors; clusters must be in [2,256];
// vectors must be nonempty, finite, and have consistent dimensions. Iterations<=0
// selects 10. Seed controls deterministic empty-cluster replacement.
func TrainProductQuantizer(vectors [][]float64, subvectors, clusters, iterations int, seed uint64) (*ProductQuantizer, error) {
	if len(vectors) == 0 || subvectors <= 0 || clusters < 2 || clusters > 256 {
		return nil, fmt.Errorf("vector_search: invalid product-quantizer configuration")
	}
	dim := len(vectors[0])
	if dim == 0 || dim%subvectors != 0 {
		return nil, fmt.Errorf("vector_search: dimension %d is not divisible by %d subvectors", dim, subvectors)
	}
	for _, vector := range vectors {
		if len(vector) != dim {
			return nil, ErrDimension
		}
		for _, value := range vector {
			if math.IsNaN(value) || math.IsInf(value, 0) {
				return nil, ErrInvalid
			}
		}
	}
	if iterations <= 0 {
		iterations = 10
	}
	q := &ProductQuantizer{dim: dim, subvectors: subvectors, clusters: clusters, width: dim / subvectors}
	q.centers = make([][][]float64, subvectors)
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	for subvector := 0; subvector < subvectors; subvector++ {
		centers := make([][]float64, clusters)
		for cluster := range centers {
			centers[cluster] = slices.Clone(vectors[cluster%len(vectors)][subvector*q.width : (subvector+1)*q.width])
		}
		assignments := make([]int, len(vectors))
		for range iterations {
			sums := make([][]float64, clusters)
			counts := make([]int, clusters)
			for cluster := range sums {
				sums[cluster] = make([]float64, q.width)
			}
			for vectorIndex, vector := range vectors {
				part := vector[subvector*q.width : (subvector+1)*q.width]
				nearest := 0
				best := math.Inf(1)
				for cluster, center := range centers {
					distance := squaredDistance(part, center)
					if distance < best {
						nearest, best = cluster, distance
					}
				}
				assignments[vectorIndex] = nearest
				counts[nearest]++
				for dimension, value := range part {
					sums[nearest][dimension] += value
				}
			}
			for cluster := range centers {
				if counts[cluster] == 0 {
					centers[cluster] = slices.Clone(vectors[rng.IntN(len(vectors))][subvector*q.width : (subvector+1)*q.width])
					continue
				}
				for dimension := range centers[cluster] {
					centers[cluster][dimension] = sums[cluster][dimension] / float64(counts[cluster])
				}
			}
		}
		q.centers[subvector] = centers
	}
	return q, nil
}

// Dim returns the required full-vector dimension.
func (q *ProductQuantizer) Dim() int {
	if q == nil {
		return 0
	}
	return q.dim
}

// CodeSize returns the number of bytes in an encoded vector.
func (q *ProductQuantizer) CodeSize() int {
	if q == nil {
		return 0
	}
	return q.subvectors
}

// Encode quantizes one finite vector into a caller-owned code.
func (q *ProductQuantizer) Encode(vector []float64) ([]byte, error) {
	if q == nil || len(vector) != q.dim {
		return nil, ErrDimension
	}
	for _, value := range vector {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return nil, ErrInvalid
		}
	}
	code := make([]byte, q.subvectors)
	for subvector := 0; subvector < q.subvectors; subvector++ {
		part := vector[subvector*q.width : (subvector+1)*q.width]
		nearest, best := 0, math.Inf(1)
		for cluster, center := range q.centers[subvector] {
			distance := squaredDistance(part, center)
			if distance < best {
				nearest, best = cluster, distance
			}
		}
		code[subvector] = byte(nearest)
	}
	return code, nil
}

// Decode reconstructs an approximation of the original vector.
func (q *ProductQuantizer) Decode(code []byte) ([]float64, error) {
	if q == nil || len(code) != q.subvectors {
		return nil, ErrDimension
	}
	vector := make([]float64, q.dim)
	for subvector, value := range code {
		if int(value) >= q.clusters {
			return nil, ErrInvalid
		}
		copy(vector[subvector*q.width:(subvector+1)*q.width], q.centers[subvector][value])
	}
	return vector, nil
}

// AsymmetricDistance computes distance between an unquantized query and a decoded
// product code. This allocates a reconstruction; hot indexes may use specialized
// precomputed centroid tables later.
func (q *ProductQuantizer) AsymmetricDistance(query []float64, code []byte, distance Distance) (float64, error) {
	if distance == nil {
		return 0, ErrNilDistance
	}
	decoded, err := q.Decode(code)
	if err != nil {
		return 0, err
	}
	return distance(query, decoded)
}

func squaredDistance(a, b []float64) float64 {
	total := 0.0
	for index := range a {
		difference := a[index] - b[index]
		total += difference * difference
	}
	return total
}
