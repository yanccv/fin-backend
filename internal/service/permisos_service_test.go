package service

import (
	"testing"

	"github.com/fin-ai/api/internal/repository"
	"github.com/stretchr/testify/assert"
)

func TestCombineProfilePermissions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		items    []repository.UperfilePermission
		expected map[int]map[string]bool
	}{
		{
			name: "mismo menu combina con OR",
			items: []repository.UperfilePermission{
				{ID: 1, IDPerfil: 1, IDMenu: 10, Permisos: `[{"add":false,"edit":true,"delete":false,"visibility":true}]`},
				{ID: 2, IDPerfil: 2, IDMenu: 10, Permisos: `[{"add":true,"edit":false,"delete":false,"visibility":false}]`},
			},
			expected: map[int]map[string]bool{
				10: {"add": true, "edit": true, "delete": false, "visibility": true},
			},
		},
		{
			name: "menus distintos no se mezclan",
			items: []repository.UperfilePermission{
				{ID: 1, IDPerfil: 1, IDMenu: 10, Permisos: `[{"add":true}]`},
				{ID: 2, IDPerfil: 1, IDMenu: 11, Permisos: `[{"visibility":true}]`},
			},
			expected: map[int]map[string]bool{
				10: {"add": true},
				11: {"visibility": true},
			},
		},
		{
			name:     "sin uperfiles",
			items:    []repository.UperfilePermission{},
			expected: map[int]map[string]bool{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, combineProfilePermissions(tt.items))
		})
	}
}

func TestDecodePermissions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		raw      string
		expected map[string]bool
	}{
		{
			name:     "array de objetos",
			raw:      `[{"add":true,"verified":false,"visibility":true}]`,
			expected: map[string]bool{"add": true, "verified": false, "visibility": true},
		},
		{
			name:     "objeto suelto",
			raw:      `{"add":true,"edit":true}`,
			expected: map[string]bool{"add": true, "edit": true},
		},
		{
			name:     "varios objetos se unen con OR",
			raw:      `[{"add":false},{"add":true,"delete":true}]`,
			expected: map[string]bool{"add": true, "delete": true},
		},
		{
			name:     "json invalido",
			raw:      `no-es-json`,
			expected: map[string]bool{},
		},
		{
			name:     "vacio",
			raw:      ``,
			expected: map[string]bool{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, decodePermissions(tt.raw))
		})
	}
}
