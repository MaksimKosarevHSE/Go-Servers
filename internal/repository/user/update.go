package user

import (
	"fmt"

	domainuser "github.com/MaksimKosarevHSE/go-simple-servers/internal/domain/user"
)

func (r *StubRepository) UpdateUser(updated domainuser.User) (domainuser.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	persistentUser, ok := r.data[updated.ID]
	if !ok {
		return domainuser.User{}, fmt.Errorf("%w: user with id %s is not found", domainuser.ErrUserNotFound, updated.ID)
	}

	persistentUser.Name = updated.Name
	persistentUser.ProfileVersion++

	return *persistentUser, nil
}
