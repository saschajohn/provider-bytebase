// Package project configures the resources of the project group.
package project

import (
	"github.com/crossplane/upjet/v2/pkg/config"

	"github.com/crossplane-contrib/provider-bytebase/config/common"
)

const shortGroup = "project"

// Configure configures the project group.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("bytebase_project", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		// The project owns the complete set of its databases if this argument
		// is set. Late-initializing it would revert the assignments made with
		// Database resources.
		r.LateInitializer.IgnoredFields = []string{"databases"}
	})
	p.AddResourceConfigurator("bytebase_database_group", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.Kind = "DatabaseGroup"
		r.References["project"] = common.ReferenceTo("bytebase_project")
	})
}
