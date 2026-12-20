package user

import (
	"bytes"
	"fmt"
	"slices"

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

func (r *StubRepository) ListUsers() ([]domainuser.User, error) {
	r.mu.RLock()
	users := make([]domainuser.User, 0, len(r.data))
	for _, user := range r.data {
		users = append(users, *user)
	}
	r.mu.RUnlock()

	slices.SortFunc(users, func(a, b domainuser.User) int {
		return bytes.Compare(a.ID[:], b.ID[:])
	})
	return users, nil
}
