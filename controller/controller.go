package controller

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/adhikag24/go-resumable-upload/file"
	"github.com/adhikag24/go-resumable-upload/storage"
	"github.com/gorilla/mux"
)

const (
	TusResumableHeader         = "Tus-Resumable"
	TusExtensionHeader         = "Tus-Extension"
	TusVersionHeader           = "Tus-Version"
	TusMaxSizeHeader           = "Tus-Max-Size"
	TusChecksumAlgorithmHeader = "Tus-Checksum-Algorithm"

	TusVersion              = "1.0.0"
	UploadOffsetHeader      = "Upload-Offset"
	UploadLengthHeader      = "Upload-Length"
	UploadMetadataHeader    = "Upload-Metadata"
	UploadDeferLengthHeader = "Upload-Defer-Length"
	UploadExpiresHeader     = "Upload-Expires"
	UploadChecksumHeader    = "Upload-Checksum"
	ContentTypeHeader       = "Content-Type"

	UploadMaxDuration = 10 * time.Minute
)

var (
	defaultMaxSize = 100 * 1024 * 1024 // 100MB
)

func New(store storage.Storage) *Controller {
	return &Controller{
		store: store,
	}
}

type Controller struct {
	store storage.Storage
}

func (c *Controller) ResumeUpload() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		fileID := vars["file_id"]

		contentType := r.Header.Get(ContentTypeHeader)
		if contentType != "application/offset+octet-stream" {
			writeError(w, http.StatusUnsupportedMediaType, errors.New("invalid Content-Type header: expected application/offset+octet-stream"))
			return
		}

		fm, ok, err := c.store.Find(fileID)
		if !ok {
			writeError(w, http.StatusNotFound, errors.New("file not found"))
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}

		uploadOffset := r.Header.Get(UploadOffsetHeader)
		offset, err := strconv.ParseUint(uploadOffset, 10, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, errors.New("invalid Upload-Offset header: not a number"))
			return
		}

		if offset != fm.UploadedSize {
			writeError(w, http.StatusConflict, errors.New("Upload-Offset header does not match the current offset"))
			return
		}

		f, err := os.OpenFile(fm.Path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			writeError(w, http.StatusBadRequest, errors.New("error opening the file"))
			return
		}

		defer f.Close()

		n, err := io.Copy(f, r.Body)
		if err != nil {
			fm.UploadedSize += uint64(n)
			c.store.Save(fm.ID, fm)

			writeError(w, http.StatusInternalServerError, fmt.Errorf("error writing the file: %w", err))
			return
		}

		fm.UploadedSize += uint64(n)
		c.store.Save(fm.ID, fm)
		w.Header().Add(UploadOffsetHeader, fmt.Sprint(fm.UploadedSize))
		w.WriteHeader(http.StatusNoContent)
	}
}

func (c *Controller) GetOffset() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		fileID := vars["file_id"]

		fm, ok, err := c.store.Find(fileID)
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}

		if !fm.IsDeferLength {
			w.Header().Add(UploadLengthHeader, fmt.Sprint(fm.TotalSize))
		}

		w.Header().Add(UploadOffsetHeader, fmt.Sprint(fm.UploadedSize))
		w.Header().Add("Cache-Control", "no-store")
		w.WriteHeader(http.StatusNoContent)
	}
}

func (c *Controller) CreateUpload() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fm := file.NewFile()

		uploadMetadata := r.Header.Get(UploadMetadataHeader)
		err := fm.ParseMetadata(uploadMetadata)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}

		totalLength := r.Header.Get(UploadLengthHeader)
		totalSize, err := strconv.ParseUint(totalLength, 10, 64)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("Invalid Upload-Length header"))
			return
		}

		fm.TotalSize = totalSize

		uploadDeferLength := r.Header.Get(UploadDeferLengthHeader)
		if uploadDeferLength != "" && uploadDeferLength != "1" {
			writeError(w, http.StatusBadRequest, errors.New("invalid Upload-Defer-Length header"))
			return
		}

		isDeferLength := uploadDeferLength == "1"
		if !isDeferLength {
			totalLength := r.Header.Get(UploadLengthHeader)
			totalSize, err := strconv.ParseUint(totalLength, 10, 64)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte("Invalid Upload-Length header"))
			}
			fm.IsDeferLength = false
			fm.TotalSize = totalSize
		}

		if fm.TotalSize > uint64(defaultMaxSize) {
			writeError(w, http.StatusRequestEntityTooLarge, errors.New("upload length exceeds the maximum size"))
			return
		}

		w.Header().Add("Location", fmt.Sprintf("http://127.0.0.1:8080/files/%s", fm.ID))
		w.WriteHeader(http.StatusCreated)
	}
}

type httpError struct {
	Message string `json:"message"`
}

func writeError(w http.ResponseWriter, code int, err error) {
	w.WriteHeader(code)

	b, _ := json.Marshal(httpError{Message: err.Error()})
	w.Header().Set("Content-Type", "application/json")
	w.Write(b)
}
