package conf

import (
	"os"
	"strconv"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server      ServerConfig   `yaml:"server"`
	Storage     StorageConfig  `yaml:"storage"`
	Paths       PathsConfig    `yaml:"paths"`
	HF          HFConfig       `yaml:"hf"`
	Runtimes    RuntimesConfig `yaml:"runtimes"`
	MaxUploadMB int64          `yaml:"max_upload_mb"`
}

type ServerConfig struct {
	HTTPAddr string `yaml:"http_addr"`
}

type StorageConfig struct {
	Mode       string `yaml:"mode"` // mysql | sqlite | memory
	MySQLDSN   string `yaml:"mysql_dsn"`
	SQLitePath string `yaml:"sqlite_path"`
}

type PathsConfig struct {
	DataDir          string `yaml:"data_dir"`
	UploadsDir       string `yaml:"uploads_dir"`
	OutputsDir       string `yaml:"outputs_dir"`
	ModelsDir        string `yaml:"models_dir"`
	DefaultOutputDir string `yaml:"default_output_dir"`
	HostOutputRoot   string `yaml:"host_output_root"`
	HostModelsRoot   string `yaml:"host_models_root"`
	RuntimeEnvDir    string `yaml:"runtime_env_dir"`
}

type HFConfig struct {
	Token    string `yaml:"token"`
	Endpoint string `yaml:"endpoint"`
}

type RuntimesConfig struct {
	BandURL  string `yaml:"band_url"`
	PianoURL string `yaml:"piano_url"`
}

func Default() *Config {
	return &Config{
		Server: ServerConfig{
			HTTPAddr: ":8000",
		},
		Storage: StorageConfig{
			Mode:       "mysql",
			MySQLDSN:   "smh:score_maker_dev@tcp(127.0.0.1:24306)/score_maker_hub?charset=utf8mb4&parseTime=True&loc=Local",
			SQLitePath: "./data/score_maker_hub.db",
		},
		Paths: PathsConfig{
			DataDir:          "./data",
			UploadsDir:       "./data/uploads",
			OutputsDir:       "./data/outputs",
			ModelsDir:        "./data/models",
			DefaultOutputDir: "./data/outputs",
			HostOutputRoot:   "./data/outputs",
			HostModelsRoot:   "./data/models",
		},
		HF: HFConfig{
			Token:    "",
			Endpoint: "https://hf-mirror.com",
		},
		Runtimes: RuntimesConfig{
			BandURL:  "http://127.0.0.1:24201",
			PianoURL: "http://127.0.0.1:24202",
		},
		MaxUploadMB: 512,
	}
}

func Load(path string) (*Config, error) {
	cfg := Default()
	if path != "" {
		raw, err := os.ReadFile(path)
		if err == nil {
			if err := yaml.Unmarshal(raw, cfg); err != nil {
				return nil, err
			}
		} else if !os.IsNotExist(err) {
			return nil, err
		}
	}
	applyEnv(cfg)
	return cfg, nil
}

func applyEnv(cfg *Config) {
	if v := os.Getenv("HTTP_ADDR"); v != "" {
		cfg.Server.HTTPAddr = v
	}
	if v := os.Getenv("STORAGE_MODE"); v != "" {
		cfg.Storage.Mode = v
	}
	if v := os.Getenv("MYSQL_DSN"); v != "" {
		cfg.Storage.MySQLDSN = v
	}
	if v := os.Getenv("SQLITE_PATH"); v != "" {
		cfg.Storage.SQLitePath = v
	}
	if v := os.Getenv("DATA_DIR"); v != "" {
		cfg.Paths.DataDir = v
	}
	if v := os.Getenv("UPLOADS_DIR"); v != "" {
		cfg.Paths.UploadsDir = v
	}
	if v := os.Getenv("OUTPUTS_DIR"); v != "" {
		cfg.Paths.OutputsDir = v
	}
	if v := os.Getenv("MODELS_DIR"); v != "" {
		cfg.Paths.ModelsDir = v
	}
	if v := os.Getenv("DEFAULT_OUTPUT_DIR"); v != "" {
		cfg.Paths.DefaultOutputDir = v
	}
	if v := os.Getenv("HOST_OUTPUT_ROOT"); v != "" {
		cfg.Paths.HostOutputRoot = v
	}
	if v := os.Getenv("HOST_MODELS_ROOT"); v != "" {
		cfg.Paths.HostModelsRoot = v
	}
	if v := os.Getenv("SMH_RUNTIME_ENV_DIR"); v != "" {
		cfg.Paths.RuntimeEnvDir = v
	}
	if v := os.Getenv("HF_TOKEN"); v != "" {
		cfg.HF.Token = v
	}
	if v := os.Getenv("HF_ENDPOINT"); v != "" {
		cfg.HF.Endpoint = v
	}
	if v := os.Getenv("RUNTIME_BAND_URL"); v != "" {
		cfg.Runtimes.BandURL = v
	}
	if v := os.Getenv("RUNTIME_PIANO_URL"); v != "" {
		cfg.Runtimes.PianoURL = v
	}
	if v := os.Getenv("MAX_UPLOAD_MB"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil && n > 0 {
			cfg.MaxUploadMB = n
		}
	}
}
