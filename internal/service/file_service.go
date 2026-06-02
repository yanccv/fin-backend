package service

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/fin-ai/api/internal/config"
)

type FileService struct {
	cfg *config.Config
}

func NewFileService(cfg *config.Config) *FileService {
	return &FileService{cfg: cfg}
}

func (s *FileService) SaveUpload(basePath, filename string, reader io.Reader) (string, error) {
	destDir := filepath.Join(s.cfg.FileUploadPath, basePath)
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return "", fmt.Errorf("crear directorio: %w", err)
	}

	// Sanitize nombre de archivo
	safe := strings.ReplaceAll(filename, " ", "_")
	safe = strings.ReplaceAll(safe, "..", "")
	destPath := filepath.Join(destDir, safe)

	f, err := os.Create(destPath)
	if err != nil {
		return "", fmt.Errorf("crear archivo: %w", err)
	}
	defer f.Close()

	if _, err := io.Copy(f, reader); err != nil {
		return "", fmt.Errorf("escribir archivo: %w", err)
	}

	return "files/" + filepath.Join(basePath, safe), nil
}

func (s *FileService) Delete(path string) error {
	stripped := strings.TrimPrefix(path, "files/")
	fullPath := filepath.Join(s.cfg.FileUploadPath, stripped)
	return os.Remove(fullPath)
}
