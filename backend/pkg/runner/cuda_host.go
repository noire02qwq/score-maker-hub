package runner

import (
	"context"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	cudaVersionRe = regexp.MustCompile(`CUDA(?:\s+UMD)?\s+Version:\s*([0-9.]+)`)
	digitsRe      = regexp.MustCompile(`(\d+)`)
)

// CudaDownloadLinks 返回官方驱动、CUDA Toolkit 与容器工具链下载链接。
func CudaDownloadLinks() map[string]string {
	return map[string]string{
		"nvidia_driver":     "https://www.nvidia.cn/drivers/lookup/",
		"cuda_toolkit":      "https://developer.nvidia.com/cuda-downloads",
		"container_toolkit": "https://docs.nvidia.com/datacenter/cloud-native/container-toolkit/latest/install-guide.html",
	}
}

// ParseNvidiaSMIOutput 解析 nvidia-smi CSV 查询与表头输出（纯函数，便于单测）。
func ParseNvidiaSMIOutput(csvOut, headerOut string) *CudaSide {
	lines := strings.Split(strings.TrimSpace(csvOut), "\n")
	first := ""
	for _, l := range lines {
		t := strings.TrimSpace(l)
		if t != "" {
			first = t
			break
		}
	}
	if first == "" {
		return &CudaSide{
			Available: false,
			Reason:    "nvidia-smi 未返回可用 GPU 信息",
		}
	}
	parts := strings.Split(first, ",")
	name := strings.TrimSpace(parts[0])
	driver := ""
	memMiB := 0
	if len(parts) >= 2 {
		driver = strings.TrimSpace(parts[1])
	}
	if len(parts) >= 3 {
		if m := digitsRe.FindStringSubmatch(parts[2]); len(m) >= 2 {
			if n, err := strconv.Atoi(m[1]); err == nil {
				memMiB = n
			}
		}
	}
	cudaVer := ""
	if m := cudaVersionRe.FindStringSubmatch(headerOut); len(m) >= 2 {
		cudaVer = m[1]
	}
	return &CudaSide{
		Available: true,
		Name:      name,
		Driver:    driver,
		Cuda:      cudaVer,
		MemoryMiB: memMiB,
	}
}

// ProbeHostCUDA 在宿主机/当前环境调用 nvidia-smi 探测 NVIDIA 驱动与 GPU 信息。
func ProbeHostCUDA(ctx context.Context) *CudaSide {
	exe, err := exec.LookPath("nvidia-smi")
	if err != nil {
		return &CudaSide{
			Available: false,
			Reason:    "未找到 nvidia-smi，当前环境可能未安装 NVIDIA 驱动",
		}
	}
	pctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	qOut, qErr := exec.CommandContext(pctx, exe, "--query-gpu=name,driver_version,memory.total", "--format=csv,noheader").Output()
	if qErr != nil {
		return &CudaSide{
			Available: false,
			Reason:    "nvidia-smi 执行失败: " + qErr.Error(),
		}
	}
	hOut, _ := exec.CommandContext(pctx, exe).Output()
	return ParseNvidiaSMIOutput(string(qOut), string(hOut))
}
