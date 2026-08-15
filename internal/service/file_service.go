package service

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fin-ai/api/internal/config"
)

const maxUploadSize = 50 << 20 // 50 MB

type FileService struct {
	cfg *config.Config
}

func NewFileService(cfg *config.Config) *FileService {
	return &FileService{cfg: cfg}
}

func (s *FileService) SaveUpload(ctx context.Context, basePath, filename string, reader io.Reader) (string, error) {
	destDir := filepath.Join(s.cfg.FileUploadPath, basePath)
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return "", fmt.Errorf("crear directorio: %w", err)
	}

	// Sanitize nombre de archivo + sufijo anti-cache
	safe := filepath.Base(filename)
	safe = strings.ReplaceAll(safe, " ", "_")
	ext := filepath.Ext(safe)
	base := strings.TrimSuffix(safe, ext)
	safe = fmt.Sprintf("%s_%d%s", base, time.Now().UnixMilli(), ext)
	destPath := filepath.Join(destDir, safe)

	f, err := os.Create(destPath)
	if err != nil {
		return "", fmt.Errorf("crear archivo: %w", err)
	}
	defer f.Close()

	if _, err := io.Copy(f, io.LimitReader(reader, maxUploadSize)); err != nil {
		return "", fmt.Errorf("escribir archivo: %w", err)
	}

	return "files/" + filepath.Join(basePath, safe), nil
}

func (s *FileService) Delete(ctx context.Context, path string) error {
	stripped := strings.TrimPrefix(path, "files/")
	fullPath := filepath.Join(s.cfg.FileUploadPath, filepath.Clean(stripped))
	if !strings.HasPrefix(fullPath, filepath.Clean(s.cfg.FileUploadPath)+string(filepath.Separator)) {
		return fmt.Errorf("path traversal detectado: %s", path)
	}
	return os.Remove(fullPath)
}
