// Package environment configures the resources of the environment group.
package environment

import (
	"context"
	"sync"

	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// writeLock serializes the changes to environments of both scopes. Bytebase
// stores all environments in a single setting, which the Terraform provider
// reads, modifies and writes back without a version check. Concurrent changes
// could remove environments of each other.
var writeLock sync.Mutex

type operation = func(context.Context, *schema.ResourceData, any) diag.Diagnostics

func serialized(fn operation) operation {
	if fn == nil {
		return nil
	}
	return func(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
		writeLock.Lock()
		defer writeLock.Unlock()
		return fn(ctx, d, m)
	}
}

// Configure configures the environment group.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("bytebase_environment", func(r *config.Resource) {
		r.ShortGroup = "environment"

		// The provider keeps the current values of these arguments if they are
		// not set, but its schema does not declare them as computed. This would
		// result in a permanent diff, and hence an endless update loop.
		for _, name := range []string{"order", "protected", "color"} {
			r.TerraformResource.Schema[name].Computed = true
		}
		// The order is the index in the list of all environments. It changes
		// if other environments are added or removed, so it must only be
		// enforced if it is set explicitly.
		r.LateInitializer.IgnoredFields = []string{"order"}

		r.TerraformResource.CreateContext = serialized(r.TerraformResource.CreateContext)
		r.TerraformResource.UpdateContext = serialized(r.TerraformResource.UpdateContext)
		r.TerraformResource.DeleteContext = serialized(r.TerraformResource.DeleteContext)
	})
}
