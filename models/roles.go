package models

var PathRoles = "/roles"

// RoleBody is the request/response body for Harbor roles.
type RoleBody struct {
	ID          int                  `json:"id,omitempty"`
	Name        string               `json:"name,omitempty"`
	Description string               `json:"description,omitempty"`
	Permissions []RolePermissionBody `json:"permissions,omitempty"`
}

type RolePermissionBody struct {
	Kind      string           `json:"kind,omitempty"`
	Namespace string           `json:"namespace,omitempty"`
	Access    []RoleAccessBody `json:"access,omitempty"`
}

type RoleAccessBody struct {
	Resource string `json:"resource,omitempty"`
	Action   string `json:"action,omitempty"`
	Effect   string `json:"effect,omitempty"`
}
