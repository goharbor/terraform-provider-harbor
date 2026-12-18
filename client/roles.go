package client

import (
	"fmt"

	"github.com/goharbor/terraform-provider-harbor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// RoleBody builds a role request body from Terraform resource data.
func RoleBody(d *schema.ResourceData) (models.RoleBody, error) {
	raw, ok := d.Get("permissions").([]interface{})
	if !ok {
		return models.RoleBody{}, fmt.Errorf("invalid permissions")
	}
	perms, err := rolePermissions(raw)
	if err != nil {
		return models.RoleBody{}, err
	}

	name, _ := d.Get("name").(string)
	description, _ := d.Get("description").(string)
	body := models.RoleBody{
		Name:        name,
		Description: description,
		Permissions: perms,
	}
	return body, nil
}

func rolePermissions(raw []interface{}) ([]models.RolePermissionBody, error) {
	perms := make([]models.RolePermissionBody, 0, len(raw))
	for _, p := range raw {
		pm, ok := p.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid permission entry")
		}
		kind, ok := pm["kind"].(string)
		if !ok {
			return nil, fmt.Errorf("invalid permission kind")
		}
		namespace, ok := pm["namespace"].(string)
		if !ok {
			return nil, fmt.Errorf("invalid permission namespace")
		}
		accessRaw, ok := pm["access"].([]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid permission access")
		}
		access, err := roleAccess(accessRaw)
		if err != nil {
			return nil, err
		}
		perms = append(perms, models.RolePermissionBody{
			Kind:      kind,
			Namespace: namespace,
			Access:    access,
		})
	}
	return perms, nil
}

func roleAccess(raw []interface{}) ([]models.RoleAccessBody, error) {
	acc := make([]models.RoleAccessBody, 0, len(raw))
	for _, a := range raw {
		am, ok := a.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid access entry")
		}
		resource, ok := am["resource"].(string)
		if !ok {
			return nil, fmt.Errorf("invalid access resource")
		}
		action, ok := am["action"].(string)
		if !ok {
			return nil, fmt.Errorf("invalid access action")
		}
		effect, ok := am["effect"].(string)
		if !ok {
			return nil, fmt.Errorf("invalid access effect")
		}
		acc = append(acc, models.RoleAccessBody{
			Resource: resource,
			Action:   action,
			Effect:   effect,
		})
	}
	return acc, nil
}
