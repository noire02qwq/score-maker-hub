package biz

import "testing"

func TestNormalizeTheme(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"nord-stage", ThemeNordStage},
		{"yamaha-montage", ThemeYamahaMontage},
		{"system", ThemeSystem},
		{"light", ThemeNordStage},
		{"dark", ThemeYamahaMontage},
		{"", ThemeNordStage},
		{"unknown", ThemeNordStage},
		{"  YAMAHA-MONTAGE  ", ThemeYamahaMontage},
	}
	for _, tc := range cases {
		if got := NormalizeTheme(tc.in); got != tc.want {
			t.Errorf("NormalizeTheme(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestMaskSecret(t *testing.T) {
	if got := MaskSecret(""); got != "" {
		t.Errorf("expected empty, got %q", got)
	}
	if got := MaskSecret("short"); got != "****" {
		t.Errorf("expected ****, got %q", got)
	}
	if got := MaskSecret("hf_1234567890abcd"); got != "hf_1...abcd" {
		t.Errorf("expected hf_1...abcd, got %q", got)
	}
}

func TestNormalizeLocale(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"zh-CN", LocaleZhCN},
		{"zh", LocaleZhCN},
		{"en-US", LocaleEnUS},
		{"en", LocaleEnUS},
		{"EN-GB", LocaleEnUS},
		{"", LocaleZhCN},
		{"unknown", LocaleZhCN},
	}
	for _, tc := range cases {
		if got := NormalizeLocale(tc.in); got != tc.want {
			t.Errorf("NormalizeLocale(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
