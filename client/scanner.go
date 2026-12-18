package client

import (
	"github.com/goharbor/terraform-provider-harbor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// ScannerBody returns the json body of a scanner registration
func ScannerBody(d *schema.ResourceData) models.ScannerBodyPost {
	return models.ScannerBodyPost{
		Name:             d.Get("name").(string),
		Description:      d.Get("description").(string),
		URL:              d.Get("url").(string),
		Auth:             d.Get("auth").(string),
		AccessCredential: d.Get("access_credential").(string),
		SkipCertVerify:   d.Get("skip_certificate_verify").(bool),
		UseInternalAddr:  d.Get("use_internal_addr").(bool),
		Disabled:         d.Get("disabled").(bool),
	}
}
