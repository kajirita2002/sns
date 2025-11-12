package uid

import (
	"errors"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestGenerateDecodeBase58ShortID(t *testing.T) {
	t.Parallel()

	now := time.Now().UnixNano()
	src := MustGenBase58ShortID()
	dst := DecodeBase58ShortID(src)
	t.Log(src, dst)
	id := dst["id"]
	msb := dst["msb"]
	time := dst["time"]
	sequence := dst["sequence"]
	machineID := dst["machine-id"]
	// id should be greater than 0
	assert.Positive(t, id)
	// msb should be 0
	assert.Equal(t, uint64(0), msb)
	// time
	assert.GreaterOrEqual(t, time, uint64(now/1e7-baseTime*1e2))
	// sequence should be 0
	assert.Equal(t, uint64(0), sequence)
	// machine id should be local 3rd, 4th octet
	localIP, err := func() (net.IP, error) {
		addrs, err := net.InterfaceAddrs()
		if err != nil {
			return nil, err
		}
		for _, addr := range addrs {
			ipnet, ok := addr.(*net.IPNet)
			if ok && !ipnet.IP.IsLoopback() && ipnet.IP.To4() != nil {
				return ipnet.IP.To4(), nil
			}
		}
		return nil, errors.New("utils: local ip is not found")
	}()

	if err != nil {
		t.Fatal(err)
	}
	if len(localIP) != 4 {
		t.Fatal("failed to get local IP")
	}
	var mID uint64
	mID = uint64(localIP[2]) << 8
	mID |= uint64(localIP[3])
	assert.Equal(t, mID, machineID)
}

func TestMustGenBase58ShortIDLoop(t *testing.T) {
	t.Parallel()

	const loop = 10000
	ids := make(map[string]struct{}, loop)

	for range loop {
		id := MustGenBase58ShortID()
		if _, ok := ids[id]; ok {
			t.Fatal("conflict")
		}
		ids[id] = struct{}{}
	}
}

func TestNewSnowflakePanic(t *testing.T) {
	t.Parallel()

	previousS := s
	defer func() {
		s = previousS
	}()

	assert.Panics(t, func() {
		s = newSonyflake(time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC))
		MustGenBase58ShortID()
	})
}

func TestDecodeBase58ShortIDNil(t *testing.T) {
	t.Parallel()

	assert.Nil(t, DecodeBase58ShortID(""))
}
