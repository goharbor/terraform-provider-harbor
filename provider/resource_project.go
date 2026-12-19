package provider

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/goharbor/terraform-provider-harbor/client"
	"github.com/goharbor/terraform-provider-harbor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceProject() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"project_id": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"registry_id": {
				Type:     schema.TypeInt,
				Computed: true,
				ForceNew: true,
				Optional: true,
			},
			"public": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
			"vulnerability_scanning": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  true,
			},
			"vulnerability_scanner": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"storage_quota": {
				Type:     schema.TypeInt,
				Optional: true,
				Default:  -1,
			},
			"cve_allowlist": {
				Type: schema.TypeList,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
				Optional: true,
			},
			"cve_allowlist_expires_at": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"enable_content_trust": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
			"enable_content_trust_cosign": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
			"force_destroy": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
			"adopt_existing": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
			"auto_sbom_generation": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
			"deployment_security": {
				Type:     schema.TypeString,
				Optional: true,
				ValidateFunc: func(val interface{}, key string) (warns []string, errs []error) {
					v := val.(string)
					allowedValues := []string{"none", "low", "medium", "high", "critical"}
					for _, av := range allowedValues {
						if v == av {
							return
						}
					}
					errs = append(errs, fmt.Errorf("%q must be one of [%s], got %s", key, strings.Join(allowedValues, ", "), v))
					return
				},
			},
			"proxy_speed_kb": {
				Type:     schema.TypeInt,
				Optional: true,
				Default:  -1,
			},
			"proxy_cache_local_on_not_found": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
			"proxy_cache_filter_pattern": {
				Type:     schema.TypeString,
				Optional: true,
				Default:  "",
			},
			"proxy_cache_filter_kind": {
				Type:     schema.TypeString,
				Optional: true,
				Default:  "doublestar",
			},
		},
		Create: resourceProjectCreate,
		Read:   resourceProjectRead,
		Update: resourceProjectUpdate,
		Delete: resourceProjectDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
	}
}

func validateProjectProxy(d *schema.ResourceData) error {
	speed := d.Get("proxy_speed_kb").(int)
	localOnNotFound := d.Get("proxy_cache_local_on_not_found").(bool)
	registryID := d.Get("registry_id").(int)
	if speed != -1 && registryID == 0 {
		return fmt.Errorf("'proxy_speed_kb' can only be used when 'registry_id' is set (proxy project)")
	}
	if localOnNotFound && registryID == 0 {
		return fmt.Errorf("'proxy_cache_local_on_not_found' can only be used when 'registry_id' is set (proxy project)")
	}
	return nil
}

func resourceProjectCreate(d *schema.ResourceData, m interface{}) error {
	apiClient := m.(*client.Client)
	body := client.ProjectBody(d)

	if err := validateProjectProxy(d); err != nil {
		return err
	}

	if d.Get("adopt_existing").(bool) {
		id, err := findProjectID(apiClient, d.Get("name").(string))
		if err != nil {
			return err
		}
		if id != "" {
			d.SetId(id)
			return resourceProjectUpdate(d, m)
		}
	}

	_, headers, _, err := apiClient.SendRequest("POST", models.PathProjects, body, 201)
	if err != nil {
		return err
	}

	id, _ := client.GetID(headers)
	d.SetId(id)

	// if there is cve allowlist, we need to do another request to add it
	cveAllowlist := d.Get("cve_allowlist").([]interface{})
	if len(cveAllowlist) > 0 {
		_, _, _, err = apiClient.SendRequest("PUT", d.Id(), body, 200)
		if err != nil {
			return err
		}
	}

	err = apiClient.SetProjectScanner(d)
	if err != nil {
		return err
	}

	return resourceProjectRead(d, m)
}

// findProjectID returns the ID of the project with this exact name, or an empty string when there is none.
func findProjectID(apiClient *client.Client, name string) (string, error) {
	resp, _, _, err := apiClient.SendRequest("GET", models.PathProjects+"?q="+url.QueryEscape("name="+name), nil, 200)
	if err != nil {
		return "", err
	}

	var projects []models.ProjectsBodyResponses
	if err := json.Unmarshal([]byte(resp), &projects); err != nil {
		return "", err
	}

	for _, project := range projects {
		if project.Name == name {
			return models.PathProjects + "/" + strconv.Itoa(project.ProjectID), nil
		}
	}

	return "", nil
}

func resourceProjectRead(d *schema.ResourceData, m interface{}) error {
	apiClient := m.(*client.Client)

	resp, _, respCode, err := apiClient.SendRequest("GET", d.Id(), nil, 200)
	if respCode == 404 && err != nil {
		d.SetId("")
		return nil
	} else if err != nil {
		return err
	}

	var jsonData models.ProjectsBodyResponses
	err = json.Unmarshal([]byte(resp), &jsonData)
	if err != nil {
		return fmt.Errorf("resource not found %s", d.Id())
	}

	vuln, err := client.ParseBoolOrDefault(jsonData.Metadata.AutoScan, false)
	if err != nil {
		return err
	}

	trust, err := client.ParseBoolOrDefault(jsonData.Metadata.EnableContentTrust, false)
	if err != nil {
		return err
	}

	trustCosign, err := client.ParseBoolOrDefault(jsonData.Metadata.EnableContentTrustCosign, false)
	if err != nil {
		return err
	}

	public, err := client.ParseBoolOrDefault(jsonData.Metadata.Public, false)
	if err != nil {
		return err
	}

	preventVul, err := client.ParseBoolOrDefault(jsonData.Metadata.PreventVul, false)
	if err != nil {
		return err
	}
	deployment_security := jsonData.Metadata.Severity
	preventVulUpdate := false
	if deployment_security == "none" && preventVul {
		preventVulUpdate = true
	} else if deployment_security != "none" && !preventVul {
		preventVulUpdate = true
	}

	if preventVulUpdate {
		d.Set("deployment_security", "")
	} else {
		d.Set("deployment_security", deployment_security)
	}

	autoSbomGeneration, err := client.ParseBoolOrDefault(jsonData.Metadata.AutoSbomGeneration, false)
	if err != nil {
		return err
	}

	proxySpeedKb := -1
	if jsonData.Metadata.ProxySpeedKb != "" {
		proxySpeedKb, err = strconv.Atoi(jsonData.Metadata.ProxySpeedKb)
		if err != nil {
			return err
		}
	}

	proxyCacheLocalOnNotFound, err := client.ParseBoolOrDefault(jsonData.Metadata.ProxyCacheLocalOnNotFound, false)
	if err != nil {
		return err
	}

	proxyCacheFilterPattern := jsonData.Metadata.ProxyCacheFilterPattern
	proxyCacheFilterKind := jsonData.Metadata.ProxyCacheFilterKind
	if proxyCacheFilterKind == "" {
		proxyCacheFilterKind = "doublestar"
	}

	d.Set("name", jsonData.Name)
	d.Set("project_id", jsonData.ProjectID)
	d.Set("registry_id", jsonData.RegistryID)
	d.Set("public", public)
	d.Set("vulnerability_scanning", vuln)
	d.Set("enable_content_trust", trust)
	d.Set("enable_content_trust_cosign", trustCosign)
	d.Set("auto_sbom_generation", autoSbomGeneration)
	d.Set("proxy_speed_kb", proxySpeedKb)
	d.Set("proxy_cache_local_on_not_found", proxyCacheLocalOnNotFound)
	d.Set("proxy_cache_filter_pattern", proxyCacheFilterPattern)
	d.Set("proxy_cache_filter_kind", proxyCacheFilterKind)
	cveAllowlist := make([]string, len(jsonData.CveAllowlist.Items))
	for i, item := range jsonData.CveAllowlist.Items {
		cveAllowlist[i] = item.CveID
	}
	d.Set("cve_allowlist", cveAllowlist)
	d.Set("cve_allowlist_expires_at", jsonData.CveAllowlist.ExpiresAt)

	if d.Get("vulnerability_scanner").(string) != "" {
		scannerName, err := apiClient.GetProjectScanner(d.Id())
		if err != nil {
			return err
		}
		d.Set("vulnerability_scanner", scannerName)
	}

	return nil
}

func resourceProjectUpdate(d *schema.ResourceData, m interface{}) error {
	apiClient := m.(*client.Client)
	body := client.ProjectBody(d)

	if err := validateProjectProxy(d); err != nil {
		return err
	}

	_, _, _, err := apiClient.SendRequest("PUT", d.Id(), body, 200)
	if err != nil {
		return err
	}

	apiClient.UpdateStorageQuota(d)

	if d.HasChange("vulnerability_scanner") {
		err = apiClient.SetProjectScanner(d)
		if err != nil {
			return err
		}
	}

	return resourceProjectRead(d, m)
}

func resourceProjectDelete(d *schema.ResourceData, m interface{}) error {
	apiClient := m.(*client.Client)

	forceDestroy := d.Get("force_destroy").(bool)

	if forceDestroy {
		// If force_destroy is set delete all repositories within the project
		// before attempting to delete it.
		projectName := d.Get("name").(string)

		err := apiClient.DeleteProjectRepositories(projectName)
		if err != nil {
			return err
		}
	}
	if !forceDestroy {
		projectName := d.Get("name").(string)
		repos, _ := apiClient.GetProjectRepositories(projectName)
		if len(repos) != 0 {
			return fmt.Errorf("project %s is not empty, please set force_destroy to TRUE to clean all repositories", projectName)
		}
	}

	_, _, respCode, err := apiClient.SendRequest("DELETE", d.Id(), nil, 200)
	if respCode != 404 && err != nil { // We can't delete something that doesn't exist. Hence the 404-check
		return err
	} else if err != nil {
		return err
	}
	return nil
}
