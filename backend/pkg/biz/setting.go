package biz

const (
	SettingTheme            = "theme"
	SettingHFToken          = "hf_token"
	SettingHFEndpoint       = "hf_endpoint"
	SettingDefaultOutputDir = "default_output_dir"
)

type AppSettings struct {
	Theme             string `json:"theme"`
	HFTokenConfigured bool   `json:"hf_token_configured"`
	HFTokenMasked     string `json:"hf_token_masked"`
	HFEndpoint        string `json:"hf_endpoint"`
	DefaultOutputDir  string `json:"default_output_dir"`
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
