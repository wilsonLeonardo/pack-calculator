package redis_test

import (
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/stretchr/testify/assert"
	redisclient "github.com/wilsonchaves/pack-calculator/internal/redis"
)

func TestNewClient_Success(t *testing.T) {
	mr := miniredis.RunT(t)

	client, err := redisclient.NewClient(redisclient.Config{Addr: mr.Addr(), DialTimeout: 5 * time.Second})

	assert.NoError(t, err)
	assert.NotNil(t, client)
	client.Close()
}

func TestNewClient_Failure(t *testing.T) {
	_, err := redisclient.NewClient(redisclient.Config{Addr: "localhost:1"})

	assert.Error(t, err)
}
