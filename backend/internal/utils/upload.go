package utils

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"

	"github.com/disintegration/imaging"
	"github.com/gabriel-vasile/mimetype"
	"github.com/google/uuid"
)

var ErrFileTooLarge = errors.New("file too large")

var allowedMimeTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
	"image/gif":  ".gif", // если не нужна анимация — imaging возьмёт первый кадр
}

func UploadFile(header *multipart.FileHeader, uploadDir string, maxLoad int64) (string, error) {
	if header.Size > maxLoad {
		return "", fmt.Errorf("%w: %d > %d", ErrFileTooLarge, header.Size, maxLoad)
	}

	src, err := header.Open()
	if err != nil {
		return "", fmt.Errorf("open file: %w", err)
	}
	defer src.Close()

	// читаем maxLoad+1, чтобы поймать «файл больше заявленного»
	data, err := io.ReadAll(io.LimitReader(src, maxLoad+1))
	if err != nil {
		return "", fmt.Errorf("read file: %w", err)
	}
	if int64(len(data)) > maxLoad {
		return "", fmt.Errorf("%w: real size > %d", ErrFileTooLarge, maxLoad)
	}

	mtype := mimetype.Detect(data)
	ext, ok := allowedMimeTypes[mtype.String()]
	if !ok {
		return "", fmt.Errorf("unsupported file type: %s", mtype.String())
	}

	// проверка пикселей ДО полного decode (decompression bomb)
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("not an image: %w", err)
	}
	if cfg.Width*cfg.Height > 40_000_000 {
		return "", fmt.Errorf("image too large: %dx%d", cfg.Width, cfg.Height)
	}
	if _, err := imaging.Decode(bytes.NewReader(data)); err != nil {
		return "", fmt.Errorf("corrupted image: %w", err)
	}

	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		return "", fmt.Errorf("mkdir: %w", err)
	}

	newFileName := uuid.NewString() + ext
	fullPath := filepath.Join(uploadDir, newFileName)

	// атомарная запись
	tmp, err := os.CreateTemp(uploadDir, ".tmp-*")
	if err != nil {
		return "", fmt.Errorf("create temp: %w", err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return "", fmt.Errorf("write temp: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return "", fmt.Errorf("close temp: %w", err)
	}
	if err := os.Rename(tmp.Name(), fullPath); err != nil {
		return "", fmt.Errorf("rename: %w", err)
	}

	return newFileName, nil
}
