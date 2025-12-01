package drive

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/gabejones11/go-cloud-backup-cli/internal/logger"
	"github.com/gabejones11/go-cloud-backup-cli/internal/provider"
	"github.com/gabejones11/go-cloud-backup-cli/internal/scan"
	"google.golang.org/api/drive/v3"
)

type DriveProvider struct {
	srv         *drive.Service
	folderCache map[string]string
	mu          sync.Mutex
}

// New initializes a DriveProvider with an authenticated Drive client.
func New(ctx context.Context) (provider.Provider, error) {
	srv, err := newDriveService(ctx)
	if err != nil {
		return nil, err
	}
	return &DriveProvider{
		srv:         srv,
		folderCache: make(map[string]string),
	}, nil
}

// EnsureRoot ensures there is a top-level folder for this backup name and returns its folder ID.
func (p *DriveProvider) EnsureRoot(backupName string) (string, error) {
	// We look for a folder with this name in the root of the Drive.
	q := fmt.Sprintf(
		"name = '%s' and mimeType = 'application/vnd.google-apps.folder' and 'root' in parents and trashed = false",
		escapeSingleQuotes(backupName),
	)

	res, err := p.srv.Files.List().
		Q(q).
		Fields("files(id, name)").
		PageSize(1).
		Do()
	if err != nil {
		return "", fmt.Errorf("error searching for root folder %q: %w", backupName, err)
	}

	if len(res.Files) > 0 {
		rootID := res.Files[0].Id
		p.mu.Lock()
		p.folderCache[""] = rootID
		p.mu.Unlock()
		return rootID, nil
	}

	// Not found → create it
	f := &drive.File{
		Name:     backupName,
		MimeType: "application/vnd.google-apps.folder",
		Parents:  []string{"root"},
	}

	created, err := p.srv.Files.Create(f).Fields("id, name").Do()
	if err != nil {
		return "", fmt.Errorf("error creating root folder %q: %w", backupName, err)
	}

	rootID := created.Id
	p.mu.Lock()
	p.folderCache[""] = rootID
	p.mu.Unlock()

	logger.Infoln("[drive] Created root folder %q (id=%s)", backupName, rootID)
	return rootID, nil
}

// UploadFile mirrors the directory structure under remoteRootID and uploads the file.
func (p *DriveProvider) UploadFile(remoteRootID string, file scan.FileMeta) error {
	// Determine which folder this file should live in.
	folderID, fileName, err := p.ensureFolderPath(remoteRootID, file.RelPath)
	if err != nil {
		return fmt.Errorf("ensureFolderPath failed for %s: %w", file.RelPath, err)
	}

	localPath := file.Path
	f, err := os.Open(localPath)
	if err != nil {
		return fmt.Errorf("unable to open local file %s: %w", localPath, err)
	}
	defer f.Close()

	fileMetadata := &drive.File{
		Name:    fileName,
		Parents: []string{folderID},
	}

	_, err = p.srv.Files.Create(fileMetadata).Media(f).Do()
	if err != nil {
		return fmt.Errorf("drive upload failed for %s: %w", file.RelPath, err)
	}

	logger.Infoln("[drive] Uploaded %s (%s) → folderID=%s",
		file.RelPath, scan.HumanSize(file.Size), folderID)

	return nil
}

// ensureFolderPath ensures the folder hierarchy for the file exists under remoteRootID.
// Returns the final folder ID and the base filename.
func (p *DriveProvider) ensureFolderPath(remoteRootID, relPath string) (string, string, error) {
	dir, fileName := filepath.Split(relPath)
	if dir == "" || dir == "." {
		// File lives directly under root
		return remoteRootID, fileName, nil
	}

	// Normalize dir to forward-slash and trim trailing slash
	dir = strings.TrimSuffix(filepath.ToSlash(dir), "/")
	parts := strings.Split(dir, "/")

	p.mu.Lock()
	defer p.mu.Unlock()

	parentID := remoteRootID
	currentPath := ""

	for _, part := range parts {
		if part == "" {
			continue
		}

		if currentPath == "" {
			currentPath = part
		} else {
			currentPath = currentPath + "/" + part
		}

		// Check cache first
		if id, ok := p.folderCache[currentPath]; ok {
			parentID = id
			continue
		}

		// Not in cache → look for it in Drive
		folderID, err := p.findOrCreateFolder(parentID, part)
		if err != nil {
			return "", "", err
		}

		p.folderCache[currentPath] = folderID
		parentID = folderID
	}

	return parentID, fileName, nil
}

func (p *DriveProvider) findOrCreateFolder(parentID, name string) (string, error) {
	q := fmt.Sprintf(
		"name = '%s' and mimeType = 'application/vnd.google-apps.folder' and '%s' in parents and trashed = false",
		escapeSingleQuotes(name),
		parentID,
	)

	res, err := p.srv.Files.List().
		Q(q).
		Fields("files(id, name)").
		PageSize(1).
		Do()
	if err != nil {
		return "", fmt.Errorf("error searching for folder %q: %w", name, err)
	}

	if len(res.Files) > 0 {
		return res.Files[0].Id, nil
	}

	// Create new folder
	f := &drive.File{
		Name:     name,
		MimeType: "application/vnd.google-apps.folder",
		Parents:  []string{parentID},
	}

	created, err := p.srv.Files.Create(f).Fields("id, name").Do()
	if err != nil {
		return "", fmt.Errorf("error creating folder %q: %w", name, err)
	}

	logger.Infoln("[drive] Created folder %q (id=%s, parent=%s)", name, created.Id, parentID)
	return created.Id, nil
}

func escapeSingleQuotes(s string) string {
	return strings.ReplaceAll(s, "'", "\\'")
}
