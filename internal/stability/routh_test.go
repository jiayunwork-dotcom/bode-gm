package stability

import "testing"

func TestRouthStable(t *testing.T) {
	ok, err := RouthStable([]float64{1, 3, 2})
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("expected stable")
	}
}

func TestRouthUnstable(t *testing.T) {
	ok, _ := RouthStable([]float64{1, -1, -2})
	if ok {
		t.Fatal("expected unstable")
	}
}

func TestRouthFirstColumn(t *testing.T) {
	col, _ := RouthFirstColumn([]float64{1, 3, 2})
	if len(col) < 2 {
		t.Fatalf("col len=%d", len(col))
	}
}
