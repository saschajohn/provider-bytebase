package config

import (
	"context"
	"strings"

	"github.com/crossplane/crossplane-runtime/v2/pkg/errors"
	"github.com/crossplane/upjet/v2/pkg/config"
)

const (
	paramParent     = "parent"
	paramResourceID = "resource_id"
	paramEmail      = "email"

	projectPrefix  = "projects/"
	instancePrefix = "instances/"
)

// SDKReconciledExternalNameConfigs contains the external name configurations
// of the resources reconciled in-process with the Terraform Plugin SDK.
//
// In-process reconciliation is required, not just faster: several of these
// resources have write-only arguments (e.g. bytebase_user.password), which
// Terraform supports since v1.11. The CLI-based runtime is limited to
// Terraform v1.5 because of the license change in v1.6.
var SDKReconciledExternalNameConfigs = map[string]config.ExternalName{
	// environments/{resource_id}
	"bytebase_environment": config.TemplatedStringAsIdentifier(paramResourceID, "environments/{{ .external_name }}"),
	// projects/{resource_id}
	"bytebase_project": config.TemplatedStringAsIdentifier(paramResourceID, "projects/{{ .external_name }}"),
	// roles/{resource_id}
	"bytebase_role": config.TemplatedStringAsIdentifier(paramResourceID, "roles/{{ .external_name }}"),
	// idps/{resource_id}
	"bytebase_idp": config.TemplatedStringAsIdentifier(paramResourceID, "idps/{{ .external_name }}"),
	// reviewConfigs/{resource_id}
	"bytebase_review_config": config.TemplatedStringAsIdentifier(paramResourceID, "reviewConfigs/{{ .external_name }}"),
	// users/{email}
	"bytebase_user": config.TemplatedStringAsIdentifier(paramEmail, "users/{{ .external_name }}"),
	// groups/{email}
	"bytebase_group": config.TemplatedStringAsIdentifier(paramEmail, "groups/{{ .external_name }}"),
	// projects/{project}/databaseGroups/{resource_id}, where the project
	// argument already has the projects/{project} format.
	"bytebase_database_group": config.TemplatedStringAsIdentifier(paramResourceID, "{{ .parameters.project }}/databaseGroups/{{ .external_name }}"),
	// instances/{resource_id} or projects/{project}/instances/{resource_id}
	"bytebase_instance": instanceExternalName(),

	// The external names of the following are the full Bytebase resource names,
	// because they are either assigned by the server or contain slashes.

	// instances/{instance}/databases/{database}
	"bytebase_database": config.IdentifierFromProvider,
	// serviceAccounts/{email}
	"bytebase_service_account": config.IdentifierFromProvider,
	// workloadIdentities/{email}
	"bytebase_workload_identity": config.IdentifierFromProvider,
	// {parent}/policies/{type}
	"bytebase_policy": config.IdentifierFromProvider,
	// settings/{name}
	"bytebase_setting": config.IdentifierFromProvider,
	// workspaces/{id}
	"bytebase_workspace": config.IdentifierFromProvider,
}

// CLIReconciledExternalNameConfigs contains the external name configurations
// of the resources reconciled with the Terraform CLI.
var CLIReconciledExternalNameConfigs = map[string]config.ExternalName{
	// projects/{project} or workspaces/{workspace}. This is a Terraform Plugin
	// Framework resource whose provider implementation is not exported by the
	// Terraform provider, hence it cannot be reconciled in-process.
	"bytebase_iam_policy": config.IdentifierFromProvider,
}

// instanceExternalName uses resource_id as the external name. An instance is
// owned by a project if the parent argument is set, and by the workspace
// otherwise.
func instanceExternalName() config.ExternalName {
	e := config.TemplatedStringAsIdentifier(paramResourceID, "instances/{{ .external_name }}")
	e.GetIDFn = func(_ context.Context, externalName string, parameters map[string]any, _ map[string]any) (string, error) {
		id := instancePrefix + externalName
		parent, ok := parameters[paramParent].(string)
		if !ok || parent == "" {
			return id, nil
		}
		if !strings.HasPrefix(parent, projectPrefix) {
			return "", errors.Errorf("parent of an instance must be in the projects/{project} format, got %q", parent)
		}
		return parent + "/" + id, nil
	}
	e.IdentifierFields = []string{paramParent}
	return e
}

// ExternalNameConfigurations applies the external name configurations listed
// in SDKReconciledExternalNameConfigs and CLIReconciledExternalNameConfigs.
func ExternalNameConfigurations() config.ResourceOption {
	return func(r *config.Resource) {
		if e, ok := SDKReconciledExternalNameConfigs[r.Name]; ok {
			r.ExternalName = e
			return
		}
		if e, ok := CLIReconciledExternalNameConfigs[r.Name]; ok {
			r.ExternalName = e
		}
	}
}

// includeList returns the regular expressions matching exactly the resources
// configured in the given table.
func includeList(t map[string]config.ExternalName) []string {
	l := make([]string, 0, len(t))
	for name := range t {
		l = append(l, "^"+name+"$")
	}
	return l
}
