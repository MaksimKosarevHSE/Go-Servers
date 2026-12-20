package user

import (
	"fmt"

	domainuser "github.com/MaksimKosarevHSE/go-simple-servers/internal/domain/user"
	"github.com/google/uuid"
)

func (r *StubRepository) GetUser(id uuid.UUID) (domainuser.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	persistentUser, ok := r.data[id]
	if !ok {
		return domainuser.User{}, fmt.Errorf("%w: user with id %s is not found", domainuser.ErrUserNotFound, id)
	}

	return *persistentUser, nil
}
