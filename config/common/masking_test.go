package common

import (
	"context"
	"errors"
	"strings"
	"testing"

	v1pb "buf.build/gen/go/bytebase/bytebase/protocolbuffers/go/v1"
	"github.com/bytebase/terraform-provider-bytebase/api"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// maskServer responds with the given algorithm for each rule and type.
type maskServer struct {
	api.Client
	stored *v1pb.Algorithm
	err    error
}

func rulePolicy(a *v1pb.Algorithm) *v1pb.Policy {
	return &v1pb.Policy{Policy: &v1pb.Policy_MaskingRulePolicy{MaskingRulePolicy: &v1pb.MaskingRulePolicy{
		Rules: []*v1pb.MaskingRulePolicy_MaskingRule{{Id: "r1", Algorithm: a}},
	}}}
}

func semanticTypes(a *v1pb.Algorithm) *v1pb.Setting {
	return &v1pb.Setting{Value: &v1pb.SettingValue{Value: &v1pb.SettingValue_SemanticType{SemanticType: &v1pb.SemanticTypeSetting{
		Types: []*v1pb.SemanticTypeSetting_SemanticType{{Id: "t1", Algorithm: a}},
	}}}}
}

func (s *maskServer) UpsertPolicy(context.Context, *v1pb.Policy, []string) (*v1pb.Policy, error) {
	return rulePolicy(s.stored), s.err
}

func (s *maskServer) UpsertSetting(context.Context, *v1pb.Setting, []string) (*v1pb.Setting, error) {
	return semanticTypes(s.stored), s.err
}

func TestVerifyMasks(t *testing.T) {
	full := &v1pb.Algorithm{Mask: &v1pb.Algorithm_FullMask_{FullMask: &v1pb.Algorithm_FullMask{Substitution: "*"}}}
	cases := map[string]struct {
		sent, stored *v1pb.Algorithm
		err          error
		wantErr      string
	}{
		"Stored":       {sent: full, stored: full},
		"NotSent":      {},
		"Dropped":      {sent: full, wantErr: "DATA IS NOT MASKED"},
		"DroppedEmpty": {sent: full, stored: &v1pb.Algorithm{}, wantErr: "DATA IS NOT MASKED"},
		"RequestError": {sent: full, err: errors.New("boom"), wantErr: "boom"},
	}
	upserts := map[string]func(context.Context, api.Client, *v1pb.Algorithm) error{
		`masking rule "r1"`: func(ctx context.Context, c api.Client, a *v1pb.Algorithm) error {
			_, err := c.UpsertPolicy(ctx, rulePolicy(a), nil)
			return err
		},
		`semantic type "t1"`: func(ctx context.Context, c api.Client, a *v1pb.Algorithm) error {
			_, err := c.UpsertSetting(ctx, semanticTypes(a), nil)
			return err
		},
	}
	for item, upsert := range upserts {
		for name, tc := range cases {
			t.Run(item+"/"+name, func(t *testing.T) {
				op := func(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
					if err := upsert(ctx, m.(api.Client), tc.sent); err != nil {
						return diag.FromErr(err)
					}
					d.SetId("id")
					return nil
				}
				r := &schema.Resource{CreateContext: op, UpdateContext: op}
				VerifyMasks(r)
				for _, fn := range []operation{r.CreateContext, r.UpdateContext} {
					d := r.TestResourceData()
					diags := fn(context.Background(), d, &maskServer{stored: tc.stored, err: tc.err})
					if tc.wantErr == "" {
						if diags.HasError() {
							t.Fatalf("unexpected error: %v", diags)
						}
						continue
					}
					if len(diags) != 1 || !strings.Contains(diags[0].Summary, tc.wantErr) {
						t.Fatalf("want one error with %q, got %v", tc.wantErr, diags)
					}
					if tc.err == nil && (d.Id() != "id" || !strings.Contains(diags[0].Summary, item)) {
						t.Errorf("want the ID to be kept and %s to be named, got ID %q and %v", item, d.Id(), diags)
					}
				}
			})
		}
	}
}
