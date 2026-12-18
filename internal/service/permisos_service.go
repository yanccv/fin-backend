package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/fin-ai/api/internal/repository"
)

// PermisosService resuelve los permisos efectivos de un usuario a partir de
// las definiciones de sus perfiles (uperfiles) y los persiste en musuarios.
type PermisosService struct {
	repos *repository.Repositories
}

func NewPermisosService(repos *repository.Repositories) *PermisosService {
	return &PermisosService{repos: repos}
}

// SynchronizeUser recalcula las filas de musuarios del usuario.
//
// profileIDs son los perfiles resultantes tras la operación; sus permisos se
// combinan con OR por menú. removedProfileIDs son los perfiles que se quitaron:
// sus filas se eliminan salvo que el menú siga viniendo de otro perfil activo.
// El resto de filas (permisos asignados manualmente) se conservan intactas.
func (s *PermisosService) SynchronizeUser(ctx context.Context, userID int, profileIDs, removedProfileIDs []int) error {
	desired, err := s.repos.Musuario.FindUperfilesByProfiles(ctx, profileIDs)
	if err != nil {
		return err
	}

	removed, err := s.repos.Musuario.FindUperfilesByProfiles(ctx, removedProfileIDs)
	if err != nil {
		return err
	}

	existing, err := s.repos.Musuario.ListByUser(ctx, userID)
	if err != nil {
		return err
	}

	previous := make(map[int]string, len(existing))
	for _, item := range existing {
		previous[item.IDUperfiles] = item.Permisos
	}

	combined := combineProfilePermissions(desired)
	entries := make([]repository.MusuarioPermissionEntry, 0, len(desired))
	for _, up := range desired {
		// Se conservan las claves propias del usuario (p. ej. "verified") y se
		// sobrescriben las que provienen de los perfiles con el resultado OR.
		permisos := decodePermissions(previous[up.ID])
		for action, enabled := range combined[up.IDMenu] {
			permisos[action] = enabled
		}

		raw, err := json.Marshal([]map[string]bool{permisos})
		if err != nil {
			return fmt.Errorf("serializar permisos del menú %d: %w", up.IDMenu, err)
		}
		entries = append(entries, repository.MusuarioPermissionEntry{
			IDUperfiles: up.ID,
			Permisos:    string(raw),
		})
	}

	deleteIDs := make([]int, 0, len(removed))
	for _, up := range removed {
		deleteIDs = append(deleteIDs, up.ID)
	}

	return s.repos.Musuario.ReplaceUserPermissions(ctx, userID, entries, deleteIDs)
}

// combineProfilePermissions uniona los permisos de todos los perfiles que
// otorgan el mismo menú: si cualquier perfil tiene una acción en true, queda true.
func combineProfilePermissions(items []repository.UperfilePermission) map[int]map[string]bool {
	result := make(map[int]map[string]bool)
	for _, item := range items {
		if result[item.IDMenu] == nil {
			result[item.IDMenu] = make(map[string]bool)
		}
		for action, enabled := range decodePermissions(item.Permisos) {
			result[item.IDMenu][action] = result[item.IDMenu][action] || enabled
		}
	}
	return result
}

// decodePermissions acepta tanto un array de objetos como un objeto suelto,
// formatos ambos presentes en la columna permisos (JSONB).
func decodePermissions(raw string) map[string]bool {
	result := make(map[string]bool)

	var items []map[string]bool
	if err := json.Unmarshal([]byte(raw), &items); err == nil {
		for _, item := range items {
			for action, enabled := range item {
				result[action] = result[action] || enabled
			}
		}
		return result
	}

	var item map[string]bool
	if err := json.Unmarshal([]byte(raw), &item); err == nil {
		return item
	}
	return result
}
