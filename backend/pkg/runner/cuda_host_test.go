package runner

import "testing"

func TestParseNvidiaSMIOutputValid(t *testing.T) {
	csv := "NVIDIA GeForce RTX 4070 Laptop GPU, 616.56, 8188 MiB\n"
	header := "| NVIDIA-SMI 616.56                 Driver Version: 616.56       CUDA Version: 12.8     |\n"
	side := ParseNvidiaSMIOutput(csv, header)
	if !side.Available {
		t.Fatalf("expected available=true, got false (reason=%s)", side.Reason)
	}
	if side.Name != "NVIDIA GeForce RTX 4070 Laptop GPU" {
		t.Fatalf("unexpected name: %q", side.Name)
	}
	if side.Driver != "616.56" {
		t.Fatalf("unexpected driver: %q", side.Driver)
	}
	if side.MemoryMiB != 8188 {
		t.Fatalf("unexpected memory: %d", side.MemoryMiB)
	}
	if side.Cuda != "12.8" {
		t.Fatalf("unexpected cuda version: %q", side.Cuda)
	}
}

func TestParseNvidiaSMIOutputEmpty(t *testing.T) {
	side := ParseNvidiaSMIOutput("", "")
	if side.Available {
		t.Fatalf("expected available=false for empty output")
	}
	if side.Reason == "" {
		t.Fatalf("expected non-empty reason for empty output")
	}
}
