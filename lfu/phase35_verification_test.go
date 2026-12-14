package lfu

import "testing"

func TestPhase35CounterBoundaries(t *testing.T) {
	for counter := 0; counter <= 255; counter++ {
		for _, periods := range []int{-1, 0, 1, counter, counter + 1, 256} {
			want := counter
			if periods > 0 {
				want = counter - periods
				if want < 0 {
					want = 0
				}
			}
			if got := decayed(uint8(counter), periods); got != uint8(want) {
				t.Fatalf("decayed(%d, %d) = %d, want %d", counter, periods, got, want)
			}
		}
	}
	for _, test := range []struct {
		now, last uint16
		want      int
	}{{0, 65535, 0}, {1, 65535, 1}, {0, 1, 65534}, {10, 3, 7}} {
		if got := elapsedMinutes(test.now, test.last); got != test.want {
			t.Errorf("elapsedMinutes(%d, %d) = %d, want %d", test.now, test.last, got, test.want)
		}
	}
	if got := incrWithR(MaxVal, 0, 0); got != MaxVal {
		t.Fatalf("saturated increment = %d", got)
	}
}
