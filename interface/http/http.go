package http

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"io"
	"log/slog"
	"net/http"

	"github.com/adhikag24/go-resumable-upload/file"
)

type UploaderHttp interface {
	BinaryUpload() http.HandlerFunc
	FormUpload() http.HandlerFunc
}

func NewUploader(uploader file.Uploader) UploaderHttp {
	return &uploaderHttp{
		uploader: uploader,
	}
}

type uploaderHttp struct {
	uploader file.Uploader
}

func (u *uploaderHttp) BinaryUpload() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 10<<20) // 10MB
		defer r.Body.Close()

		checksum := r.Header.Get("X-Checksum")
		hash := md5.New()

		tee := io.TeeReader(r.Body, hash)

		ctx := context.Background()

		if err := u.uploader.Upload(ctx, tee); err != nil {
			slog.Error("failed uploading the data", slog.String("error", err.Error()))
			w.WriteHeader(http.StatusInternalServerError)
		}

		hashVal := hex.EncodeToString(hash.Sum(nil))

		if hashVal != checksum {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		w.WriteHeader(200)
	}
}

func (u *uploaderHttp) FormUpload() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(5 << 20); err != nil {
			slog.Error("failed to parse the form", slog.String("error", err.Error()))
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		defer r.MultipartForm.RemoveAll()
		ctx := context.Background()

		file, _, err := r.FormFile("file")
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		defer file.Close()

		// Multipart file also implements io.Reader.
		if err := u.uploader.Upload(ctx, file); err != nil {
			slog.Error("failed uploading the data", slog.String("error", err.Error()))
			w.WriteHeader(500)
		}

		w.WriteHeader(200)
	}
}
