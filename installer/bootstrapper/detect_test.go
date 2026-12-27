package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestParseOSRelease(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{
			name: "Debian 12",
			raw:  "ID=debian\nPRETTY_NAME=\"Debian GNU/Linux 12 (bookworm)\"\n",
			want: "debian",
		},
		{
			name: "Ubuntu 24.04",
			raw:  "ID=ubuntu\nID_LIKE=debian\nPRETTY_NAME=\"Ubuntu 24.04 LTS\"\n",
			want: "debian",
		},
		{
			name: "Fedora 40",
			raw:  "ID=fedora\nPRETTY_NAME=\"Fedora Linux 40 (Workstation Edition)\"\n",
			want: "fedora",
		},
		{
			name: "Rocky Linux",
			raw:  "ID=\"rocky\"\nID_LIKE=\"rhel centos fedora\"\n",
			want: "fedora",
		},
	}
	for _, tc := range cases {
		got := ParseOSRelease(tc.raw)
		if got.Family != tc.want {
			t.Errorf("%s: ParseOSRelease().Family = %q, want %q", tc.name, got.Family, tc.want)
		}
	}
}

func TestResolveLayoutPlatforms(t *testing.T) {
	// Windows custom dir with spaces & CJK
	customWin := filepath.Join("E:", "我的 软件", "Score Maker Hub")
	lw := ResolveLayout("windows", customWin, "", `C:\Users\demo`, "")
	if lw.InstallDir != filepath.Clean(customWin) || lw.DataRoot != lw.InstallDir {
		t.Fatalf("unexpected Windows layout: %+v", lw)
	}

	// macOS default
	lm := ResolveLayout("darwin", "", "", "/Users/alice", "")
	if lm.InstallDir != "/Applications/ScoreMakerHub.app" {
		t.Fatalf("unexpected macOS InstallDir: %q", lm.InstallDir)
	}
	if !strings.Contains(filepath.ToSlash(lm.DataRoot), "/Users/alice/Library/Application Support/ScoreMakerHub") {
		t.Fatalf("unexpected macOS DataRoot: %q", lm.DataRoot)
	}

	// Linux default & XDG
	ll := ResolveLayout("linux", "", "", "/home/bob", "")
	if ll.InstallDir != "/opt/score-maker-hub" {
		t.Fatalf("unexpected Linux InstallDir: %q", ll.InstallDir)
	}
	if !strings.Contains(filepath.ToSlash(ll.DataRoot), "/home/bob/.local/share/score-maker-hub") {
		t.Fatalf("unexpected Linux DataRoot: %q", ll.DataRoot)
	}
}

func TestRecommendTorchBackend(t *testing.T) {
	if got := RecommendTorchBackend("windows", true, "auto"); got != "cu126" {
		t.Errorf("windows+nvidia -> %q, want cu126", got)
	}
	if got := RecommendTorchBackend("windows", false, "auto"); got != "cpu" {
		t.Errorf("windows+cpu -> %q, want cpu", got)
	}
	if got := RecommendTorchBackend("darwin", false, "auto"); got != "mps" {
		t.Errorf("darwin -> %q, want mps", got)
	}
	if got := RecommendTorchBackend("linux", true, "cpu"); got != "cpu" {
		t.Errorf("override cpu -> %q, want cpu", got)
	}
}
