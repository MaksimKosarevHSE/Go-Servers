package user

import (
	domainuser "github.com/MaksimKosarevHSE/go-simple-servers/internal/domain/user"
	"github.com/google/uuid"
)

type UpdateInput struct {
	ID   uuid.UUID
	Name string
}

func (s *Service) UpdateUser(input UpdateInput) (domainuser.User, error) {
	name, err := domainuser.NormalizeName(input.Name)
	if err != nil {
		return domainuser.User{}, err
	}
	return s.userRepository.UpdateUser(domainuser.User{
		ID:   input.ID,
		Name: name,
	})
}
