package service

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
)

func StoreAvatar(src io.Reader, username string, dir string, ext string, logger slog.Logger) (string, error) {
	logger.Debug("storing avatar",
		slog.String("username", username),
		slog.String("dir", dir),
		slog.String("ext", ext),
	)
	path := filepath.Join(dir, username+ext)

	create, err := os.Create(path)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer create.Close()

	_, err = io.Copy(create, src)
	if err != nil {
		return "", fmt.Errorf("failed to write to file: %w", err)
	}

	return path, nil
}
