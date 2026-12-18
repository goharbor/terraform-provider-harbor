package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/goharbor/terraform-provider-harbor/client"
	"github.com/goharbor/terraform-provider-harbor/models"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceScanner() *schema.Resource {
	return &schema.Resource{
		ValidateRawResourceConfigFuncs: []schema.ValidateRawResourceConfigFunc{
			validation.PreferWriteOnlyAttribute(cty.GetAttrPath("access_credential"), cty.GetAttrPath("access_credential_wo")),
		},
		Schema: map[string]*schema.Schema{
			"name": {
				Type:     schema.TypeString,
				Required: true,
			},
			"url": {
				Type:             schema.TypeString,
				Required:         true,
				ValidateFunc:     validation.IsURLWithHTTPorHTTPS,
				DiffSuppressFunc: suppressScannerURLDiff,
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
				Default:  "",
			},
			"auth": {
				Type:     schema.TypeString,
				Optional: true,
				Default:  "",
				ValidateFunc: func(val interface{}, key string) (warns []string, errs []error) {
					v := val.(string)
					if v != "" && v != "Basic" && v != "Bearer" && v != "APIKey" {
						errs = append(errs, fmt.Errorf("%q must be either 'Basic', 'Bearer' or 'APIKey', got: %s", key, v))
					}
					return
				},
			},
			"access_credential": {
				Type:      schema.TypeString,
				Optional:  true,
				Sensitive: true,
				ConflictsWith: []string{
					"access_credential_wo",
					"access_credential_wo_version",
				},
			},
			"access_credential_wo": {
				Type:      schema.TypeString,
				Optional:  true,
				WriteOnly: true,
				RequiredWith: []string{
					"access_credential_wo_version",
				},
				ConflictsWith: []string{
					"access_credential",
				},
			},
			"access_credential_wo_version": {
				Type:     schema.TypeInt,
				Optional: true,
				RequiredWith: []string{
					"access_credential_wo",
				},
				ConflictsWith: []string{
					"access_credential",
				},
			},
			"skip_certificate_verify": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
			"use_internal_addr": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
			"disabled": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
			"is_default": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"uuid": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
		Create: resourceScannerCreate,
		Read:   resourceScannerRead,
		Update: resourceScannerUpdate,
		Delete: resourceScannerDelete,
		CustomizeDiff: func(ctx context.Context, d *schema.ResourceDiff, meta interface{}) error {
			if d.Get("is_default").(bool) && d.Get("disabled").(bool) {
				return fmt.Errorf("is_default and disabled can't both be true, Harbor doesn't allow to disable the default scanner")
			}
			return nil
		},
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
	}
}

func resourceScannerCreate(d *schema.ResourceData, m interface{}) error {
	apiClient := m.(*client.Client)

	body, err := getScannerBody(d)
	if err != nil {
		return err
	}

	_, headers, _, err := apiClient.SendRequest("POST", models.PathScanners, body, 201)
	if err != nil {
		return err
	}

	id, err := client.GetID(headers)
	if err != nil {
		return err
	}

	d.SetId(id)

	if d.Get("is_default").(bool) {
		err = setScannerAsDefault(d, apiClient)
		if err != nil {
			return err
		}
	}

	return resourceScannerRead(d, m)
}

func resourceScannerRead(d *schema.ResourceData, m interface{}) error {
	apiClient := m.(*client.Client)

	resp, _, respCode, err := apiClient.SendRequest("GET", d.Id(), nil, 200)
	if respCode == 404 && err != nil {
		d.SetId("")
		return nil
	} else if err != nil {
		return err
	}

	var jsonData models.ScannerBody
	err = json.Unmarshal([]byte(resp), &jsonData)
	if err != nil {
		return fmt.Errorf("resource not found %s", d.Id())
	}

	d.Set("uuid", jsonData.UUID)
	d.Set("name", jsonData.Name)
	d.Set("description", jsonData.Description)
	d.Set("url", jsonData.URL)
	d.Set("auth", jsonData.Auth)
	d.Set("skip_certificate_verify", jsonData.SkipCertVerify)
	d.Set("use_internal_addr", jsonData.UseInternalAddr)
	d.Set("disabled", jsonData.Disabled)
	d.Set("is_default", jsonData.IsDefault)

	return nil
}

func resourceScannerUpdate(d *schema.ResourceData, m interface{}) error {
	apiClient := m.(*client.Client)
	oldAccessCredential, _ := d.GetChange("access_credential")
	oldAccessCredentialWOVersion, _ := d.GetChange("access_credential_wo_version")
	isDefault := d.Get("is_default").(bool)
	unsetDefault := d.HasChange("is_default") && !isDefault

	if d.HasChangeExcept("is_default") {
		body, err := getScannerBody(d)
		if err != nil {
			return err
		}

		_, _, _, err = apiClient.SendRequest("PUT", d.Id(), body, 200)
		if err != nil {
			if d.HasChange("access_credential") {
				_ = d.Set("access_credential", oldAccessCredential)
			}
			if d.HasChange("access_credential_wo_version") {
				_ = d.Set("access_credential_wo_version", oldAccessCredentialWOVersion)
			}
			return err
		}
	}

	if d.HasChange("is_default") && isDefault {
		err := setScannerAsDefault(d, apiClient)
		if err != nil {
			return err
		}
	}

	err := resourceScannerRead(d, m)
	if err != nil {
		return err
	}

	// Harbor can't unset the default scanner, it only moves when another scanner becomes the default.
	if unsetDefault && d.Get("is_default").(bool) {
		return fmt.Errorf("scanner %s is still the default scanner, Harbor can't unset it: mark another scanner as default instead", d.Get("name").(string))
	}

	return nil
}

func resourceScannerDelete(d *schema.ResourceData, m interface{}) error {
	apiClient := m.(*client.Client)

	_, _, respCode, err := apiClient.SendRequest("DELETE", d.Id(), nil, 200)
	if respCode != 404 && err != nil { // We can't delete something that doesn't exist. Hence the 404-check
		return err
	}
	return nil
}

func getScannerBody(d *schema.ResourceData) (models.ScannerBodyPost, error) {
	return getScannerBodyWithWriteOnly(d, getWriteOnlyString)
}

func getScannerBodyWithWriteOnly(d *schema.ResourceData, getWriteOnly func(*schema.ResourceData, string) (string, error)) (models.ScannerBodyPost, error) {
	body := client.ScannerBody(d)

	accessCredentialWriteOnly, err := getWriteOnly(d, "access_credential_wo")
	if err != nil {
		return body, err
	}
	if accessCredentialWriteOnly != "" {
		body.AccessCredential = accessCredentialWriteOnly
	}

	return body, nil
}

// setScannerAsDefault marks the scanner as the system default, Harbor unmarks the previous default scanner.
func setScannerAsDefault(d *schema.ResourceData, apiClient *client.Client) error {
	body := models.ScannerBody{
		IsDefault: true,
	}

	_, _, _, err := apiClient.SendRequest("PATCH", d.Id(), body, 200)
	return err
}

// suppressScannerURLDiff ignores trailing slashes, as Harbor stores the URL without them.
func suppressScannerURLDiff(_, old, new string, _ *schema.ResourceData) bool {
	return strings.TrimRight(old, "/") == strings.TrimRight(new, "/")
}
