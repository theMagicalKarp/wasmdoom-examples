package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadWAD(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	valid := filepath.Join(dir, "ok.wad")

	err := os.WriteFile(valid, append([]byte("IWAD"), make([]byte, 100)...), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	_, err = readWAD(valid)
	if err != nil {
		t.Errorf("readWAD(valid IWAD) = %v, want nil", err)
	}

	bad := filepath.Join(dir, "bad.wad")

	err = os.WriteFile(bad, []byte("NOPE and then some"), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	_, err = readWAD(bad)
	if err == nil {
		t.Error("readWAD(non-WAD) = nil, want error")
	}

	_, err = readWAD(filepath.Join(dir, "missing.wad"))
	if err == nil {
		t.Error("readWAD(missing) = nil, want error")
	}
}
