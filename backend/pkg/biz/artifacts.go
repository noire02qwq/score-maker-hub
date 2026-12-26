package biz

import (
	"archive/zip"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

var ErrInvalidArtifactPath = errors.New("invalid or unsafe artifact path")

type ArtifactNode struct {
	Name     string         `json:"name"`
	Path     string         `json:"path"`
	IsDir    bool           `json:"is_dir"`
	Size     int64          `json:"size"`
	Kind     string         `json:"kind"` // dir | midi | pdf | musicxml | audio | json | csv | text | binary
	Children []ArtifactNode `json:"children,omitempty"`
}

func ClassifyArtifactKind(filename string, isDir bool) string {
	if isDir {
		return "dir"
	}
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".mid", ".midi":
		return "midi"
	case ".pdf":
		return "pdf"
	case ".musicxml", ".xml", ".mxl":
		return "musicxml"
	case ".wav", ".mp3", ".flac", ".ogg", ".m4a", ".aac":
		return "audio"
	case ".json":
		return "json"
	case ".csv":
		return "csv"
	case ".txt", ".md", ".log":
		return "text"
	default:
		return "binary"
	}
}

func BuildArtifactTree(rootDir string) ([]ArtifactNode, int, int64, error) {
	info, err := os.Stat(rootDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []ArtifactNode{}, 0, 0, nil
		}
		return nil, 0, 0, err
	}
	if !info.IsDir() {
		return []ArtifactNode{}, 0, 0, nil
	}
	nodes, fc, tb, err := readArtifactDir(rootDir, "")
	if err != nil {
		return nil, 0, 0, err
	}
	return nodes, fc, tb, nil
}

func readArtifactDir(absDir, relPrefix string) ([]ArtifactNode, int, int64, error) {
	entries, err := os.ReadDir(absDir)
	if err != nil {
		return nil, 0, 0, err
	}
	sort.Slice(entries, func(i, j int) bool {
		di, dj := entries[i].IsDir(), entries[j].IsDir()
		if di != dj {
			return di
		}
		return strings.ToLower(entries[i].Name()) < strings.ToLower(entries[j].Name())
	})

	nodes := make([]ArtifactNode, 0, len(entries))
	fileCount := 0
	var totalBytes int64

	for _, e := range entries {
		name := e.Name()
		rel := name
		if relPrefix != "" {
			rel = relPrefix + "/" + name
		}
		full := filepath.Join(absDir, name)
		if e.IsDir() {
			children, cCount, cBytes, err := readArtifactDir(full, rel)
			if err != nil {
				return nil, 0, 0, err
			}
			nodes = append(nodes, ArtifactNode{
				Name:     name,
				Path:     rel,
				IsDir:    true,
				Size:     cBytes,
				Kind:     "dir",
				Children: children,
			})
			fileCount += cCount
			totalBytes += cBytes
			continue
		}
		fi, err := e.Info()
		if err != nil {
			continue
		}
		nodes = append(nodes, ArtifactNode{
			Name:  name,
			Path:  rel,
			IsDir: false,
			Size:  fi.Size(),
			Kind:  ClassifyArtifactKind(name, false),
		})
		fileCount++
		totalBytes += fi.Size()
	}
	return nodes, fileCount, totalBytes, nil
}

func ResolveArtifactPath(rootDir, relPath string) (string, error) {
	trimmed := strings.TrimSpace(strings.ReplaceAll(relPath, "\\", "/"))
	if trimmed == "" || strings.HasPrefix(trimmed, "/") || filepath.IsAbs(relPath) {
		return "", ErrInvalidArtifactPath
	}
	// Windows drive letter guard (e.g. C:/...)
	if len(trimmed) >= 2 && trimmed[1] == ':' {
		return "", ErrInvalidArtifactPath
	}
	absRoot, err := filepath.Abs(filepath.Clean(rootDir))
	if err != nil {
		return "", ErrInvalidArtifactPath
	}
	joined := filepath.Join(absRoot, filepath.FromSlash(trimmed))
	absTarget, err := filepath.Abs(filepath.Clean(joined))
	if err != nil {
		return "", ErrInvalidArtifactPath
	}
	rel, err := filepath.Rel(absRoot, absTarget)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return "", ErrInvalidArtifactPath
	}
	return absTarget, nil
}

func WriteDirectoryZip(rootDir string, w io.Writer) error {
	zw := zip.NewWriter(w)
	err := filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(rootDir, path)
		if err != nil {
			return err
		}
		arcName := filepath.ToSlash(rel)
		fh, err := zip.FileInfoHeader(mustInfo(d))
		if err != nil {
			return err
		}
		fh.Name = arcName
		fh.Method = zip.Deflate
		entryWriter, err := zw.CreateHeader(fh)
		if err != nil {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = io.Copy(entryWriter, f)
		return err
	})
	closeErr := zw.Close()
	if err != nil {
		return err
	}
	return closeErr
}

func mustInfo(d fs.DirEntry) fs.FileInfo {
	info, _ := d.Info()
	return info
}
