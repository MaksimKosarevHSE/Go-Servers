package user

import (
	domainuser "github.com/MaksimKosarevHSE/go-simple-servers/internal/domain/user"
	"github.com/google/uuid"
)

func (s *Service) GetUser(id uuid.UUID) (domainuser.User, error) {
	return s.userRepository.GetUser(id)
}

func (s *Service) ListUsers() ([]domainuser.User, error) {
	return s.userRepository.ListUsers()
}
