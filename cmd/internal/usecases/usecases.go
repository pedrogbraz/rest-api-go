package usecases

import (
	"errors"
	"log/slog"

	"github.com/google/uuid"
	"github.com/pedrogbraz/rest-api-go/cmd/internal/models"
	"github.com/pedrogbraz/rest-api-go/cmd/internal/repositories"
)

type UseCases struct {
	repos repositories.Repositories
}

func New(repos *repositories.Repositories) *UseCases {
	return &UseCases{repos: *repos}
}

func (u UseCases) GetAll() []models.User {
	users := u.repos.User.GetAll()

	return users
}

func (u UseCases) Add(newUser models.CreateUserRequest) (uuid.UUID, error) {
	repoReq := models.User{
		ID:    uuid.New(),
		Name:  newUser.Name,
		Email: newUser.Email,
	}

	exists := u.repos.User.EmailExists(newUser.Email)
	if exists {
		slog.Error("This user already exists", "email", newUser.Email)

		return uuid.Nil, errors.New("Email already exists")
	}

	u.repos.User.Add(repoReq)
	return repoReq.ID, nil
}
