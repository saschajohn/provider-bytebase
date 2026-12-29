// Package policy configures the resources of the policy group.
package policy

import "github.com/crossplane/upjet/v2/pkg/config"

const shortGroup = "policy"

// Configure configures the policy group.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("bytebase_policy", func(r *config.Resource) {
		r.ShortGroup = shortGroup
	})
	p.AddResourceConfigurator("bytebase_review_config", func(r *config.Resource) {
		r.ShortGroup = shortGroup
		r.Kind = "ReviewConfig"
	})
}
