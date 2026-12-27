package biz

import (
	"os"
	"path/filepath"
	"strings"
)

type ModelID string

const (
	ModelDuET       ModelID = "duet"
	ModelMuScriptor ModelID = "muscriptor"
	ModelTranskun   ModelID = "transkun"
	ModelByteDance  ModelID = "bytedance"
	ModelAriaAMT    ModelID = "aria_amt"
)

type RuntimeTarget string

const (
	RuntimeBand  RuntimeTarget = "band"
	RuntimePiano RuntimeTarget = "piano"
)

type ModelSpec struct {
	ID                ModelID        `json:"id"`
	DisplayName       string         `json:"display_name"`
	Category          string         `json:"category"` // piano | band
	Runtime           RuntimeTarget  `json:"runtime"`
	Description       string         `json:"description"`
	DescriptionKey    string         `json:"description_key,omitempty"`
	RepoURL           string         `json:"repo_url"`
	License           string         `json:"license"`
	WeightsLicense    string         `json:"weights_license"`
	AcceptedExts      []string       `json:"accepted_exts"`
	RequiresHFToken   bool           `json:"requires_hf_token"`
	RequiresCUDA      bool           `json:"requires_cuda"`
	MusicXMLMode      string         `json:"musicxml_mode"`      // native | adapted
	MusicXMLLabel     string         `json:"musicxml_label"`     // 自带xml | 适配转xml
	MusicXMLLabelKey  string         `json:"musicxml_label_key,omitempty"`
	DefaultConfig     map[string]any `json:"default_config"`
	Outputs           []string       `json:"outputs"`
	Available         bool           `json:"available"`
	DisabledReason    string         `json:"disabled_reason,omitempty"`
	DisabledReasonKey string         `json:"disabled_reason_key,omitempty"`
	DisabledAction    string         `json:"disabled_action,omitempty"` // settings_hf | settings_cuda | ""
}

func ModelRegistry() []ModelSpec {
	audioExts := []string{".wav", ".mp3", ".flac", ".ogg", ".m4a"}
	return []ModelSpec{
		{
			ID:              ModelDuET,
			DisplayName:     "DuET",
			Category:        "piano",
			Runtime:         RuntimePiano,
			Description:      "Note–Frame 双编码钢琴演奏转可读五线谱模型，支持直接输入 MIDI 或经 Transkun v2 转写音频。",
			DescriptionKey:   "models.duet.description",
			RepoURL:          "https://github.com/wei-zeng98/DuET",
			License:          "MIT",
			WeightsLicense:   "CC BY-NC 4.0（非商用）",
			AcceptedExts:     append(append([]string{}, audioExts...), ".mid", ".midi"),
			RequiresHFToken:  false,
			RequiresCUDA:     false,
			MusicXMLMode:     "native",
			MusicXMLLabel:    "自带xml",
			MusicXMLLabelKey: "models.xmlBadge.native",
			DefaultConfig: map[string]any{
				"device":        "auto",
				"input_type":    "auto",
				"auto_keys":     true,
				"auto_spelling": true,
				"auto_runs":     true,
				"auto_gliss":    true,
				"key_switch":    6,
				"render_pdf":    true,
			},
			Outputs: []string{"score.musicxml", "score.mid", "performance.mid", "review.json", "notes.json", "score.npz", "frames.csv", "report.json", "score.pdf"},
		},
		{
			ID:              ModelMuScriptor,
			DisplayName:     "MuScriptor",
			Category:        "band",
			Runtime:         RuntimeBand,
			Description:      "Kyutai × Mirelo 多乐器全曲实时扒谱模型，支持乐器约束、流式音符块轨与 --format sheets 乐谱渲染。",
			DescriptionKey:   "models.muscriptor.description",
			RepoURL:          "https://github.com/muscriptor/muscriptor",
			License:          "MIT",
			WeightsLicense:   "CC BY-NC 4.0（非商用，Gated）",
			AcceptedExts:     audioExts,
			RequiresHFToken:  true,
			RequiresCUDA:     false, // small 可 CPU；large 单独在选项层校验 CUDA
			MusicXMLMode:     "native",
			MusicXMLLabel:    "自带xml",
			MusicXMLLabelKey: "models.xmlBadge.native",
			DefaultConfig: map[string]any{
				"model_size":   "small",
				"device":       "auto",
				"instruments":  []string{},
				"detect_tempo": "best-effort",
				"render_pdf":   true,
			},
			Outputs: []string{"score.musicxml", "transcription.mid", "score.mid", "notes.json", "beat_grid.json", "report.json", "full_score.pdf", "*.pdf"},
		},
		{
			ID:              ModelTranskun,
			DisplayName:     "Transkun",
			Category:        "piano",
			Runtime:         RuntimePiano,
			Description:      "Transformer + Neural Semi-CRF 高精度钢琴音频转 MIDI 模型（V2 No Pedal Ext），自动转写 MusicXML。",
			DescriptionKey:   "models.transkun.description",
			RepoURL:          "https://github.com/Yujia-Yan/Transkun",
			License:          "MIT",
			WeightsLicense:   "MIT（随包内置/公开）",
			AcceptedExts:     audioExts,
			RequiresHFToken:  false,
			RequiresCUDA:     false,
			MusicXMLMode:     "adapted",
			MusicXMLLabel:    "适配转xml",
			MusicXMLLabelKey: "models.xmlBadge.adapted",
			DefaultConfig: map[string]any{
				"device":           "auto",
				"segment_size":     20,
				"segment_hop_size": 10,
			},
			Outputs: []string{"score.musicxml", "transcription.mid", "notes.json", "report.json"},
		},
		{
			ID:              ModelByteDance,
			DisplayName:     "ByteDance Piano",
			Category:        "piano",
			Runtime:         RuntimePiano,
			Description:      "高分辨率钢琴音符与延音踏板（CC64）CRNN 转录模型，隔离运行于 numpy<2.0 环境，自动转写 MusicXML。",
			DescriptionKey:   "models.bytedance.description",
			RepoURL:          "https://github.com/bytedance/piano_transcription",
			License:          "Apache-2.0",
			WeightsLicense:   "CC BY 4.0（Zenodo 公开）",
			AcceptedExts:     audioExts,
			RequiresHFToken:  false,
			RequiresCUDA:     false,
			MusicXMLMode:     "adapted",
			MusicXMLLabel:    "适配转xml",
			MusicXMLLabelKey: "models.xmlBadge.adapted",
			DefaultConfig: map[string]any{
				"device":                 "auto",
				"onset_threshold":        0.3,
				"offset_threshold":       0.3,
				"frame_threshold":        0.1,
				"pedal_offset_threshold": 0.2,
				"segment_seconds":        10,
			},
			Outputs: []string{"score.musicxml", "transcription.mid", "notes.json", "pedals.json", "report.json"},
		},
		{
			ID:              ModelAriaAMT,
			DisplayName:     "Aria-AMT",
			Category:        "piano",
			Runtime:         RuntimePiano,
			Description:      "EleutherAI 推出的 Whisper 式 Seq2Seq 鲁棒钢琴转录模型，抗噪能力强（刚需 CUDA），自动转写 MusicXML。",
			DescriptionKey:   "models.aria_amt.description",
			RepoURL:          "https://github.com/EleutherAI/aria-amt",
			License:          "Apache-2.0",
			WeightsLicense:   "见上游 loubb/aria-midi 许可说明",
			AcceptedExts:     audioExts,
			RequiresHFToken:  false,
			RequiresCUDA:     true,
			MusicXMLMode:     "adapted",
			MusicXMLLabel:    "适配转xml",
			MusicXMLLabelKey: "models.xmlBadge.adapted",
			DefaultConfig: map[string]any{
				"device":     "cuda",
				"variant":    "medium-double",
				"batch_size": 1,
				"compile":    false,
				"q8":         false,
			},
			Outputs: []string{"score.musicxml", "transcription.mid", "notes.json", "aria.log", "transcribe.log", "report.json"},
		},
	}
}

func EvaluateModelAvailability(cudaAvailable, hfTokenConfigured bool) []ModelSpec {
	specs := ModelRegistry()
	for i := range specs {
		s := &specs[i]
		s.Available = true
		s.DisabledReason = ""
		s.DisabledReasonKey = ""
		s.DisabledAction = ""
		if s.RequiresHFToken && !hfTokenConfigured {
			s.Available = false
			s.DisabledReason = "未配置 Hugging Face Token，请在设置页配置并同意模型许可"
			s.DisabledReasonKey = "models.disabled.hfToken"
			s.DisabledAction = "settings_hf"
			continue
		}
		if s.RequiresCUDA && !cudaAvailable {
			s.Available = false
			s.DisabledReason = "未检测到可用的本机 CUDA / PyTorch GPU 环境"
			s.DisabledReasonKey = "models.disabled.cuda"
			s.DisabledAction = "settings_cuda"
		}
	}
	return specs
}

type WeightFile struct {
	Name        string `json:"name"`
	OfficialURL string `json:"official_url"`
	MirrorURL   string `json:"mirror_url"`
}

type WeightSpec struct {
	ID              string       `json:"id"`
	ModelID         ModelID      `json:"model_id"`
	DisplayName     string       `json:"display_name"`
	SubDir          string       `json:"sub_dir"`
	MarkerFiles     []string     `json:"marker_files"`
	Files           []WeightFile `json:"files,omitempty"`
	EstimatedMB     int          `json:"estimated_mb"`
	RequiresHFToken bool         `json:"requires_hf_token"`
	RequiresCUDA    bool         `json:"requires_cuda"`
	License         string       `json:"license"`
	OfficialURL     string       `json:"official_url"`
	MirrorURL       string       `json:"mirror_url"`
	GatePageURL     string       `json:"gate_page_url,omitempty"`
}

type WeightStatus struct {
	WeightSpec
	LocalPath       string `json:"local_path"`
	Status          string `json:"status"` // ready | missing | builtin | downloading | error
	PresentFiles    int    `json:"present_files"`
	TotalBytes      int64  `json:"total_bytes"`
	DownloadedBytes int64  `json:"downloaded_bytes,omitempty"`
	ExpectedBytes   int64  `json:"expected_bytes,omitempty"`
	Percent         int    `json:"percent,omitempty"`
	ActiveFile      string `json:"active_file,omitempty"`
	DownloadError   string `json:"download_error,omitempty"`
}

func WeightCatalog() []WeightSpec {
	return []WeightSpec{
		{
			ID:          "muscriptor-small",
			ModelID:     ModelMuScriptor,
			DisplayName: "MuScriptor Small (~100M)",
			SubDir:      "muscriptor/small",
			MarkerFiles: []string{"model.safetensors"},
			Files: []WeightFile{
				{
					Name:        "config.json",
					OfficialURL: "https://huggingface.co/MuScriptor/muscriptor-small/resolve/main/config.json",
					MirrorURL:   "https://modelscope.cn/models/MuScriptor/muscriptor-small/resolve/master/config.json",
				},
				{
					Name:        "model.safetensors",
					OfficialURL: "https://huggingface.co/MuScriptor/muscriptor-small/resolve/main/model.safetensors",
					MirrorURL:   "https://modelscope.cn/models/MuScriptor/muscriptor-small/resolve/master/model.safetensors",
				},
			},
			EstimatedMB:     400,
			RequiresHFToken: true,
			RequiresCUDA:    false,
			License:         "CC BY-NC 4.0",
			OfficialURL:     "https://huggingface.co/MuScriptor/muscriptor-small/resolve/main/model.safetensors",
			MirrorURL:       "https://modelscope.cn/models/MuScriptor/muscriptor-small/resolve/master/model.safetensors",
			GatePageURL:     "https://huggingface.co/MuScriptor/muscriptor-small",
		},
		{
			ID:          "muscriptor-medium",
			ModelID:     ModelMuScriptor,
			DisplayName: "MuScriptor Medium (~300M)",
			SubDir:      "muscriptor/medium",
			MarkerFiles: []string{"model.safetensors"},
			Files: []WeightFile{
				{
					Name:        "config.json",
					OfficialURL: "https://huggingface.co/MuScriptor/muscriptor-medium/resolve/main/config.json",
					MirrorURL:   "https://modelscope.cn/models/MuScriptor/muscriptor-medium/resolve/master/config.json",
				},
				{
					Name:        "model.safetensors",
					OfficialURL: "https://huggingface.co/MuScriptor/muscriptor-medium/resolve/main/model.safetensors",
					MirrorURL:   "https://modelscope.cn/models/MuScriptor/muscriptor-medium/resolve/master/model.safetensors",
				},
			},
			EstimatedMB:     1200,
			RequiresHFToken: true,
			RequiresCUDA:    false,
			License:         "CC BY-NC 4.0",
			OfficialURL:     "https://huggingface.co/MuScriptor/muscriptor-medium/resolve/main/model.safetensors",
			MirrorURL:       "https://modelscope.cn/models/MuScriptor/muscriptor-medium/resolve/master/model.safetensors",
			GatePageURL:     "https://huggingface.co/MuScriptor/muscriptor-medium",
		},
		{
			ID:          "muscriptor-large",
			ModelID:     ModelMuScriptor,
			DisplayName: "MuScriptor Large (~1.3B · 刚需 GPU)",
			SubDir:      "muscriptor/large",
			MarkerFiles: []string{"model.safetensors"},
			Files: []WeightFile{
				{
					Name:        "config.json",
					OfficialURL: "https://huggingface.co/MuScriptor/muscriptor-large/resolve/main/config.json",
					MirrorURL:   "https://modelscope.cn/models/MuScriptor/muscriptor-large/resolve/master/config.json",
				},
				{
					Name:        "model.safetensors",
					OfficialURL: "https://huggingface.co/MuScriptor/muscriptor-large/resolve/main/model.safetensors",
					MirrorURL:   "https://modelscope.cn/models/MuScriptor/muscriptor-large/resolve/master/model.safetensors",
				},
			},
			EstimatedMB:     5500,
			RequiresHFToken: true,
			RequiresCUDA:    true,
			License:         "CC BY-NC 4.0",
			OfficialURL:     "https://huggingface.co/MuScriptor/muscriptor-large/resolve/main/model.safetensors",
			MirrorURL:       "https://modelscope.cn/models/MuScriptor/muscriptor-large/resolve/master/model.safetensors",
			GatePageURL:     "https://huggingface.co/MuScriptor/muscriptor-large",
		},
		{
			ID:          "duet",
			ModelID:     ModelDuET,
			DisplayName: "DuET (Wayne42/DuET)",
			SubDir:      "duet",
			MarkerFiles: []string{"config.json", "model.safetensors"},
			Files: []WeightFile{
				{
					Name:        "config.json",
					OfficialURL: "https://huggingface.co/Wayne42/DuET/resolve/main/config.json",
					MirrorURL:   "https://hf-mirror.com/Wayne42/DuET/resolve/main/config.json",
				},
				{
					Name:        "model.safetensors",
					OfficialURL: "https://huggingface.co/Wayne42/DuET/resolve/main/model.safetensors",
					MirrorURL:   "https://hf-mirror.com/Wayne42/DuET/resolve/main/model.safetensors",
				},
			},
			EstimatedMB:     450,
			RequiresHFToken: false,
			RequiresCUDA:    false,
			License:         "CC BY-NC 4.0",
			OfficialURL:     "https://huggingface.co/Wayne42/DuET/resolve/main/model.safetensors",
			MirrorURL:       "https://hf-mirror.com/Wayne42/DuET/resolve/main/model.safetensors",
			GatePageURL:     "https://huggingface.co/Wayne42/DuET",
		},
		{
			ID:              "transkun-v2",
			ModelID:         ModelTranskun,
			DisplayName:     "Transkun V2 (随包内置/可选自定义)",
			SubDir:          "transkun-v2",
			MarkerFiles:     []string{},
			EstimatedMB:     220,
			RequiresHFToken: false,
			RequiresCUDA:    false,
			License:         "MIT",
			OfficialURL:     "https://github.com/Yujia-Yan/Transkun",
			MirrorURL:       "https://github.com/Yujia-Yan/Transkun",
		},
		{
			ID:          "bytedance-piano",
			ModelID:     ModelByteDance,
			DisplayName: "ByteDance Piano (Note_pedal)",
			SubDir:      "bytedance-piano",
			MarkerFiles: []string{"note_F1=0.9677_pedal_F1=0.9186.pth"},
			Files: []WeightFile{
				{
					Name:        "note_F1=0.9677_pedal_F1=0.9186.pth",
					OfficialURL: "https://zenodo.org/record/4034264/files/CRNN_note_F1%3D0.9677_pedal_F1%3D0.9186.pth?download=1",
					MirrorURL:   "https://zenodo.org/record/4034264/files/CRNN_note_F1%3D0.9677_pedal_F1%3D0.9186.pth?download=1",
				},
			},
			EstimatedMB:     172,
			RequiresHFToken: false,
			RequiresCUDA:    false,
			License:         "CC BY 4.0",
			OfficialURL:     "https://zenodo.org/record/4034264/files/CRNN_note_F1%3D0.9677_pedal_F1%3D0.9186.pth?download=1",
			MirrorURL:       "https://zenodo.org/record/4034264/files/CRNN_note_F1%3D0.9677_pedal_F1%3D0.9186.pth?download=1",
		},
		{
			ID:          "aria-amt-medium-double",
			ModelID:     ModelAriaAMT,
			DisplayName: "Aria-AMT Medium Double (v1.0 · 刚需 GPU)",
			SubDir:      "aria-amt",
			MarkerFiles: []string{"piano-medium-double-1.0.safetensors"},
			Files: []WeightFile{
				{
					Name:        "piano-medium-double-1.0.safetensors",
					OfficialURL: "https://huggingface.co/datasets/loubb/aria-midi/resolve/main/piano-medium-double-1.0.safetensors?download=true",
					MirrorURL:   "https://hf-mirror.com/datasets/loubb/aria-midi/resolve/main/piano-medium-double-1.0.safetensors?download=true",
				},
			},
			EstimatedMB:     1400,
			RequiresHFToken: false,
			RequiresCUDA:    true,
			License:         "见 loubb/aria-midi 许可",
			OfficialURL:     "https://huggingface.co/datasets/loubb/aria-midi/resolve/main/piano-medium-double-1.0.safetensors?download=true",
			MirrorURL:       "https://hf-mirror.com/datasets/loubb/aria-midi/resolve/main/piano-medium-double-1.0.safetensors?download=true",
			GatePageURL:     "https://huggingface.co/datasets/loubb/aria-midi",
		},
	}
}

func IsValidWeightFile(name string, size int64) bool {
	if size <= 0 {
		return false
	}
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".json", ".txt", ".yaml", ".yml":
		return true
	default:
		return size > 1024
	}
}

func InspectWeights(modelsDir string) []WeightStatus {
	return inspectWeightsWithCatalog(modelsDir, WeightCatalog())
}

func inspectWeightsWithCatalog(modelsDir string, catalog []WeightSpec) []WeightStatus {
	out := make([]WeightStatus, 0, len(catalog))
	for _, spec := range catalog {
		dir := filepath.Join(modelsDir, filepath.FromSlash(spec.SubDir))
		ws := WeightStatus{
			WeightSpec: spec,
			LocalPath:  strings.ReplaceAll(dir, "\\", "/"),
			Status:     "missing",
		}
		if len(spec.MarkerFiles) == 0 {
			ws.Status = "builtin"
			out = append(out, ws)
			continue
		}
		present := 0
		var total int64
		for _, f := range spec.MarkerFiles {
			info, err := os.Stat(filepath.Join(dir, f))
			if err == nil && !info.IsDir() && IsValidWeightFile(f, info.Size()) {
				present++
				total += info.Size()
			}
		}
		ws.PresentFiles = present
		ws.TotalBytes = total
		if present == len(spec.MarkerFiles) {
			ws.Status = "ready"
			ws.Percent = 100
		}
		out = append(out, ws)
	}
	return out
}
