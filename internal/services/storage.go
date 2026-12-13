package services

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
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
	FileID      string `json:"fileId"`
	Name        string `json:"name"`
	MimeType    string `json:"mimeType"`
	Size        int    `json:"size"`
	DataBase64  string `json:"dataBase64"`
	PreviewText string `json:"previewText,omitempty"`
}

func (s *StorageService) UploadBase64File(fileName string, base64Data string) (*UploadFileResult, error) {
	if s.Config.StorageBucketID == "" {
		return nil, fmt.Errorf("storage bucket ID is not configured")
	}

	cleanName := strings.TrimSpace(fileName)
	if cleanName == "" {
		cleanName = "attachment.jpg"
	} else if filepath.Ext(cleanName) == "" {
		cleanName += ".jpg"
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
	if err != nil && strings.Contains(strings.ToLower(err.Error()), "extension not allowed") {
		ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(cleanName)), ".")
		if ext != "" {
			if bucket, bErr := s.Storage.GetBucket(s.Config.StorageBucketID); bErr == nil && bucket != nil && len(bucket.AllowedFileExtensions) > 0 {
				alreadyAllowed := false
				for _, existing := range bucket.AllowedFileExtensions {
					if strings.EqualFold(existing, ext) {
						alreadyAllowed = true
						break
					}
				}
				if !alreadyAllowed {
					nextExts := append([]string{}, bucket.AllowedFileExtensions...)
					nextExts = append(nextExts, ext)
					if _, uErr := s.Storage.UpdateBucket(
						s.Config.StorageBucketID,
						bucket.Name,
						s.Storage.WithUpdateBucketAllowedFileExtensions(nextExts),
						s.Storage.WithUpdateBucketFileSecurity(bucket.FileSecurity),
						s.Storage.WithUpdateBucketPermissions(bucket.Permissions),
						s.Storage.WithUpdateBucketEnabled(bucket.Enabled),
					); uErr == nil {
						uploaded, err = s.Storage.CreateFile(
							s.Config.StorageBucketID,
							"unique()",
							file.NewInputFile(tmpPath, cleanName),
							s.Storage.WithCreateFilePermissions([]string{`read("any")`}),
						)
					}
				}
			}
		}
	}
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

	var rawBytes []byte
	if rawPtr != nil {
		rawBytes = *rawPtr
	}

	previewText := extractOfficePreviewText(meta.Name, meta.MimeType, rawBytes)

	return &FileDataResult{
		FileID:      meta.Id,
		Name:        meta.Name,
		MimeType:    meta.MimeType,
		Size:        meta.SizeOriginal,
		DataBase64:  base64.StdEncoding.EncodeToString(rawBytes),
		PreviewText: previewText,
	}, nil
}

func isStorageNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "404") ||
		strings.Contains(msg, "not found") ||
		strings.Contains(msg, "could not be found") ||
		strings.Contains(msg, "storage_file_not_found")
}

func (s *StorageService) ExtractFileIDFromURL(rawURL string) string {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return ""
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return ""
	}
	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	for i := 0; i+3 < len(parts); i++ {
		if parts[i] == "buckets" && parts[i+2] == "files" {
			bucketID := parts[i+1]
			fileID := parts[i+3]
			if s.Config.StorageBucketID != "" && bucketID != s.Config.StorageBucketID {
				return ""
			}
			decoded, decErr := url.PathUnescape(fileID)
			if decErr == nil && decoded != "" {
				return decoded
			}
			return fileID
		}
	}
	return ""
}

func (s *StorageService) DeleteFile(fileID string) error {
	if s.Config.StorageBucketID == "" {
		return fmt.Errorf("storage bucket ID is not configured")
	}
	cleanID := strings.TrimSpace(fileID)
	if cleanID == "" {
		return fmt.Errorf("fileId is required")
	}
	_, err := s.Storage.DeleteFile(s.Config.StorageBucketID, cleanID)
	if err != nil && !isStorageNotFoundError(err) {
		return err
	}
	return nil
}

func (s *StorageService) DeleteFileByURL(rawURL string) error {
	fileID := s.ExtractFileIDFromURL(rawURL)
	if fileID == "" {
		return nil
	}
	return s.DeleteFile(fileID)
}

func extractOfficePreviewText(fileName, mimeType string, raw []byte) string {
	if len(raw) == 0 {
		return ""
	}
	ext := strings.ToLower(filepath.Ext(fileName))
	lowerMime := strings.ToLower(mimeType)

	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return ""
	}

	switch {
	case ext == ".docx" || strings.Contains(lowerMime, "wordprocessingml"):
		return extractDocxText(zr)
	case ext == ".pptx" || strings.Contains(lowerMime, "presentationml"):
		return extractPptxText(zr)
	case ext == ".xlsx" || strings.Contains(lowerMime, "spreadsheetml"):
		return extractXlsxText(zr)
	default:
		return ""
	}
}

func readZipEntry(zr *zip.Reader, targetName string) ([]byte, bool) {
	for _, f := range zr.File {
		if f.Name == targetName {
			rc, err := f.Open()
			if err != nil {
				return nil, false
			}
			defer rc.Close()
			data, err := io.ReadAll(rc)
			if err != nil {
				return nil, false
			}
			return data, true
		}
	}
	return nil, false
}

func extractDocxText(zr *zip.Reader) string {
	data, ok := readZipEntry(zr, "word/document.xml")
	if !ok {
		return ""
	}

	dec := xml.NewDecoder(bytes.NewReader(data))
	var out strings.Builder
	var paraBuf strings.Builder
	inText := false
	inTableRow := false
	cellIdx := 0

	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "tr":
				inTableRow = true
				cellIdx = 0
			case "tc":
				if inTableRow && cellIdx > 0 && paraBuf.Len() > 0 {
					paraBuf.WriteString("  |  ")
				}
				cellIdx++
			case "t", "delText":
				inText = true
			case "tab":
				paraBuf.WriteString("  ")
			case "br", "cr":
				paraBuf.WriteByte('\n')
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "t", "delText":
				inText = false
			case "p":
				if !inTableRow {
					line := strings.TrimSpace(paraBuf.String())
					if line != "" {
						if out.Len() > 0 {
							out.WriteString("\n\n")
						}
						out.WriteString(line)
					}
					paraBuf.Reset()
				}
			case "tr":
				line := strings.TrimSpace(paraBuf.String())
				if line != "" {
					if out.Len() > 0 {
						out.WriteByte('\n')
					}
					out.WriteString(line)
				}
				paraBuf.Reset()
				inTableRow = false
			}
		case xml.CharData:
			if inText {
				paraBuf.Write(t)
			}
		}
	}

	if leftover := strings.TrimSpace(paraBuf.String()); leftover != "" {
		if out.Len() > 0 {
			out.WriteByte('\n')
		}
		out.WriteString(leftover)
	}

	return out.String()
}

func extractPptxText(zr *zip.Reader) string {
	var slideNames []string
	for _, f := range zr.File {
		if strings.HasPrefix(f.Name, "ppt/slides/slide") && strings.HasSuffix(f.Name, ".xml") {
			slideNames = append(slideNames, f.Name)
		}
	}
	sort.Slice(slideNames, func(i, j int) bool {
		return slideNumber(slideNames[i]) < slideNumber(slideNames[j])
	})

	var out strings.Builder
	for idx, name := range slideNames {
		data, ok := readZipEntry(zr, name)
		if !ok {
			continue
		}
		slideText := extractTextByTag(data, "p", "t")
		if slideText == "" {
			continue
		}
		if out.Len() > 0 {
			out.WriteString("\n\n")
		}
		out.WriteString(fmt.Sprintf("--- Slide %d ---\n", idx+1))
		out.WriteString(slideText)
	}
	return out.String()
}

func slideNumber(path string) int {
	base := strings.TrimPrefix(path, "ppt/slides/slide")
	base = strings.TrimSuffix(base, ".xml")
	n, _ := strconv.Atoi(base)
	return n
}

func extractXlsxText(zr *zip.Reader) string {
	var sharedStrings []string
	if ssData, ok := readZipEntry(zr, "xl/sharedStrings.xml"); ok {
		dec := xml.NewDecoder(bytes.NewReader(ssData))
		var cur strings.Builder
		inT := false
		for {
			tok, err := dec.Token()
			if err != nil {
				break
			}
			switch t := tok.(type) {
			case xml.StartElement:
				if t.Name.Local == "si" {
					cur.Reset()
				} else if t.Name.Local == "t" {
					inT = true
				}
			case xml.EndElement:
				if t.Name.Local == "t" {
					inT = false
				} else if t.Name.Local == "si" {
					sharedStrings = append(sharedStrings, cur.String())
				}
			case xml.CharData:
				if inT {
					cur.Write(t)
				}
			}
		}
	}

	sheetData, ok := readZipEntry(zr, "xl/worksheets/sheet1.xml")
	if !ok {
		return ""
	}

	dec := xml.NewDecoder(bytes.NewReader(sheetData))
	var out strings.Builder
	var rowVals []string
	cellType := ""
	inV := false
	var valBuf strings.Builder

	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "row":
				rowVals = nil
			case "c":
				cellType = ""
				for _, attr := range t.Attr {
					if attr.Name.Local == "t" {
						cellType = attr.Value
					}
				}
			case "v", "t":
				inV = true
				valBuf.Reset()
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "v", "t":
				inV = false
				rawVal := strings.TrimSpace(valBuf.String())
				if cellType == "s" {
					if idx, err := strconv.Atoi(rawVal); err == nil && idx >= 0 && idx < len(sharedStrings) {
						rawVal = sharedStrings[idx]
					}
				}
				if rawVal != "" {
					rowVals = append(rowVals, rawVal)
				}
			case "row":
				if len(rowVals) > 0 {
					if out.Len() > 0 {
						out.WriteByte('\n')
					}
					out.WriteString(strings.Join(rowVals, "  |  "))
				}
			}
		case xml.CharData:
			if inV {
				valBuf.Write(t)
			}
		}
	}
	return out.String()
}

func extractTextByTag(data []byte, paraTag, textTag string) string {
	dec := xml.NewDecoder(bytes.NewReader(data))
	var out strings.Builder
	var paraBuf strings.Builder
	inText := false

	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if t.Name.Local == textTag {
				inText = true
			}
		case xml.EndElement:
			if t.Name.Local == textTag {
				inText = false
			} else if t.Name.Local == paraTag {
				if line := strings.TrimSpace(paraBuf.String()); line != "" {
					if out.Len() > 0 {
						out.WriteByte('\n')
					}
					out.WriteString(line)
				}
				paraBuf.Reset()
			}
		case xml.CharData:
			if inText {
				paraBuf.Write(t)
			}
		}
	}
	return out.String()
}
