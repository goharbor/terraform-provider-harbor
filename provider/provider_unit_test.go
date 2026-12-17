package provider

import (
	"context"
	"strings"
	"testing"

	"github.com/goharbor/terraform-provider-harbor/client"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func configureProvider(t *testing.T, url cty.Value) (*schema.Provider, error) {
	t.Helper()
	t.Setenv("HARBOR_URL", "")

	p := Provider()
	config := map[string]cty.Value{}
	for name, attribute := range schema.InternalMap(p.Schema).CoreConfigSchema().Attributes {
		config[name] = cty.NullVal(attribute.Type)
	}
	config["url"] = url

	// As the plugin server does when Terraform configures the provider
	resourceConfig := terraform.NewResourceConfigShimmed(cty.ObjectVal(config), schema.InternalMap(p.Schema).CoreConfigSchema())
	resourceConfig.CtyValue = cty.ObjectVal(config)

	diags := p.Configure(context.Background(), resourceConfig)
	for _, d := range diags {
		return p, &configureError{d.Summary}
	}
	return p, nil
}

type configureError struct{ summary string }

func (e *configureError) Error() string { return e.summary }

func TestProviderConfigureUnknownURL(t *testing.T) {
	p, err := configureProvider(t, cty.UnknownVal(cty.String))
	if err != nil {
		t.Fatalf("an unknown url must not fail the configuration: %s", err)
	}

	apiClient, ok := p.Meta().(*client.Client)
	if !ok {
		t.Fatalf("meta is %T, want *client.Client", p.Meta())
	}

	_, _, _, err = apiClient.SendRequest("GET", "/projects", nil, 200)
	if err == nil || !strings.Contains(err.Error(), "not known yet") {
		t.Fatalf("a request without url must fail with an explicit error, got: %v", err)
	}
}

func TestProviderConfigureMissingURL(t *testing.T) {
	for name, url := range map[string]cty.Value{
		"null":  cty.NullVal(cty.String),
		"empty": cty.StringVal(""),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := configureProvider(t, url)
			if err == nil || !strings.Contains(err.Error(), "url is required") {
				t.Fatalf("a missing url must fail the configuration, got: %v", err)
			}
		})
	}
}

func TestProviderConfigureKnownURL(t *testing.T) {
	p, err := configureProvider(t, cty.StringVal("https://harbor.example.com/"))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := p.Meta().(*client.Client); !ok {
		t.Fatalf("meta is %T, want *client.Client", p.Meta())
	}
}
