package file

import (
	"context"
	"io"
)

type Uploader interface {
	Upload(ctx context.Context, request io.Reader) error
}
