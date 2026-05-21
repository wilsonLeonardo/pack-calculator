package repository_test

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/wilsonchaves/pack-calculator/internal/repository"
)

func newTestRepo(t *testing.T, defaults []int) repository.PackRepository {
	t.Helper()
	mr := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	return repository.NewRedisPackRepository(client, defaults)
}

func TestGetPackSizes_ReturnsDefaults_WhenKeyNotSet(t *testing.T) {
	defaults := []int{250, 500, 1000}
	repo := newTestRepo(t, defaults)

	sizes, err := repo.GetPackSizes(context.Background())

	assert.NoError(t, err)
	assert.Equal(t, defaults, sizes)
}

func TestSetAndGetPackSizes(t *testing.T) {
	repo := newTestRepo(t, []int{250})
	ctx := context.Background()

	newSizes := []int{23, 31, 53}
	err := repo.SetPackSizes(ctx, newSizes)
	assert.NoError(t, err)

	got, err := repo.GetPackSizes(ctx)
	assert.NoError(t, err)
	assert.Equal(t, newSizes, got)
}

func TestGetPackSizes_PersistsAcrossCalls(t *testing.T) {
	repo := newTestRepo(t, []int{250})
	ctx := context.Background()

	repo.SetPackSizes(ctx, []int{100, 200})

	first, _ := repo.GetPackSizes(ctx)
	second, _ := repo.GetPackSizes(ctx)

	assert.Equal(t, first, second)
}
