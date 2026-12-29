// Package iam configures the resources of the iam group.
package iam

import (
	"github.com/crossplane/upjet/v2/pkg/config"

	"github.com/crossplane-contrib/provider-bytebase/config/common"
)

const shortGroup = "iam"

// Configure configures the iam group.
func Configure(p *config.Provider) {
	for name, kind := range map[string]string{
		"bytebase_group":             "Group",
		"bytebase_role":              "Role",
		"bytebase_service_account":   "ServiceAccount",
		"bytebase_workload_identity": "WorkloadIdentity",
	} {
		p.AddResourceConfigurator(name, func(r *config.Resource) {
			r.ShortGroup = shortGroup
			r.Kind = kind
		})
	}
	p.AddResourceConfigurator("bytebase_user", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		common.MarkWriteOnlySensitive(r)
		r.TerraformResource.CreateContext = withPasswordClient(r.TerraformResource.CreateContext)
		r.TerraformResource.UpdateContext = withPasswordClient(r.TerraformResource.UpdateContext)
	})
	p.AddResourceConfigurator("bytebase_idp", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.Kind = "IdentityProvider"
		r.TerraformCustomDiff = common.IgnoreUnreadableDiff(common.MarkWriteOnlySensitive(r))
	})
	p.AddResourceConfigurator("bytebase_iam_policy", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.Kind = "IAMPolicy"
		// bindings and iam_policy are mutually exclusive, but the provider
		// always returns bindings.
		r.LateInitializer.IgnoredFields = []string{"bindings", "iam_policy"}
	})
}
