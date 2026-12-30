// Package instance configures the resources of the instance group.
package instance

import (
	"github.com/crossplane/upjet/v2/pkg/config"

	"github.com/crossplane-contrib/provider-bytebase/config/common"
)

const shortGroup = "instance"

// Configure configures the instance group.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("bytebase_instance", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.References["environment"] = common.ReferenceTo("bytebase_environment")
		r.References["parent"] = common.ReferenceTo("bytebase_project")
		r.TerraformResource.UpdateContext = withDataSourceClient(r.TerraformResource.UpdateContext)
	})
	p.AddResourceConfigurator("bytebase_database", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		// A database follows the environment of its instance by default.
		// Late-initializing the environment would pin it.
		r.LateInitializer.IgnoredFields = []string{"environment"}
		r.References["project"] = common.ReferenceTo("bytebase_project")
		r.References["environment"] = common.ReferenceTo("bytebase_environment")
	})
}
