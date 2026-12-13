package rename

import "testing"

func TestUnderscoresToDots(t *testing.T) {
	if got := UnderscoresToDots("a_b.c_d"); got != "a.b.c.d" {
		t.Fatalf("got %q", got)
	}
	if UnderscoresToDots("no-change") != "no-change" {
		t.Fatal("unchanged")
	}
}