package main

import (
	"context"
	"testing"
)

// TestLoadWasm exercises the real integration: compile the embedded artifact
// with wazero and confirm the expected engine exports are present.
func TestLoadWasm(t *testing.T) {
	res := loadWasm(context.Background())
	if res.err != nil {
		t.Fatalf("loadWasm failed: %v", res.err)
	}
	if res.sizeBytes == 0 {
		t.Fatal("expected non-zero module size")
	}
	if len(res.exports) == 0 {
		t.Fatal("expected at least one exported function")
	}
	for _, want := range []string{"wasmdoom_init", "wasmdoom_tick"} {
		if !contains(res.exports, want) {
			t.Errorf("expected export %q not found", want)
		}
	}
	t.Logf("loaded %d bytes, %d exports; sample: %v",
		res.sizeBytes, len(res.exports), sampleExports(res.exports))
}
