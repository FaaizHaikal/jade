package download

import (
	"context"
	"jade/internal/jade/dao"
	"net/http"
)

type TransferRequest struct {
	Record        *dao.Download
	ProbeResponse *http.Response
	OnProgress    func(int64)
}

type TransferStrategy interface {
	Execute(ctx context.Context, req TransferRequest) error
}
