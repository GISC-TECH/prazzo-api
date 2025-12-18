package backup

import "time"

// BackupResponse represents a backup in list view
type BackupResponse struct {
	ID        string    `json:"id"`
	FileName  string    `json:"filename"`
	Size      int64     `json:"size"`
	Status    string    `json:"status"`
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"created_at"`
	CreatedBy string    `json:"created_by,omitempty"`
}

// BackupDetailResponse represents detailed backup information
type BackupDetailResponse struct {
	ID          string    `json:"id"`
	FileName    string    `json:"file_name"`
	Size        int64     `json:"size_mb"`
	Status      string    `json:"status"`
	Type        string    `json:"type"`
	Collections []string  `json:"collections"`
	CreatedAt   time.Time `json:"created_at"`
	DownloadURL string    `json:"download_url"`
}

// CreateBackupRequest represents request to create a backup
type CreateBackupRequest struct {
	Type        string   `json:"type"` // full, partial - defaults to "manual"
	Collections []string `json:"collections"`
}

// CreateBackupResponse represents the response after creating a backup
type CreateBackupResponse struct {
	ID       string `json:"id"`
	Status   string `json:"status"`
	Message  string `json:"message"`
}
