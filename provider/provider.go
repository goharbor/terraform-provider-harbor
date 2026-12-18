package provider

import (
	"fmt"
	"os"
	"strings"

	"github.com/goharbor/terraform-provider-harbor/client"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Provider returns a terraform.ResourceProvider.
func Provider() *schema.Provider {
	return &schema.Provider{
		Schema: map[string]*schema.Schema{
			"url": {
				Type:        schema.TypeString,
				Required:    true,
				DefaultFunc: schema.EnvDefaultFunc("HARBOR_URL", ""),
			},
			"username": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.EnvDefaultFunc("HARBOR_USERNAME", ""),
			},
			"password": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.EnvDefaultFunc("HARBOR_PASSWORD", ""),
			},
			"session_id": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.EnvDefaultFunc("HARBOR_SESSION_ID", ""),
			},
			"bearer_token": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.EnvDefaultFunc("HARBOR_BEARER_TOKEN", ""),
			},
			"insecure": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     true,
				DefaultFunc: schema.EnvDefaultFunc("HARBOR_IGNORE_CERT", ""),
			},
			"api_version": {
				Type:     schema.TypeInt,
				Optional: true,
				Default:  2,
			},
			"robot_prefix": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"headers": {
				Type:        schema.TypeMap,
				Optional:    true,
				Sensitive:   true,
				Elem:        &schema.Schema{Type: schema.TypeString},
				Description: "A map of custom HTTP headers to set on every API request. Each header overwrites any existing header of the same name. Useful for passing traffic through a WAF or proxy. A `Host` entry sets the request Host.",
			},
		},

		ResourcesMap: map[string]*schema.Resource{
			"harbor_config_auth":            resourceConfigAuth(),
			"harbor_config_system":          resourceConfigSystem(),
			"harbor_config_security":        resourceConfigSecurity(),
			"harbor_project":                resourceProject(),
			"harbor_project_member_group":   resourceMembersGroup(),
			"harbor_project_member_user":    resourceMembersUser(),
			"harbor_project_webhook":        resourceProjectWebhook(),
			"harbor_tasks":                  resourceTasks(),
			"harbor_interrogation_services": resourceVuln(),
			"harbor_robot_account":          resourceRobotAccount(),
			"harbor_user":                   resourceUser(),
			"harbor_group":                  resourceGroup(),
			"harbor_registry":               resourceRegistry(),
			"harbor_role":                   resourceRoles(),
			"harbor_replication":            resourceReplication(),
			"harbor_retention_policy":       resourceRetention(),
			"harbor_garbage_collection":     resourceGC(),
			"harbor_purge_audit_log":        resourcePurgeAudit(),
			"harbor_label":                  resourceLabel(),
			"harbor_preheat_instance":       resourcePreheatInstance(),
			"harbor_immutable_tag_rule":     resourceImmutableTagRule(),
			"harbor_scanner":                resourceScanner(),
		},
		DataSourcesMap: map[string]*schema.Resource{
			"harbor_project":               dataProject(),
			"harbor_projects":              dataProjects(),
			"harbor_registry":              dataRegistry(),
			"harbor_groups":                dataGroups(),
			"harbor_robot_accounts":        dataRobotAccounts(),
			"harbor_project_member_groups": dataProjectMemberGroups(),
			"harbor_project_member_users":  dataProjectMemberUsers(),
			"harbor_users":                 dataUsers(),
			"harbor_scanner":               dataScanner(),
		},

		ConfigureFunc: providerConfigure,
	}
}

func providerConfigure(d *schema.ResourceData) (interface{}, error) {
	var apiPath string

	//url := d.Get("url").(string)
	url := os.Getenv("HARBOR_URL")
	if d.Get("url").(string) != "" {
		url = d.Get("url").(string)
	}
	if url == "" {
		// The url may be the attribute of a resource that does not exist yet.
		// It is then unknown during the plan, and known when the provider is configured again for the apply.
		if raw := d.GetRawConfig(); !raw.IsNull() && raw.IsKnown() && !raw.GetAttr("url").IsKnown() {
			return client.NewUnconfiguredClient(), nil
		}
		return nil, fmt.Errorf("url is required and must be provided in the provider config or the HARBOR_URL environment variable")
	}

	username := d.Get("username").(string)
	password := d.Get("password").(string)
	sessionId := d.Get("session_id").(string)
	bearerToken := d.Get("bearer_token").(string)
	insecure := d.Get("insecure").(bool)
	apiVersion := d.Get("api_version").(int)
	robotPrefix := d.Get("robot_prefix").(string)

	headers := make(map[string]string)
	for k, v := range d.Get("headers").(map[string]interface{}) {
		headers[k] = v.(string)
	}

	if strings.HasSuffix(url, "/") {
		url = strings.Trim(url, "/")
	}

	if apiVersion == 1 {
		apiPath = "/api"
	} else if apiVersion == 2 {
		apiPath = "/api/v2.0"
	}

	return client.NewClient(url+apiPath, username, password, sessionId, bearerToken, insecure, robotPrefix, headers), nil
}
