package instance

import (
	"context"
	"slices"

	v1pb "buf.build/gen/go/bytebase/bytebase/protocolbuffers/go/v1"
	"github.com/bytebase/terraform-provider-bytebase/api"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type operation = func(context.Context, *schema.ResourceData, any) diag.Diagnostics

// withDataSourceClient makes the operation use a dataSourceClient.
func withDataSourceClient(fn operation) operation {
	return func(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
		if c, ok := m.(api.Client); ok {
			m = &dataSourceClient{Client: c}
		}
		return fn(ctx, d, m)
	}
}

// dataSourceClient drops empty data sources from updates. The data sources are
// a set, so a changed one replaces the previous one. If that had a map, such as
// extra_connection_parameters, the Terraform Plugin SDK keeps an empty element
// in its place, and Bytebase rejects the update.
type dataSourceClient struct {
	api.Client
}

// UpdateInstance updates the instance without its empty data sources. The ID of
// a data source is required, so only leftovers do not have one.
func (c *dataSourceClient) UpdateInstance(ctx context.Context, instance *v1pb.Instance, updateMasks []string) (*v1pb.Instance, error) {
	instance.DataSources = slices.DeleteFunc(instance.GetDataSources(), func(ds *v1pb.DataSource) bool {
		return ds.GetId() == ""
	})
	return c.Client.UpdateInstance(ctx, instance, updateMasks)
}
