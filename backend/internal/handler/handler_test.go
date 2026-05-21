package handler_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/wilsonchaves/pack-calculator/internal/handler"
	"github.com/wilsonchaves/pack-calculator/internal/testutils/mocks"
)

func TestGetPacks(t *testing.T) {
	repo := &mocks.MockPackRepository{Sizes: []int{250, 500, 1000}}
	h := handler.NewHandler(repo)

	req := httptest.NewRequest(http.MethodGet, "/api/packs", nil)
	w := httptest.NewRecorder()
	h.GetPacks(w, req)

	var body struct {
		PackSizes []int `json:"pack_sizes"`
	}
	json.NewDecoder(w.Body).Decode(&body)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, []int{250, 500, 1000}, body.PackSizes)
}

func TestGetPacks_RedisError(t *testing.T) {
	repo := &mocks.MockPackRepository{Err: errors.New("redis down")}
	h := handler.NewHandler(repo)

	req := httptest.NewRequest(http.MethodGet, "/api/packs", nil)
	w := httptest.NewRecorder()
	h.GetPacks(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestUpdatePacks(t *testing.T) {
	tests := []struct {
		name       string
		body       any
		repoErr    error
		wantStatus int
	}{
		{
			name:       "valid pack sizes",
			body:       map[string][]int{"pack_sizes": {100, 200, 300}},
			wantStatus: http.StatusOK,
		},
		{
			name:       "empty pack sizes",
			body:       map[string][]int{"pack_sizes": {}},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "negative pack size",
			body:       map[string][]int{"pack_sizes": {100, -1}},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid json",
			body:       "not-json",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "redis error",
			body:       map[string][]int{"pack_sizes": {100, 200}},
			repoErr:    errors.New("redis down"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &mocks.MockPackRepository{Sizes: []int{250}, Err: tc.repoErr}
			h := handler.NewHandler(repo)

			b, _ := json.Marshal(tc.body)
			req := httptest.NewRequest(http.MethodPut, "/api/packs", bytes.NewReader(b))
			w := httptest.NewRecorder()
			h.UpdatePacks(w, req)

			assert.Equal(t, tc.wantStatus, w.Code)
		})
	}
}

func TestCalculatePacks(t *testing.T) {
	tests := []struct {
		name        string
		order       int
		sizes       []int
		repoErr     error
		wantStatus  int
		wantItems   int
		invalidBody bool
	}{
		{
			name:       "valid order",
			order:      501,
			sizes:      []int{250, 500, 1000, 2000, 5000},
			wantStatus: http.StatusOK,
			wantItems:  750,
		},
		{
			name:       "zero order",
			order:      0,
			sizes:      []int{250},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "negative order",
			order:      -1,
			sizes:      []int{250},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:        "invalid json",
			sizes:       []int{250},
			invalidBody: true,
			wantStatus:  http.StatusBadRequest,
		},
		{
			name:       "redis error on get sizes",
			order:      501,
			sizes:      []int{250},
			repoErr:    errors.New("redis down"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &mocks.MockPackRepository{Sizes: tc.sizes, Err: tc.repoErr}
			h := handler.NewHandler(repo)

			var reqBody []byte
			if tc.invalidBody {
				reqBody = []byte("{invalid}")
			} else {
				reqBody, _ = json.Marshal(map[string]int{"order": tc.order})
			}

			req := httptest.NewRequest(http.MethodPost, "/api/calculate", bytes.NewReader(reqBody))
			w := httptest.NewRecorder()
			h.CalculatePacks(w, req)

			assert.Equal(t, tc.wantStatus, w.Code)

			if tc.wantItems > 0 {
				var result struct {
					TotalItems int `json:"total_items"`
				}
				json.NewDecoder(w.Body).Decode(&result)
				assert.Equal(t, tc.wantItems, result.TotalItems)
			}
		})
	}
}
