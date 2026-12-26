package biz

import "strings"

const (
	SettingTheme            = "theme"
	SettingHFToken          = "hf_token"
	SettingHFEndpoint       = "hf_endpoint"
	SettingDefaultOutputDir = "default_output_dir"
)

const (
	ThemeNordStage     = "nord-stage"
	ThemeYamahaMontage = "yamaha-montage"
	ThemeSystem        = "system"
)

type AppSettings struct {
	Theme             string `json:"theme"`
	HFTokenConfigured bool   `json:"hf_token_configured"`
	HFTokenMasked     string `json:"hf_token_masked"`
	HFEndpoint        string `json:"hf_endpoint"`
	DefaultOutputDir  string `json:"default_output_dir"`
}

func NormalizeTheme(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case ThemeYamahaMontage, "dark":
		return ThemeYamahaMontage
	case ThemeSystem:
		return ThemeSystem
	case ThemeNordStage, "light":
		return ThemeNordStage
	default:
		return ThemeNordStage
	}
}

func MaskSecret(raw string) string {
	if raw == "" {
		return ""
	}
	if len(raw) <= 8 {
		return "****"
	}
	return raw[:4] + "..." + raw[len(raw)-4:]
}
