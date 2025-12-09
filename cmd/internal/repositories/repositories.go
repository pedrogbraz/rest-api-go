package repositories

import (
	"github.com/pedrogbraz/rest-api-go/cmd/internal/models"
	"github.com/pedrogbraz/rest-api-go/cmd/internal/repositories/users"
)

type Repositories struct {
	User interface {
		GetAll() []models.User
		Add(newUser models.User)
		EmailExists(email string) bool
	}
}

func New() *Repositories {
	return &Repositories{
		User: users.New(),
	}
}
