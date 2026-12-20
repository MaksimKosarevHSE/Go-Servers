package user

import (
	domainuser "github.com/MaksimKosarevHSE/go-simple-servers/internal/domain/user"
	serviceuser "github.com/MaksimKosarevHSE/go-simple-servers/internal/service/user"
	"github.com/google/uuid"
)

type UserService interface {
	GetUser(id uuid.UUID) (domainuser.User, error)
	ListUsers() ([]domainuser.User, error)
	CreateUser(name string) (domainuser.User, error)
	UpdateUser(input serviceuser.UpdateInput) (domainuser.User, error)
}
