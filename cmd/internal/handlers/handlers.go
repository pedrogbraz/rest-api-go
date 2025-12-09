package handlers

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/pedrogbraz/rest-api-go/cmd/internal/usecases"
)

type Handlers struct {
	useCases usecases.UseCases
}

func New(useCases *usecases.UseCases) *Handlers {
	return &Handlers{useCases: *useCases}
}

func (h Handlers) Listen(port int) error {
	h.createUserEndpoint()

	slog.Info("Listening on", "port", port)

	return http.ListenAndServe(
		fmt.Sprintf(":%v", port),
		nil,
	)
}
