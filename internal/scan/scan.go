package scan

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/gabejones11/go-cloud-backup-cli/internal/logger"
)

type FileMeta struct {
	Path    string // full local path
	RelPath string // path relative to source root
	Size    int64
}

func CollectFiles(root string, ignoreHidden bool) ([]FileMeta, int64, error) {
	var files []FileMeta
	var totalSize int64

	// Normalize root so RelPath is consistent
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to resolve root path: %w", err)
	}

	err = filepath.WalkDir(absRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			logger.Warning("Warning: error accessing %s: %v", path, err)
			return nil // skip but keep going
		}

		name := d.Name()
		if ignoreHidden && len(name) > 0 && name[0] == '.' {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if d.IsDir() {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			logger.Warning("Warning: could not stat %s: %v", path, err)
			return nil
		}

		size := info.Size()

		// Compute path *relative to the root*
		relPath, err := filepath.Rel(absRoot, path)
		if err != nil {
			logger.Warning("Warning: could not compute relative path for %s: %v", path, err)
			return nil
		}

		files = append(files, FileMeta{
			Path:    path,
			RelPath: relPath,
			Size:    size,
		})
		totalSize += size

		return nil
	})

	if err != nil {
		return nil, 0, err
	}

	return files, totalSize, nil
}

func HumanSize(bytes int64) string {
	const (
		KB = 1024
		MB = 1024 * KB
		GB = 1024 * MB
	)

	switch {
	case bytes >= GB:
		return fmt.Sprintf("%.2f GB", float64(bytes)/float64(GB))
	case bytes >= MB:
		return fmt.Sprintf("%.2f MB", float64(bytes)/float64(MB))
	case bytes >= KB:
		return fmt.Sprintf("%.2f KB", float64(bytes)/float64(KB))
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}
