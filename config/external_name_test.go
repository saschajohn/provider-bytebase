package config

import (
	"context"
	"reflect"
	"testing"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
)

func TestExternalNames(t *testing.T) {
	cases := map[string]struct {
		resource     string
		externalName string
		params       map[string]any
		id           string
	}{
		"Environment":       {"bytebase_environment", "test", nil, "environments/test"},
		"Project":           {"bytebase_project", "sample", nil, "projects/sample"},
		"Role":              {"bytebase_role", "dba", nil, "roles/dba"},
		"IdentityProvider":  {"bytebase_idp", "okta", nil, "idps/okta"},
		"ReviewConfig":      {"bytebase_review_config", "basic", nil, "reviewConfigs/basic"},
		"User":              {"bytebase_user", "a@example.com", nil, "users/a@example.com"},
		"Group":             {"bytebase_group", "g@example.com", nil, "groups/g@example.com"},
		"DatabaseGroup":     {"bytebase_database_group", "all", map[string]any{"project": "projects/sample"}, "projects/sample/databaseGroups/all"},
		"WorkspaceInstance": {"bytebase_instance", "pg", map[string]any{}, "instances/pg"},
		"EmptyParent":       {"bytebase_instance", "pg", map[string]any{"parent": ""}, "instances/pg"},
		"ProjectInstance":   {"bytebase_instance", "pg", map[string]any{"parent": "projects/sample"}, "projects/sample/instances/pg"},
		"Database":          {"bytebase_database", "instances/pg/databases/app", nil, "instances/pg/databases/app"},
		"ServiceAccount":    {"bytebase_service_account", "serviceAccounts/ci@service.bytebase.com", nil, "serviceAccounts/ci@service.bytebase.com"},
		"Policy":            {"bytebase_policy", "projects/sample/policies/tag", nil, "projects/sample/policies/tag"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			e := SDKReconciledExternalNameConfigs[tc.resource]
			id, err := e.GetIDFn(context.Background(), tc.externalName, tc.params, nil)
			if err != nil {
				t.Fatalf("GetIDFn: %v", err)
			}
			if id != tc.id {
				t.Errorf("GetIDFn: want %q, got %q", tc.id, id)
			}
			en, err := e.GetExternalNameFn(map[string]any{"id": tc.id})
			if err != nil {
				t.Fatalf("GetExternalNameFn: %v", err)
			}
			if en != tc.externalName {
				t.Errorf("GetExternalNameFn: want %q, got %q", tc.externalName, en)
			}
		})
	}
}

func TestInstanceInvalidParent(t *testing.T) {
	e := SDKReconciledExternalNameConfigs["bytebase_instance"]
	if _, err := e.GetIDFn(context.Background(), "pg", map[string]any{"parent": "sample"}, nil); err == nil {
		t.Error("want an error for a parent without the projects/ prefix")
	}
}

// TestProviderResources makes sure that all resources of the Terraform provider
// are generated for both scopes, and that none of them has a write-only
// argument that would be exposed in the spec.
func TestProviderResources(t *testing.T) {
	want := len(SDKReconciledExternalNameConfigs) + len(CLIReconciledExternalNameConfigs)
	cluster, namespaced := GetProvider(), GetProviderNamespaced()
	if len(cluster.Resources) != want || len(namespaced.Resources) != want {
		t.Errorf("want %d resources, got %d cluster-scoped and %d namespaced", want, len(cluster.Resources), len(namespaced.Resources))
	}
	if s := cluster.GetSkippedResourceNames(); len(s) != 0 {
		t.Errorf("resources without an external name configuration: %v", s)
	}
	for name, r := range cluster.Resources {
		assertWriteOnlySensitive(t, name, r.TerraformResource)
	}
}

func TestSingletonListConversion(t *testing.T) {
	object := map[string]any{"oidc_config": map[string]any{"field_mapping": map[string]any{"identifier": "email"}}}
	list := map[string]any{"oidc_config": []any{map[string]any{"field_mapping": []any{map[string]any{"identifier": "email"}}}}}
	r := GetProvider().Resources["bytebase_idp"]
	got, err := r.ApplyTFConversions(object, ujconfig.ToTerraform)
	if err != nil || !reflect.DeepEqual(got, list) {
		t.Errorf("ToTerraform: want %v, got %v, %v", list, got, err)
	}
}
