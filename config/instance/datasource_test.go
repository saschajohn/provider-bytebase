package instance

import (
	"context"
	"reflect"
	"testing"

	v1pb "buf.build/gen/go/bytebase/bytebase/protocolbuffers/go/v1"
	"github.com/bytebase/terraform-provider-bytebase/api"
	"github.com/bytebase/terraform-provider-bytebase/provider"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type fakeClient struct {
	api.Client
	sent []string
}

func (c *fakeClient) UpdateInstance(_ context.Context, i *v1pb.Instance, _ []string) (*v1pb.Instance, error) {
	for _, ds := range i.GetDataSources() {
		c.sent = append(c.sent, ds.GetId())
	}
	return i, nil
}

func TestUpdateInstance(t *testing.T) {
	op := withDataSourceClient(func(ctx context.Context, _ *schema.ResourceData, m any) diag.Diagnostics {
		_, err := m.(api.Client).UpdateInstance(ctx, &v1pb.Instance{DataSources: []*v1pb.DataSource{
			{AuthenticationType: v1pb.DataSource_PASSWORD}, {Id: "admin"}, {Id: "read-only"}, {},
		}}, nil)
		return diag.FromErr(err)
	})
	c := &fakeClient{}
	if diags := op(context.Background(), provider.NewProvider().ResourcesMap["bytebase_instance"].TestResourceData(), c); diags.HasError() {
		t.Fatal(diags)
	}
	if want := []string{"admin", "read-only"}; !reflect.DeepEqual(c.sent, want) {
		t.Errorf("want data sources %v, got %v", want, c.sent)
	}
}
