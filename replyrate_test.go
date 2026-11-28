package replyrate

import (
	"math"
	"strings"
	"testing"
)

const sample = "step,sent,replies,positive\n1,500,20,8\n2,480,12,5\n3,450,6,1\n"

func TestRateAndOrder(t *testing.T) {
	s, err := FromCSV(strings.NewReader(sample))
	if err != nil || len(s) != 3 {
		t.Fatal(err, len(s))
	}
	if math.Abs(s[0].Rate()-0.04) > 1e-9 {
		t.Fatalf("rate %v", s[0].Rate())
	}
	if s[2].Name != "3" {
		t.Fatal("order")
	}
}

func TestNaturalOrder(t *testing.T) {
	s, _ := FromCSV(strings.NewReader("step,sent,replies\n10,10,1\n2,10,1\n1,10,1\n"))
	if s[0].Name != "1" || s[1].Name != "2" || s[2].Name != "10" {
		t.Fatalf("%v", s)
	}
}

func TestWilsonKnownValue(t *testing.T) {
	lo, hi := Wilson(20, 500)
	if math.Abs(lo-0.0261) > 0.001 || math.Abs(hi-0.0607) > 0.001 {
		t.Fatalf("%v %v", lo, hi)
	}
	lo, hi = Wilson(0, 0)
	if lo != 0 || hi != 0 {
		t.Fatal("zero sent")
	}
	lo, _ = Wilson(0, 100)
	if lo != 0 && lo > 1e-12 {
		t.Fatalf("lo %v", lo)
	}
}

func TestDuplicateStepsAreAdded(t *testing.T) {
	s, _ := FromCSV(strings.NewReader("step,sent,replies\n1,100,2\n1,100,4\n"))
	if len(s) != 1 || s[0].Sent != 200 || s[0].Replies != 6 {
		t.Fatalf("%v", s)
	}
}

func TestBadInput(t *testing.T) {
	for _, in := range []string{"step,sent\n1,5\n", "step,sent,replies\n1,5,9\n", "step,sent,replies\n1,x,1\n", "step,sent,replies,positive\n1,10,2,5\n", "step,sent,replies\n"} {
		if _, err := FromCSV(strings.NewReader(in)); err == nil {
			t.Fatalf("expected error for %q", in)
		}
	}
}

func TestReportHasTotalRow(t *testing.T) {
	s, _ := FromCSV(strings.NewReader(sample))
	r := Report(s)
	if !strings.Contains(r, "ALL") || !strings.Contains(r, "38") {
		t.Fatal(r)
	}
}
