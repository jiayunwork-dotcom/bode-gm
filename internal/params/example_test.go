package params

import (
	"path/filepath"
	"testing"
)

func TestLoadExample(t *testing.T) {
	req, err := LoadExample(filepath.Join("..", "..", "example", "plant-2p.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(req.Den) != 4 {
		t.Fatalf("den len=%d want 4", len(req.Den))
	}
	if req.Gain != 1 {
		t.Fatalf("gain=%v want 1", req.Gain)
	}
}
