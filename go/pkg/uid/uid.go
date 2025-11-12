package uid

import (
	"database/sql/driver"
	"fmt"

	"github.com/google/uuid"
)

var Nil = UUID(uuid.Nil) //nolint:gochecknoglobals

type UUID uuid.UUID

func (id UUID) String() string {
	return uuid.UUID(id).String()
}

func Parse(s string) (UUID, error) {
	id, err := uuid.Parse(s)
	return UUID(id), err
}

func ParseBytes(b []byte) (UUID, error) {
	id, err := uuid.ParseBytes(b)
	return UUID(id), err
}

func Validate(s string) error {
	return uuid.Validate(s)
}

// Value implements database/sql.Valuer interface.
func (id UUID) Value() (driver.Value, error) {
	return uuid.UUID(id).String(), nil
}

// Scan implements dabatase/sql.Scanner interface.
func (id *UUID) Scan(src any) error {
	switch v := src.(type) {
	case string:
		u, err := uuid.Parse(v)
		if err != nil {
			return err
		}
		*id = UUID(u)
	case []byte:
		u, err := uuid.ParseBytes(v)
		if err != nil {
			return err
		}
		*id = UUID(u)
	default:
		return fmt.Errorf("cannot scan %T into uid.UUID", v)
	}
	return nil
}

// For the current codebase we also provide those package-level functions
// for generating UUIDs but we recommend to avoid using them.
// Therefore if you are writing new code please consider to use via your Generator.
var defaultGenerator = NewGenerator() //nolint:gochecknoglobals

func GenUUIDV4() (UUID, error) {
	return defaultGenerator.UUIDV4()
}

func GenUUIDV7() (UUID, error) {
	return defaultGenerator.UUIDV7()
}

func GenUUIDV5(space UUID, data []byte) UUID {
	return defaultGenerator.UUIDV5(space, data)
}

func MustGenUUIDV4() UUID {
	return defaultGenerator.MustUUIDV4()
}

func MustGenUUIDV7() UUID {
	return defaultGenerator.MustUUIDV7()
}

func ShortUUID() string {
	return defaultGenerator.ShortUUID()
}
