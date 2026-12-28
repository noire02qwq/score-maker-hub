package biz

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

var (
	ErrWeightNotFound     = errors.New("weight not found")
	ErrHFTokenRequired    = errors.New("hf token required for gated model")
	ErrAlreadyDownloading = errors.New("weight download already in progress")
	ErrWeightBuiltin      = errors.New("weight is built-in and does not require download")
)

type SkippedWeight struct {
	ID     string `json:"id"`
	Reason string `json:"reason"`
}

type downloadJob struct {
	cancel          context.CancelFunc
	status          string // downloading | error
	downloadedBytes int64
	expectedBytes   int64
	percent         int
	activeFile      string
	errMsg          string
}

type WeightsManager struct {
	modelsDir string
	catalog   []WeightSpec
	client    *http.Client
	mu        sync.Mutex
	jobs      map[string]*downloadJob
}

func isHFAuthHost(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	if h == "huggingface.co" || strings.HasSuffix(h, ".huggingface.co") {
		return true
	}
	if h == "hf-mirror.com" || strings.HasSuffix(h, ".hf-mirror.com") {
		return true
	}
	return h == "127.0.0.1" || h == "localhost"
}

func NewWeightsManager(modelsDir string, catalog []WeightSpec, client *http.Client) *WeightsManager {
	if len(catalog) == 0 {
		catalog = WeightCatalog()
	}
	if client == nil {
		client = &http.Client{
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 10 {
					return errors.New("stopped after 10 redirects")
				}
				if len(via) > 0 && isHFAuthHost(req.URL.Hostname()) {
					if auth := via[0].Header.Get("Authorization"); auth != "" {
						req.Header.Set("Authorization", auth)
					}
				} else {
					req.Header.Del("Authorization")
				}
				return nil
			},
		}
	}
	return &WeightsManager{
		modelsDir: modelsDir,
		catalog:   catalog,
		client:    client,
		jobs:      make(map[string]*downloadJob),
	}
}

func (wm *WeightsManager) findSpec(id string) (WeightSpec, bool) {
	for _, s := range wm.catalog {
		if s.ID == id {
			return s, true
		}
	}
	return WeightSpec{}, false
}

func (wm *WeightsManager) List() []WeightStatus {
	statuses := inspectWeightsWithCatalog(wm.modelsDir, wm.catalog)
	wm.mu.Lock()
	defer wm.mu.Unlock()
	for i := range statuses {
		ws := &statuses[i]
		job, ok := wm.jobs[ws.ID]
		if !ok {
			continue
		}
		if job.status == "downloading" {
			ws.Status = "downloading"
			ws.DownloadedBytes = job.downloadedBytes
			ws.ExpectedBytes = job.expectedBytes
			ws.Percent = job.percent
			ws.ActiveFile = job.activeFile
			ws.DownloadError = ""
		} else if job.status == "error" && ws.Status != "ready" {
			ws.Status = "error"
			ws.DownloadError = job.errMsg
			ws.ActiveFile = job.activeFile
		}
	}
	return statuses
}

func (wm *WeightsManager) StartDownload(id, source, hfToken string) error {
	spec, ok := wm.findSpec(id)
	if !ok {
		return ErrWeightNotFound
	}
	if len(spec.Files) == 0 {
		return ErrWeightBuiltin
	}
	if spec.RequiresHFToken && hfToken == "" {
		return ErrHFTokenRequired
	}

	wm.mu.Lock()
	if existing, running := wm.jobs[id]; running && existing.status == "downloading" {
		wm.mu.Unlock()
		return ErrAlreadyDownloading
	}
	ctx, cancel := context.WithCancel(context.Background())
	job := &downloadJob{
		cancel: cancel,
		status: "downloading",
	}
	wm.jobs[id] = job
	wm.mu.Unlock()

	go wm.runDownload(ctx, spec, source, hfToken, job)
	return nil
}

func (wm *WeightsManager) Cancel(id string) bool {
	wm.mu.Lock()
	job, ok := wm.jobs[id]
	if !ok || job.status != "downloading" {
		wm.mu.Unlock()
		return false
	}
	cancel := job.cancel
	delete(wm.jobs, id)
	wm.mu.Unlock()
	cancel()
	return true
}

func (wm *WeightsManager) StartDownloadAll(source, hfToken string) ([]string, []SkippedWeight) {
	started := make([]string, 0)
	skipped := make([]SkippedWeight, 0)
	statuses := wm.List()
	for _, ws := range statuses {
		if ws.Status == "builtin" {
			continue
		}
		if ws.Status == "ready" {
			skipped = append(skipped, SkippedWeight{ID: ws.ID, Reason: "已就绪"})
			continue
		}
		if ws.Status == "downloading" {
			skipped = append(skipped, SkippedWeight{ID: ws.ID, Reason: "正在下载"})
			continue
		}
		err := wm.StartDownload(ws.ID, source, hfToken)
		if err != nil {
			skipped = append(skipped, SkippedWeight{ID: ws.ID, Reason: err.Error()})
			continue
		}
		started = append(started, ws.ID)
	}
	return started, skipped
}

func (wm *WeightsManager) runDownload(ctx context.Context, spec WeightSpec, source, hfToken string, job *downloadJob) {
	dir := filepath.Join(wm.modelsDir, filepath.FromSlash(spec.SubDir))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		wm.finishError(spec.ID, job, err)
		return
	}

	var completedFilesBytes int64
	for _, f := range spec.Files {
		dst := filepath.Join(dir, f.Name)
		if info, err := os.Stat(dst); err == nil && !info.IsDir() && IsValidWeightFile(f.Name, info.Size()) {
			completedFilesBytes += info.Size()
			continue
		}

		// Preferred source first, then automatically fall back to the other source
		// (e.g. huggingface.co is often unreachable in some regions; hf-mirror.com may lag behind).
		candidates := make([]string, 0, 2)
		if source == "hf" {
			candidates = append(candidates, f.OfficialURL, f.MirrorURL)
		} else {
			candidates = append(candidates, f.MirrorURL, f.OfficialURL)
		}
		urls := make([]string, 0, 2)
		for _, u := range candidates {
			if u == "" {
				continue
			}
			dup := false
			for _, e := range urls {
				if e == u {
					dup = true
				}
			}
			if !dup {
				urls = append(urls, u)
			}
		}

		wm.mu.Lock()
		if wm.jobs[spec.ID] != job {
			wm.mu.Unlock()
			return
		}
		job.activeFile = f.Name
		wm.mu.Unlock()

		var n int64
		var err error
		var errs []string
		for _, url := range urls {
			n, err = wm.downloadSingleFile(ctx, url, dst, spec.RequiresHFToken, hfToken, spec.GatePageURL, spec.EstimatedMB, spec.ID, job, completedFilesBytes)
			if err == nil {
				break
			}
			if ctx.Err() != nil {
				wm.clearIfCurrent(spec.ID, job)
				return
			}
			errs = append(errs, err.Error())
		}
		if err != nil {
			wm.finishError(spec.ID, job, errors.New(strings.Join(errs, "；已自动切换另一下载源重试仍失败：")))
			return
		}
		completedFilesBytes += n
	}

	wm.clearIfCurrent(spec.ID, job)
}

func (wm *WeightsManager) downloadSingleFile(
	ctx context.Context,
	url, dst string,
	useToken bool,
	hfToken string,
	gatePageURL string,
	estimatedMB int,
	id string,
	job *downloadJob,
	priorBytes int64,
) (int64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	if useToken && hfToken != "" && isHFAuthHost(req.URL.Hostname()) {
		req.Header.Set("Authorization", "Bearer "+hfToken)
	}
	resp, err := wm.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		if gatePageURL != "" && useToken {
			return 0, fmt.Errorf("下载失败 HTTP %d：当前 Token 无权访问该仓库，请先前往 %s 同意许可，或切换至「国内镜像 (ModelScope / hf-mirror)」下载", resp.StatusCode, gatePageURL)
		}
		return 0, fmt.Errorf("下载失败 HTTP %d：鉴权未通过或无访问权限，请切换下载源后重试", resp.StatusCode)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return 0, fmt.Errorf("下载失败 HTTP %d: %s", resp.StatusCode, url)
	}

	part := dst + ".part"
	out, err := os.Create(part)
	if err != nil {
		return 0, err
	}
	cleanup := func() {
		_ = out.Close()
		_ = os.Remove(part)
	}

	expected := priorBytes
	if resp.ContentLength > 0 {
		expected += resp.ContentLength
	} else if estimatedMB > 0 {
		expected += int64(estimatedMB) * 1024 * 1024
	}
	wm.mu.Lock()
	if wm.jobs[id] == job {
		job.expectedBytes = expected
	}
	wm.mu.Unlock()

	buf := make([]byte, 32*1024)
	var written int64
	for {
		nr, rerr := resp.Body.Read(buf)
		if nr > 0 {
			nw, werr := out.Write(buf[:nr])
			if werr != nil {
				cleanup()
				return 0, werr
			}
			written += int64(nw)
			wm.mu.Lock()
			if wm.jobs[id] == job {
				job.downloadedBytes = priorBytes + written
				if job.expectedBytes > 0 {
					pct := int((job.downloadedBytes * 100) / job.expectedBytes)
					if job.downloadedBytes > 0 && pct == 0 {
						pct = 1
					}
					if pct > 99 {
						pct = 99
					}
					job.percent = pct
				}
			}
			wm.mu.Unlock()
		}
		if rerr != nil {
			if errors.Is(rerr, io.EOF) {
				break
			}
			cleanup()
			return 0, rerr
		}
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(part)
		return 0, err
	}
	if err := os.Rename(part, dst); err != nil {
		_ = os.Remove(part)
		return 0, err
	}
	return written, nil
}

func (wm *WeightsManager) finishError(id string, job *downloadJob, err error) {
	wm.mu.Lock()
	defer wm.mu.Unlock()
	if wm.jobs[id] == job {
		job.status = "error"
		job.errMsg = err.Error()
	}
}

func (wm *WeightsManager) clearIfCurrent(id string, job *downloadJob) {
	wm.mu.Lock()
	defer wm.mu.Unlock()
	if wm.jobs[id] == job {
		delete(wm.jobs, id)
	}
}
