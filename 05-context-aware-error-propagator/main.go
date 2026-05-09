package main

import (
	"context"
	"fmt"
	"time"
)

type UploadService struct {
	auth     *AuthService
	metadata *MetadataService
	storage  *StorageService
}

func NewUploadService(auth *AuthService, metadata *MetadataService, storage *StorageService) *UploadService {
	return &UploadService{
		auth:     auth,
		metadata: metadata,
		storage:  storage,
	}
}

func (u *UploadService) Upload(ctx context.Context, authKey, fileID string) error {
	if _, err := u.auth.Process(ctx, authKey); err != nil {
		return fmt.Errorf("upload auth step failed for file %q: %w", fileID, err)
	}

	if _, err := u.metadata.Process(ctx, fileID); err != nil {
		return fmt.Errorf("upload metadata step failed for file %q: %w", fileID, err)
	}

	if _, err := u.storage.Process(ctx, fileID); err != nil {
		return fmt.Errorf("upload storage step failed for file %q: %w", fileID, err)
	}

	return nil
}

func main() {
	auth := NewAuthService(NewUserRepo())
	metadata := NewMetadataService()
	storage := NewStorageService()

	metadata.m["file-1"] = "report.pdf"
	storage.Set("file-1", "stored")

	upload := NewUploadService(auth, metadata, storage)

	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()

	if err := upload.Upload(ctx, "users", "file-1"); err != nil {
		fmt.Println("upload failed:", err)
		return
	}

	fmt.Println("upload succeeded")
}
