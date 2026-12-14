/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package vector_search

import (
	"errors"
	"math"
	"testing"
)

func TestProductQuantizerRoundTripAndValidation(t *testing.T) {
	vectors := [][]float64{{0, 0}, {1, 1}, {10, 10}, {11, 11}}
	quantizer, err := TrainProductQuantizer(vectors, 1, 4, 10, 42)
	if err != nil {
		t.Fatal(err)
	}
	code, err := quantizer.Encode([]float64{1, 1})
	if err != nil || len(code) != quantizer.CodeSize() {
		t.Fatalf("Encode = %v, %v", code, err)
	}
	decoded, err := quantizer.Decode(code)
	if err != nil || len(decoded) != 2 {
		t.Fatalf("Decode = %v, %v", decoded, err)
	}
	distance, err := quantizer.AsymmetricDistance([]float64{1, 1}, code, EuclideanDistance)
	if err != nil || distance != 0 {
		t.Fatalf("AsymmetricDistance = %g, %v", distance, err)
	}
	if _, err := quantizer.Encode([]float64{1}); !errors.Is(err, ErrDimension) {
		t.Fatalf("dimension error = %v", err)
	}
	if _, err := quantizer.Encode([]float64{math.NaN(), 0}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("NaN error = %v", err)
	}
	if _, err := quantizer.Decode([]byte{255}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("code error = %v", err)
	}
	if _, err := quantizer.AsymmetricDistance([]float64{1, 1}, code, nil); !errors.Is(err, ErrNilDistance) {
		t.Fatalf("nil distance error = %v", err)
	}
}
