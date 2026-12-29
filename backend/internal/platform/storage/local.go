package storage

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
)

type FileStorage interface {
	SaveImage(file multipart.File, header *multipart.FileHeader) (string, error)
}

type LocalStorage struct {
	uploadDir string
}

func NewLocalStorage(uploadDir string) (*LocalStorage, error) {
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return nil, err
	}
	return &LocalStorage{uploadDir: uploadDir}, nil
}

func (s *LocalStorage) SaveImage(file multipart.File, header *multipart.FileHeader) (string, error) {
	const maxFileSize = 2 * 1024 * 1024 // 2 MB

	if header.Size > maxFileSize {
		return "", errors.New("el archivo excede el tamaño máximo permitido de 2 MB")
	}

	buf := make([]byte, 512)
	n, err := file.Read(buf)
	if err != nil && !errors.Is(err, io.EOF) {
		return "", errors.New("error leyendo el archivo")
	}

	contentType := http.DetectContentType(buf[:n])

	allowedTypes := map[string]string{
		"image/jpeg": ".jpg",
		"image/png":  ".png",
		"image/webp": ".webp",
	}

	ext, allowed := allowedTypes[contentType]
	if !allowed {
		return "", errors.New("formato de archivo inválido. Solo se permiten imágenes PNG, JPEG o WEBP")
	}

	if _, err := file.Seek(0, 0); err != nil {
		return "", errors.New("error procesando archivo")
	}

	randomBytes := make([]byte, 16)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", errors.New("error generando nombre de archivo")
	}
	filename := hex.EncodeToString(randomBytes) + ext
	fullPath := filepath.Join(s.uploadDir, filename)

	dst, err := os.Create(fullPath)
	if err != nil {
		return "", errors.New("error guardando el archivo en disco")
	}

	if _, err := io.Copy(dst, file); err != nil {
		_ = dst.Close()
		return "", errors.New("error escribiendo el archivo")
	}

	if err := dst.Close(); err != nil {
		return "", errors.New("error cerrando el archivo")
	}

	return "/uploads/" + filename, nil
}
