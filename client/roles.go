package client

import (
	"github.com/goharbor/terraform-provider-harbor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// RoleBody builds a role request body from Terraform resource data.
func RoleBody(d *schema.ResourceData) models.RoleBody {
	body := models.RoleBody{
		Name:        d.Get("name").(string),
		Description: d.Get("description").(string),
		Permissions: rolePermissions(d.Get("permissions").([]interface{})),
	}
	return body
}

func rolePermissions(raw []interface{}) []models.RolePermissionBody {
	perms := make([]models.RolePermissionBody, 0, len(raw))
	for _, p := range raw {
		pm, ok := p.(map[string]interface{})
		if !ok {
			continue
		}
		perm := models.RolePermissionBody{
			Kind:      pm["kind"].(string),
			Namespace: pm["namespace"].(string),
			Access:    roleAccess(pm["access"].([]interface{})),
		}
		perms = append(perms, perm)
	}
	return perms
}

func roleAccess(raw []interface{}) []models.RoleAccessBody {
	acc := make([]models.RoleAccessBody, 0, len(raw))
	for _, a := range raw {
		am, ok := a.(map[string]interface{})
		if !ok {
			continue
		}
		acc = append(acc, models.RoleAccessBody{
			Resource: am["resource"].(string),
			Action:   am["action"].(string),
			Effect:   am["effect"].(string),
		})
	}
	return acc
}
