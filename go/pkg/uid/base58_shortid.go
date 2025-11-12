package uid

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"time"

	"github.com/sony/sonyflake"

	"github.com/kajirita2002/sns/go/pkg/base58"
)

const baseTime = 1427814000 // 2015-04-01 00:00:00(JST)

var s *sonyflake.Sonyflake //nolint:gochecknoglobals

func init() { //nolint:gochecknoinits
	s = newSonyflake(time.Unix(baseTime, 0))
}

func newSonyflake(startTime time.Time) *sonyflake.Sonyflake {
	s := sonyflake.NewSonyflake(sonyflake.Settings{
		StartTime: startTime,
	})
	return s
}

// MustGenBase58ShortID returns shortID.
// After the shortid time overflows, Generate causes panic.
func MustGenBase58ShortID() string {
	if s == nil {
		panic("uid: failed to init sonyflake")
	}
	id, err := s.NextID()
	// sonyflake time overflows
	if err != nil {
		panic(fmt.Errorf("uid: failed to generate shortID: %w", err))
	}

	idbin := make([]byte, 10) //nolint:mnd
	binary.PutUvarint(idbin, id)
	return base58.Encode(idbin)
}

// DecodeBase58ShortID returns a set of shortID parts.
func DecodeBase58ShortID(id string) map[string]uint64 {
	idbin := base58.Decode(id)
	idUint64, err := binary.ReadUvarint(bytes.NewReader(idbin))
	if err != nil {
		return nil
	}
	return sonyflake.Decompose(idUint64)
}
