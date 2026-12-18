package provider

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/goharbor/terraform-provider-harbor/client"
	"github.com/goharbor/terraform-provider-harbor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataScanner() *schema.Resource {
	return &schema.Resource{
		Read: dataScannerRead,
		Schema: map[string]*schema.Schema{
			"name": {
				Type:     schema.TypeString,
				Required: true,
			},
			"uuid": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"description": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"url": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"auth": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"skip_certificate_verify": {
				Type:     schema.TypeBool,
				Computed: true,
			},
			"use_internal_addr": {
				Type:     schema.TypeBool,
				Computed: true,
			},
			"disabled": {
				Type:     schema.TypeBool,
				Computed: true,
			},
			"is_default": {
				Type:     schema.TypeBool,
				Computed: true,
			},
		},
	}
}

func dataScannerRead(d *schema.ResourceData, m interface{}) error {
	apiClient := m.(*client.Client)
	name := d.Get("name").(string)

	page := 1
	for {
		scannersPath := models.PathScanners + "?page=" + strconv.Itoa(page)

		resp, _, _, err := apiClient.SendRequest("GET", scannersPath, nil, 200)
		if err != nil {
			return err
		}

		var jsonData []models.ScannerBody
		err = json.Unmarshal([]byte(resp), &jsonData)
		if err != nil {
			return fmt.Errorf("unable to retrieve Harbor scanners data: %s", err)
		}

		// If there is no data on the current page, we have reached the last page
		if len(jsonData) == 0 {
			break
		}

		for _, v := range jsonData {
			if v.Name == name {
				d.SetId(models.PathScanners + "/" + v.UUID)
				d.Set("uuid", v.UUID)
				d.Set("description", v.Description)
				d.Set("url", v.URL)
				d.Set("auth", v.Auth)
				d.Set("skip_certificate_verify", v.SkipCertVerify)
				d.Set("use_internal_addr", v.UseInternalAddr)
				d.Set("disabled", v.Disabled)
				d.Set("is_default", v.IsDefault)
				return nil
			}
		}

		page++
	}

	return fmt.Errorf("unable to find the scanner named: %s", name)
}
