package jwt

import "github.com/google/uuid"

type User struct {
	ID               string         `json:"id"`
	Email            string         `json:"email"`
	CompanyID        string         `json:"company_id"`
	Permissions      map[string]any `json:"permissions,omitempty"`
	ModuleAccess     map[string]any `json:"module_access,omitempty"`
	PermissionSource string         `json:"permission_source,omitempty"`
	SourceRoleID     string         `json:"source_role_id,omitempty"`
}

// Permission represents a user permission
type Permission struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	DisplayName string    `json:"display_name"`
}

// Role represents user role with permissions
type Role struct {
	ID          uuid.UUID    `json:"id"`
	Name        string       `json:"name"`
	DisplayName string       `json:"display_name"`
	Permissions []Permission `json:"permissions"`
}

// Department represents department entity
type Department struct {
	ID   uuid.UUID `json:"id"`
	Code string    `json:"code"`
	Name string    `json:"name"`
}
