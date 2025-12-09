package main

import (
	"github.com/pedrogbraz/rest-api-go/cmd/internal/handlers"
	"github.com/pedrogbraz/rest-api-go/cmd/internal/repositories"
	"github.com/pedrogbraz/rest-api-go/cmd/internal/usecases"
)

// Cadastrar e listar usuários
// Handler <- usecases <- repositories
func main() {
	repos := repositories.New()
	useCases := usecases.New(repos)
	h := handlers.New(useCases)

	h.Listen(8080)
}
