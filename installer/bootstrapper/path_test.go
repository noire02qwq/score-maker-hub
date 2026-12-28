package main

import "testing"

func TestMergePathEntries(t *testing.T) {
	current := `%USERPROFILE%\bin;D:\Tools\Existing\`
	merged, changed := mergePathEntries(current, []string{
		`d:\tools\existing`,
		`E:\SMH\runtime-env\bin`,
		`E:\SMH\tools\uv\`,
		`E:\SMH\runtime-env\bin\`,
	})
	if !changed {
		t.Fatal("expected changed=true")
	}
	want := `%USERPROFILE%\bin;D:\Tools\Existing\;E:\SMH\runtime-env\bin;E:\SMH\tools\uv\`
	if merged != want {
		t.Fatalf("merged = %q, want %q", merged, want)
	}

	_, changed2 := mergePathEntries(merged, []string{`e:\smh\tools\uv`})
	if changed2 {
		t.Fatal("expected changed=false for duplicate entry")
	}
}

func TestRemovePathEntries(t *testing.T) {
	current := `%USERPROFILE%\bin;E:\SMH\runtime-env\bin;D:\Keep;E:\SMH\tools\uv\`
	cleaned, changed := removePathEntries(current, []string{
		`e:\smh\runtime-env\bin\`,
		`E:\SMH\tools\uv`,
	})
	if !changed {
		t.Fatal("expected changed=true")
	}
	want := `%USERPROFILE%\bin;D:\Keep`
	if cleaned != want {
		t.Fatalf("cleaned = %q, want %q", cleaned, want)
	}

	_, changed2 := removePathEntries(cleaned, []string{`E:\NonExistent`})
	if changed2 {
		t.Fatal("expected changed=false when nothing removed")
	}
}
