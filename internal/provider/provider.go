package provider

import "github.com/gabejones11/go-cloud-backup-cli/internal/scan"

type Provider interface {
	EnsureRoot(backupName string) (string, error)
	UploadFile(remoteRootID string, file scan.FileMeta) error
}
