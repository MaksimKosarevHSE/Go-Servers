package user

import (
	"fmt"
	"strings"

	"github.com/google/uuid"
)

type User struct {
	ID             uuid.UUID
	Name           string
	ProfileVersion int64
}

func NewUser(
	name string,
) (*User, error) {
	name, err := NormalizeName(name)
	if err != nil {
		return nil, err
	}
	return &User{
		ID:             uuid.New(),
		Name:           name,
		ProfileVersion: 1,
	}, nil
}

func NormalizeName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", fmt.Errorf("%w: name must have at least 1 symbol", ErrInvalidUser)
	}
	return name, nil
}
