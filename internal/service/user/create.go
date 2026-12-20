package user

import domainuser "github.com/MaksimKosarevHSE/go-simple-servers/internal/domain/user"

func (s *Service) CreateUser(name string) (domainuser.User, error) {
	user, err := domainuser.NewUser(name)
	if err != nil {
		return domainuser.User{}, err
	}
	if err := s.userRepository.CreateUser(*user); err != nil {
		return domainuser.User{}, err
	}
	return *user, nil
}
