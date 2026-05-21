package mocks

import "context"

// MockPackRepository is a reusable mock for repository.PackRepository.
type MockPackRepository struct {
	Sizes []int
	Err   error
}

func (m *MockPackRepository) GetPackSizes(_ context.Context) ([]int, error) {
	return m.Sizes, m.Err
}

func (m *MockPackRepository) SetPackSizes(_ context.Context, sizes []int) error {
	if m.Err != nil {
		return m.Err
	}
	m.Sizes = sizes
	return nil
}
