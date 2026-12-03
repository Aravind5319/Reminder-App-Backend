package services

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"os"
	"strings"

	"openruntimes/handler/internal/config"

	"github.com/appwrite/sdk-for-go/file"
	"github.com/appwrite/sdk-for-go/storage"
)

type StorageService struct {
	Config  *config.Config
	Storage *storage.Storage
}

func NewStorageService(cfg *config.Config, st *storage.Storage) *StorageService {
	return &StorageService{
		Config:  cfg,
		Storage: st,
	}
}

type UploadFileResult struct {
	FileID string `json:"fileId"`
	URL    string `json:"url"`
}

type FileMetaResult struct {
	FileID   string `json:"fileId"`
	Name     string `json:"name"`
	MimeType string `json:"mimeType"`
	Size     int    `json:"size"`
}

type FileDataResult struct {
	FileID     string `json:"fileId"`
	Name       string `json:"name"`
	MimeType   string `json:"mimeType"`
	Size       int    `json:"size"`
	DataBase64 string `json:"dataBase64"`
}

func (s *StorageService) UploadBase64File(fileName string, base64Data string) (*UploadFileResult, error) {
	if s.Config.StorageBucketID == "" {
		return nil, fmt.Errorf("storage bucket ID is not configured")
	}

	cleanName := strings.TrimSpace(fileName)
	if cleanName == "" {
		cleanName = "attachment"
	}

	// Strip optional data URL prefix (e.g. "data:image/png;base64,...")
	if idx := strings.Index(base64Data, ","); idx != -1 && strings.Contains(base64Data[:idx], ";base64") {
		base64Data = base64Data[idx+1:]
	}

	rawBytes, err := base64.StdEncoding.DecodeString(base64Data)
	if err != nil {
		return nil, fmt.Errorf("invalid base64 file data: %w", err)
	}

	tmp, err := os.CreateTemp("", "appwrite-upload-*")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	if _, err := tmp.Write(rawBytes); err != nil {
		tmp.Close()
		return nil, fmt.Errorf("failed to write temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return nil, fmt.Errorf("failed to close temp file: %w", err)
	}

	uploaded, err := s.Storage.CreateFile(
		s.Config.StorageBucketID,
		"unique()",
		file.NewInputFile(tmpPath, cleanName),
		s.Storage.WithCreateFilePermissions([]string{`read("any")`}),
	)
	if err != nil {
		return nil, err
	}

	endpoint := strings.TrimRight(s.Config.Endpoint, "/")
	viewURL := fmt.Sprintf(
		"%s/storage/buckets/%s/files/%s/view?project=%s",
		endpoint,
		url.PathEscape(s.Config.StorageBucketID),
		url.PathEscape(uploaded.Id),
		url.QueryEscape(s.Config.ProjectID),
	)

	return &UploadFileResult{
		FileID: uploaded.Id,
		URL:    viewURL,
	}, nil
}

func (s *StorageService) GetFileMeta(fileID string) (*FileMetaResult, error) {
	if s.Config.StorageBucketID == "" {
		return nil, fmt.Errorf("storage bucket ID is not configured")
	}

	meta, err := s.Storage.GetFile(s.Config.StorageBucketID, fileID)
	if err != nil {
		return nil, err
	}

	return &FileMetaResult{
		FileID:   meta.Id,
		Name:     meta.Name,
		MimeType: meta.MimeType,
		Size:     meta.SizeOriginal,
	}, nil
}

func (s *StorageService) GetFileData(fileID string) (*FileDataResult, error) {
	if s.Config.StorageBucketID == "" {
		return nil, fmt.Errorf("storage bucket ID is not configured")
	}

	meta, err := s.Storage.GetFile(s.Config.StorageBucketID, fileID)
	if err != nil {
		return nil, err
	}

	rawPtr, err := s.Storage.GetFileView(s.Config.StorageBucketID, fileID)
	if err != nil {
		return nil, err
	}

	var encoded string
	if rawPtr != nil {
		encoded = base64.StdEncoding.EncodeToString(*rawPtr)
	}

	return &FileDataResult{
		FileID:     meta.Id,
		Name:       meta.Name,
		MimeType:   meta.MimeType,
		Size:       meta.SizeOriginal,
		DataBase64: encoded,
	}, nil
}
