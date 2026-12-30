package common

import (
	"context"
	"fmt"
	"strings"

	v1pb "buf.build/gen/go/bytebase/bytebase/protocolbuffers/go/v1"
	"github.com/bytebase/terraform-provider-bytebase/api"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type operation = func(context.Context, *schema.ResourceData, any) diag.Diagnostics

// VerifyMasks makes creating and updating the resource fail if Bytebase drops
// the algorithm of a masking rule or semantic type. Servers that do not know an
// algorithm ignore it without an error, which leaves the data unmasked.
func VerifyMasks(r *schema.Resource) {
	r.CreateContext = withMaskClient(r.CreateContext)
	r.UpdateContext = withMaskClient(r.UpdateContext)
}

// withMaskClient makes the operation use a maskClient, and reports the dropped
// algorithms once the operation is complete. The ID of the resource is set by
// then, so that a resource which was stored without its masks can be deleted.
func withMaskClient(fn operation) operation {
	return func(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
		inner, ok := m.(api.Client)
		if !ok {
			return fn(ctx, d, m)
		}
		c := &maskClient{Client: inner}
		diags := fn(ctx, d, c)
		if len(c.dropped) > 0 {
			diags = append(diags, diag.Diagnostic{
				Severity: diag.Error,
				Summary: fmt.Sprintf("DATA IS NOT MASKED: Bytebase stored %s without the configured algorithm. "+
					"This version of Bytebase does not support it", strings.Join(c.dropped, ", ")),
			})
		}
		return diags
	}
}

// maskClient records the masking rules and semantic types whose algorithm was
// sent to Bytebase, but is missing in the response.
type maskClient struct {
	api.Client
	dropped []string
}

// UpsertPolicy upserts the policy and checks the algorithms of masking rules.
func (c *maskClient) UpsertPolicy(ctx context.Context, policy *v1pb.Policy, updateMasks []string) (*v1pb.Policy, error) {
	got, err := c.Client.UpsertPolicy(ctx, policy, updateMasks)
	if err == nil {
		c.verify("masking rule", masks(policy.GetMaskingRulePolicy().GetRules()), masks(got.GetMaskingRulePolicy().GetRules()))
	}
	return got, err
}

// UpsertSetting upserts the setting and checks the algorithms of semantic types.
func (c *maskClient) UpsertSetting(ctx context.Context, setting *v1pb.Setting, updateMasks []string) (*v1pb.Setting, error) {
	got, err := c.Client.UpsertSetting(ctx, setting, updateMasks)
	if err == nil {
		c.verify("semantic type", masks(setting.GetValue().GetSemanticType().GetTypes()), masks(got.GetValue().GetSemanticType().GetTypes()))
	}
	return got, err
}

func (c *maskClient) verify(kind string, sent, got []mask) {
	stored := make(map[string]bool, len(got))
	for _, m := range got {
		stored[m.id] = m.set
	}
	for _, m := range sent {
		if m.set && !stored[m.id] {
			c.dropped = append(c.dropped, fmt.Sprintf("%s %q", kind, m.id))
		}
	}
}

type mask struct {
	id  string
	set bool
}

func masks[T interface {
	GetId() string
	GetAlgorithm() *v1pb.Algorithm
}](items []T) []mask {
	l := make([]mask, 0, len(items))
	for _, i := range items {
		a := i.GetAlgorithm()
		// Unknown fields are a mask of a newer server.
		l = append(l, mask{id: i.GetId(), set: a.GetMask() != nil || (a != nil && len(a.ProtoReflect().GetUnknown()) > 0)})
	}
	return l
}
