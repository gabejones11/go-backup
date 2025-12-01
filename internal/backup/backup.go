package backup

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/gabejones11/go-cloud-backup-cli/internal/logger"
	"github.com/gabejones11/go-cloud-backup-cli/internal/provider/drive"
	"github.com/gabejones11/go-cloud-backup-cli/internal/scan"
)

// Config holds the high-level backup settings for one run.
type Config struct {
	SourceDir    string
	BackupName   string
	DryRun       bool
	IgnoreHidden bool
	Concurrency  int
}

func RunBackup(cfg Config) error {
	start := time.Now()

	logger.Infoln("Starting backup scan...")

	files, totalSize, err := scan.CollectFiles(cfg.SourceDir, cfg.IgnoreHidden)
	if err != nil {
		return fmt.Errorf("scan failed: %w", err)
	}

	logger.Success("Scan complete. Found %d files, total size %s",
		len(files), scan.HumanSize(totalSize))

	if len(files) == 0 {
		logger.Warning("No files found. Nothing to do.")
		return nil
	}

	logger.Infoln("\nFiles (relative paths under backup root):")
	for _, f := range files {
		logger.Infoln("  %s (%s)", f.RelPath, scan.HumanSize(f.Size))
	}

	logger.Infoln("\nElapsed (scan only): %s", time.Since(start))

	if cfg.DryRun {
		logger.Warning("\nDry run only. Skipping upload phase.")
		return nil
	}

	// ----- Upload phase (stubbed via DriveProvider) -----

	ctx := context.Background()

	prov, err := drive.New(ctx)
	if err != nil {
		return fmt.Errorf("failed to initialize Drive provider: %w", err)
	}

	rootID, err := prov.EnsureRoot(cfg.BackupName)
	if err != nil {
		return fmt.Errorf("ensure remote root failed: %w", err)
	}

	logger.Infoln("\nStarting upload phase to remote root: %s", rootID)

	workerCount := cfg.Concurrency
	if workerCount <= 0 {
		workerCount = 1
	}

	type uploadResult struct {
		File scan.FileMeta
		Err  error
	}

	fileCh := make(chan scan.FileMeta)
	resultCh := make(chan uploadResult)

	var wg sync.WaitGroup
	wg.Add(workerCount)

	// Start worker goroutines
	for i := 0; i < workerCount; i++ {
		go func(workerID int) {
			defer wg.Done()
			for f := range fileCh {
				err := prov.UploadFile(rootID, f)
				resultCh <- uploadResult{File: f, Err: err}
			}
		}(i)
	}

	// Close result channel when all workers are done
	go func() {
		wg.Wait()
		close(resultCh)
	}()

	// Feed files into workers
	go func() {
		for _, f := range files {
			fileCh <- f
		}
		close(fileCh)
	}()

	total := len(files)
	uploaded := 0
	failed := 0

	for res := range resultCh {
		if res.Err != nil {
			logger.Error("Upload failed for %s: %v", res.File.RelPath, res.Err)
			failed++
		} else {
			uploaded++
		}

		percent := float64(uploaded+failed) / float64(total) * 100
		logger.Info("\rUploading files: %d/%d (%.1f%%)", uploaded+failed, total, percent)
	}

	logger.Infoln("") // Newline after the progress bar
	if failed > 0 {
		logger.Warning("\nUploaded %d/%d files successfully. %d failed.", uploaded, total, failed)
	} else {
		logger.Success("\nUploaded %d/%d files successfully.", uploaded, total)
	}
	logger.Infoln("Total elapsed (scan + upload): %s", time.Since(start))

	return nil
}
