package biz

import "strings"

const (
	SettingTheme            = "theme"
	SettingLocale           = "locale"
	SettingHFToken          = "hf_token"
	SettingHFEndpoint       = "hf_endpoint"
	SettingDefaultOutputDir = "default_output_dir"
)

const (
	LocaleZhCN = "zh-CN"
	LocaleEnUS = "en-US"
)

const (
	ThemeNordStage     = "nord-stage"
	ThemeYamahaMontage = "yamaha-montage"
	ThemeSystem        = "system"
)

type AppSettings struct {
	Theme             string `json:"theme"`
	Locale            string `json:"locale"`
	HFTokenConfigured bool   `json:"hf_token_configured"`
	HFTokenMasked     string `json:"hf_token_masked"`
	HFEndpoint        string `json:"hf_endpoint"`
	DefaultOutputDir  string `json:"default_output_dir"`
}

func NormalizeLocale(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	if strings.HasPrefix(s, "en") {
		return LocaleEnUS
	}
	return LocaleZhCN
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
