package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRespondJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		status     int
		data       interface{}
		wantStatus int
		wantBody   string
	}{
		{
			name:       "successful response",
			status:     http.StatusOK,
			data:       APIResponse{Success: true, Data: "ok"},
			wantStatus: http.StatusOK,
			wantBody:   `{"success":true,"data":"ok"}`,
		},
		{
			name:       "error response",
			status:     http.StatusBadRequest,
			data:       APIResponse{Success: false, Message: "bad request"},
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"success":false,"message":"bad request"}`,
		},
		{
			name:       "not found",
			status:     http.StatusNotFound,
			data:       APIResponse{Success: false, Message: "not found"},
			wantStatus: http.StatusNotFound,
			wantBody:   `{"success":false,"message":"not found"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			respondJSON(w, tt.status, tt.data)

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.JSONEq(t, tt.wantBody, w.Body.String())
		})
	}
}

func TestRespondError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		status     int
		message    string
		wantStatus int
	}{
		{name: "bad request", status: http.StatusBadRequest, message: "bad request", wantStatus: http.StatusBadRequest},
		{name: "unauthorized", status: http.StatusUnauthorized, message: "unauthorized", wantStatus: http.StatusUnauthorized},
		{name: "not found", status: http.StatusNotFound, message: "not found", wantStatus: http.StatusNotFound},
		{name: "server error", status: http.StatusInternalServerError, message: "internal error", wantStatus: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			respondError(w, tt.status, tt.message)

			var resp APIResponse
			json.NewDecoder(w.Body).Decode(&resp)
			assert.Equal(t, tt.wantStatus, w.Code)
			assert.False(t, resp.Success)
			assert.Equal(t, tt.message, resp.Message)
		})
	}
}

func TestRespondSuccess(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		data     interface{}
		wantJSON string
	}{
		{
			name:     "string data",
			data:     "hello",
			wantJSON: `{"success":true,"data":"hello"}`,
		},
		{
			name:     "map data",
			data:     map[string]interface{}{"key": "value"},
			wantJSON: `{"success":true,"data":{"key":"value"}}`,
		},
		{
			name:     "nil data",
			data:     nil,
			wantJSON: `{"success":true}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			respondSuccess(w, tt.data)

			assert.Equal(t, http.StatusOK, w.Code)
			assert.JSONEq(t, tt.wantJSON, w.Body.String())
		})
	}
}

func TestDecodeJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		body    string
		want    map[string]string
		wantErr bool
	}{
		{
			name:    "valid json",
			body:    `{"name":"test"}`,
			want:    map[string]string{"name": "test"},
			wantErr: false,
		},
		{
			name:    "invalid json",
			body:    `{invalid}`,
			wantErr: true,
		},
		{
			name:    "empty body",
			body:    ``,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			var result map[string]string
			err := decodeJSON(r, &result)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, result)
			}
		})
	}
}
