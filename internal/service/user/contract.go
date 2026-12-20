package user

import (
	domainuser "github.com/MaksimKosarevHSE/go-simple-servers/internal/domain/user"
	"github.com/google/uuid"
)

type UserRepository interface {
	GetUser(id uuid.UUID) (domainuser.User, error)
	ListUsers() ([]domainuser.User, error)
	CreateUser(user domainuser.User) error
	UpdateUser(user domainuser.User) (domainuser.User, error)
}
