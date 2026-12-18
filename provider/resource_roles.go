package provider

import (
	"encoding/json"
	"fmt"

	"github.com/goharbor/terraform-provider-harbor/client"
	"github.com/goharbor/terraform-provider-harbor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceRoles() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"permissions": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"kind": {
							Type:     schema.TypeString,
							Required: true,
						},
						"namespace": {
							Type:     schema.TypeString,
							Required: true,
						},
						"access": {
							Type:     schema.TypeList,
							Required: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"resource": {
										Type:     schema.TypeString,
										Required: true,
									},
									"action": {
										Type:     schema.TypeString,
										Required: true,
									},
									"effect": {
										Type:     schema.TypeString,
										Required: true,
									},
								},
							},
						},
					},
				},
			},
		},
		Create: resourceRolesCreate,
		Read:   resourceRolesRead,
		Update: resourceRolesUpdate,
		Delete: resourceRolesDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
	}
}

func resourceRolesCreate(d *schema.ResourceData, m interface{}) error {
	apiClient := m.(*client.Client)

	body, err := client.RoleBody(d)
	if err != nil {
		return err
	}

	_, header, _, err := apiClient.SendRequest("POST", models.PathRoles, &body, 201)
	if err != nil {
		return err
	}

	id, err := client.GetID(header)
	if err != nil {
		return nil
	}

	d.SetId(id)
	return resourceRolesRead(d, m)
}

func resourceRolesRead(d *schema.ResourceData, m interface{}) error {
	apiClient := m.(*client.Client)
	resp, _, respCode, err := apiClient.SendRequest("GET", models.PathRoles+"/"+d.Id(), nil, 200)
	if respCode == 404 && err != nil {
		d.SetId("")
		return nil
	} else if err != nil {
		return err
	}

	var jsonData models.RoleBody
	err = json.Unmarshal([]byte(resp), &jsonData)
	if err != nil {
		return fmt.Errorf("Resource not found %s", d.Id())
	}

	d.Set("name", jsonData.Name)
	d.Set("description", jsonData.Description)

	return nil
}

func resourceRolesUpdate(d *schema.ResourceData, m interface{}) error {
	apiClient := m.(*client.Client)

	body, err := client.RoleBody(d)
	if err != nil {
		return err
	}

	_, _, _, err = apiClient.SendRequest("PUT", models.PathRoles+"/"+d.Id(), body, 200)
	if err != nil {
		return err
	}

	return resourceRolesRead(d, m)
}

func resourceRolesDelete(d *schema.ResourceData, m interface{}) error {
	apiClient := m.(*client.Client)

	_, _, respCode, err := apiClient.SendRequest("DELETE", models.PathRoles+"/"+d.Id(), nil, 200)
	if respCode != 404 && err != nil {
		return err
	}
	return nil
}
