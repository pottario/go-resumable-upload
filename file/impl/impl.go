package impl

import (
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/adhikag24/go-resumable-upload/file"
	"github.com/google/uuid"
)

func NewFileUploader() file.Uploader {
	return &uploader{}
}

type uploader struct {
}

func (f *uploader) Upload(ctx context.Context, request io.Reader) error {
	tempFile, err := os.OpenFile(filepath.Join("/tmp", uuid.NewString()), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		slog.ErrorContext(ctx, "failed to open temporary file", slog.String("error", err.Error()))
		return err
	}

	defer tempFile.Close()
	defer os.Remove(tempFile.Name())

	// Use copy to improve memory footprint (write the file chunk by chunk).
	result, err := io.Copy(tempFile, request)
	if err != nil {
		slog.ErrorContext(ctx, "failed to write file", slog.String("error", err.Error()))
		return err
	}

	slog.InfoContext(ctx, "successfully upload file",
		slog.Int64("written_size", result),
		slog.String("stored_file", tempFile.Name()),
	)

	return nil
}
