// Package workspace configures the resources of the workspace group.
package workspace

import (
	"github.com/crossplane/upjet/v2/pkg/config"

	"github.com/crossplane-contrib/provider-bytebase/config/common"
)

const shortGroup = "workspace"

// Configure configures the workspace group.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("bytebase_workspace", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		common.MarkWriteOnlySensitive(r)
	})
	p.AddResourceConfigurator("bytebase_setting", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.TerraformCustomDiff = common.IgnoreUnreadableDiff(common.MarkWriteOnlySensitive(r))
		common.VerifyMasks(r.TerraformResource)
	})
}
