package wilksipf

import (
	"math"
	"testing"
)

func TestCalculateMale83kg600kg(t *testing.T) {
	s, err := Calculate(83, 600, "male", "kg", Raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(s.Wilks-400.7) > 2.5 {
		t.Fatalf("unexpected Wilks: %v", s.Wilks)
	}
	if s.Wilks2 < 460 || s.Wilks2 > 510 {
		t.Fatalf("unexpected Wilks2: %v", s.Wilks2)
	}
	if s.IPFGLPoints < 80 || s.IPFGLPoints > 90 {
		t.Fatalf("unexpected IPF GL: %v", s.IPFGLPoints)
	}
}

func TestCalculateFemale63kg400kg(t *testing.T) {
	s, err := Calculate(63, 400, "female", "kg", Raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Wilks < 420 || s.Wilks > 445 {
		t.Fatalf("unexpected female Wilks: %v", s.Wilks)
	}
	if s.IPFGLPoints < 80 || s.IPFGLPoints > 95 {
		t.Fatalf("unexpected female IPF GL: %v", s.IPFGLPoints)
	}
}
