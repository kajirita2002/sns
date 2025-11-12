package uid

import (
	"github.com/google/uuid"
	"github.com/lithammer/shortuuid"
)

type Generator interface {
	UUIDV4() (UUID, error)
	UUIDV5(space UUID, data []byte) UUID
	UUIDV7() (UUID, error)

	MustUUIDV4() UUID
	MustUUIDV7() UUID

	// Generate a new UUIDv4, encoded with base57.
	ShortUUID() string
}

type generator struct{}

func NewGenerator() Generator {
	return &generator{}
}

func (g *generator) UUIDV4() (UUID, error) {
	id, err := uuid.NewRandom()
	return UUID(id), err
}

func (g *generator) UUIDV5(space UUID, data []byte) UUID {
	id := uuid.NewSHA1(uuid.UUID(space), data)
	return UUID(id)
}

func (g *generator) UUIDV7() (UUID, error) {
	id, err := uuid.NewV7()
	return UUID(id), err
}

func (g *generator) MustUUIDV4() UUID {
	id, err := g.UUIDV4()
	if err != nil {
		panic(err)
	}

	return id
}

func (g *generator) MustUUIDV7() UUID {
	id, err := g.UUIDV7()
	if err != nil {
		panic(err)
	}

	return id
}

func (g *generator) ShortUUID() string {
	return shortuuid.New()
}
