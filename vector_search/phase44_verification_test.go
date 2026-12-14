package vector_search

import (
	"reflect"
	"testing"
)

func TestPhase44ProductQuantizerProperties(t *testing.T) {
	vectors := [][]float64{{0}, {2}, {10}, {12}}
	quantizer, err := TrainProductQuantizer(vectors, 1, 2, 1, 42)
	if err != nil {
		t.Fatal(err)
	}
	code, err := quantizer.Encode([]float64{9})
	if err != nil || !reflect.DeepEqual(code, []byte{1}) {
		t.Fatalf("nearest code = %v, %v", code, err)
	}
	tie, err := quantizer.Encode([]float64{4})
	if err != nil || !reflect.DeepEqual(tie, []byte{0}) {
		t.Fatalf("tie code = %v, %v", tie, err)
	}
	decoded, err := quantizer.Decode(code)
	if err != nil || !reflect.DeepEqual(decoded, []float64{8}) {
		t.Fatalf("Lloyd mean decode = %v, %v", decoded, err)
	}
	if _, err := TrainProductQuantizer([][]float64{{0, 0}, {1, 1}}, 3, 2, 1, 42); err == nil {
		t.Fatal("indivisible dimensions accepted")
	}
}
