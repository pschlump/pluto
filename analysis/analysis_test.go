/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package analysis

import (
	"reflect"
	"testing"
)

func TestStandardTokensAndOffsets(t *testing.T) {
	tokens := Standard().Analyze("Hello, WORLD 42!")
	if got, want := Terms(tokens), []string{"hello", "world", "42"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("terms = %v, want %v", got, want)
	}
	offsets := [][2]int{{0, 5}, {7, 12}, {13, 15}}
	for position, want := range offsets {
		if got := [2]int{tokens[position].StartOffset, tokens[position].EndOffset}; got != want {
			t.Errorf("token %d offsets = %v, want %v", position, got, want)
		}
		if tokens[position].PositionIncrement != 1 || tokens[position].PositionLength != 1 {
			t.Errorf("token %d positions = %#v", position, tokens[position])
		}
	}
}

func TestAnalyzeIntoReusesTokenStorage(t *testing.T) {
	buffer := make([]Token, 0, 8)
	tokens := Standard().AnalyzeInto("one two", buffer)
	if len(tokens) != 2 || &tokens[0] != &buffer[:1][0] {
		t.Fatalf("token backing array was not reused")
	}
}

func TestCharacterFiltersAndTokenizers(t *testing.T) {
	pipeline := NewWithCharFilters([]CharFilter{ReplaceCharFilter("++", " plus ")}, WhitespaceTokenizer, LowerCaseFilter())
	tokens := pipeline.Analyze("C++ AND Go")
	if got, want := Terms(tokens), []string{"c", "plus", "and", "go"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("terms = %v, want %v", got, want)
	}
	if got, want := Terms(New(KeywordTokenizer).Analyze(" A whole value ")), []string{" A whole value "}; !reflect.DeepEqual(got, want) {
		t.Fatalf("keyword = %v, want %v", got, want)
	}
	mapped := MapRunesCharFilter(map[rune]rune{'→': ' '})("go→search")
	if got := Terms(New(WhitespaceTokenizer).Analyze(mapped)); !reflect.DeepEqual(got, []string{"go", "search"}) {
		t.Fatalf("mapped terms = %v", got)
	}
}

func TestStopTrimLengthAndFoldFilters(t *testing.T) {
	pipeline := New(WhitespaceTokenizer, LowerCaseFilter(), StopWordsFilter("the", "and"), LengthFilter(2, 5))
	tokens := pipeline.Analyze("the quick and a brown fox")
	if got, want := Terms(tokens), []string{"quick", "brown", "fox"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("terms = %v, want %v", got, want)
	}
	if tokens[0].PositionIncrement != 2 || tokens[1].PositionIncrement != 3 {
		t.Fatalf("stop gaps = %d, %d", tokens[0].PositionIncrement, tokens[1].PositionIncrement)
	}
	folded := New(UnicodeWordsTokenizer, ASCIIFoldFilter()).Analyze("Crème brûlée Æsir")
	if got, want := Terms(folded), []string{"Creme", "brulee", "AEsir"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("folded = %v, want %v", got, want)
	}
}

func TestSynonymsAndPositions(t *testing.T) {
	filter, err := SynonymFilter(map[string][][]string{
		"car":      {{"automobile"}},
		"new york": {{"big", "apple"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	tokens := New(WhitespaceTokenizer, filter).Analyze("my car and new york")
	if got, want := Terms(tokens), []string{"my", "car", "automobile", "and", "new", "big", "york", "apple"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("terms = %v, want %v", got, want)
	}
	position := -1
	positions := make([]int, len(tokens))
	for index, token := range tokens {
		position += token.PositionIncrement
		positions[index] = position
	}
	if want := []int{0, 1, 1, 2, 3, 3, 4, 4}; !reflect.DeepEqual(positions, want) {
		t.Fatalf("positions = %v, want %v", positions, want)
	}
	if tokens[2].StartOffset != tokens[1].StartOffset || tokens[2].EndOffset != tokens[1].EndOffset || tokens[2].PositionLength != 1 {
		t.Fatalf("single synonym metadata = %#v", tokens[2])
	}
	if tokens[5].PositionLength != 2 || tokens[5].StartOffset != tokens[4].StartOffset || tokens[5].EndOffset != tokens[6].EndOffset {
		t.Fatalf("phrase synonym metadata = %#v", tokens[5])
	}
	if _, err := SynonymFilter(map[string][][]string{"nyc": {{"new", "york"}}}); err == nil {
		t.Fatal("unequal synonym length was accepted")
	}
}

func TestShinglesAndNGrams(t *testing.T) {
	shingle, err := ShingleFilter(2, " ", true)
	if err != nil {
		t.Fatal(err)
	}
	tokens := New(WhitespaceTokenizer, shingle).Analyze("a b c")
	if got, want := Terms(tokens), []string{"a", "a b", "b", "b c", "c"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("shingles = %v, want %v", got, want)
	}
	if tokens[1].PositionIncrement != 0 || tokens[1].PositionLength != 2 || tokens[1].StartOffset != 0 || tokens[1].EndOffset != 3 {
		t.Fatalf("shingle metadata = %#v", tokens[1])
	}
	ngram, err := NGramFilter(2, 2)
	if err != nil {
		t.Fatal(err)
	}
	tokens = New(WhitespaceTokenizer, ngram).Analyze("abcd ef")
	if got, want := Terms(tokens), []string{"ab", "bc", "cd", "ef"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("ngrams = %v, want %v", got, want)
	}
	if tokens[0].StartOffset != 0 || tokens[0].EndOffset != 2 || tokens[1].PositionIncrement != 0 || tokens[3].PositionIncrement != 1 {
		t.Fatalf("ngram metadata = %#v", tokens)
	}
}

func TestPorterStemVectors(t *testing.T) {
	vectors := map[string]string{
		"caresses": "caress", "ponies": "poni", "ties": "ti", "caress": "caress",
		"cats": "cat", "feed": "feed", "agreed": "agre", "plastered": "plaster",
		"bled": "bled", "motoring": "motor", "sing": "sing", "conflated": "conflat",
		"troubling": "troubl", "sized": "size", "hopping": "hop", "tanned": "tan",
		"falling": "fall", "hissing": "hiss", "fizzed": "fizz", "failing": "fail",
		"filing": "file", "happy": "happi", "sky": "sky", "relational": "relat",
		"conditional": "condit", "operator": "oper", "hopefulness": "hope",
		"goodness": "good", "revival": "reviv", "adjustable": "adjust",
		"effective": "effect", "bowdlerize": "bowdler", "probate": "probat", "cease": "ceas",
	}
	for input, want := range vectors {
		if got := PorterStem(input); got != want {
			t.Errorf("PorterStem(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestStructuredFilterValidation(t *testing.T) {
	if _, err := ShingleFilter(1, " ", false); err == nil {
		t.Fatal("invalid shingle accepted")
	}
	if _, err := NGramFilter(0, 2); err == nil {
		t.Fatal("invalid ngram accepted")
	}
	if _, err := SynonymFilter(map[string][][]string{" ": {{"term"}}}); err == nil {
		t.Fatal("empty synonym accepted")
	}
}
