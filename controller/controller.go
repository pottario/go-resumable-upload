package controller

import (
	"net/http"

	"github.com/adhikag24/go-resumable-upload/storage"
)

func New(store storage.Storage) *Controller {
	return &Controller{
		store: store,
	}
}

type Controller struct {
	store storage.Storage
}

func (c *Controller) CreateUpload() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

	}
}
