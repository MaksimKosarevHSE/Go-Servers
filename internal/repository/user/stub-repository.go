package user

import (
	"sync"

	domainuser "github.com/MaksimKosarevHSE/go-simple-servers/internal/domain/user"
	"github.com/google/uuid"
)

type StubRepository struct {
	data map[uuid.UUID]*domainuser.User
	mu   *sync.RWMutex
}

func NewStubRepository() *StubRepository {
	repo := &StubRepository{
		data: make(map[uuid.UUID]*domainuser.User),
		mu:   &sync.RWMutex{},
	}

	user1, _ := domainuser.NewUser("Maksim")
	user2, _ := domainuser.NewUser("Vlad")

	user1.ID = uuid.MustParse("00000000-0000-0000-0000-000000000000")
	user2.ID = uuid.MustParse("ffffffff-ffff-ffff-ffff-ffffffffffff")

	repo.data[user1.ID] = user1
	repo.data[user2.ID] = user2
	return repo
}
