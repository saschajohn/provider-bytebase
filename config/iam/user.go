package iam

import (
	"context"
	"slices"
	"strings"

	v1pb "buf.build/gen/go/bytebase/bytebase/protocolbuffers/go/v1"
	"github.com/bytebase/terraform-provider-bytebase/api"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const (
	fieldPassword = "password"

	// errSamePassword is returned by Bytebase if the new password of a user is
	// the current one.
	errSamePassword = "password cannot be the same"
)

type operation = func(context.Context, *schema.ResourceData, any) diag.Diagnostics

// withPasswordClient makes the operation use a passwordClient.
func withPasswordClient(fn operation) operation {
	return func(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
		if c, ok := m.(api.Client); ok {
			m = &passwordClient{Client: c, unchanged: d.Id() != "" && !d.HasChange(fieldPassword)}
		}
		return fn(ctx, d, m)
	}
}

// passwordClient makes setting the password of a user idempotent. The
// Terraform provider sends the password with each update, even if only other
// fields changed, but Bytebase rejects updates with the current password.
type passwordClient struct {
	api.Client
	unchanged bool
}

// UpdateUser updates the given fields of the user. The password is skipped if
// it is known to be unchanged or if Bytebase reports that it is the current one.
func (c *passwordClient) UpdateUser(ctx context.Context, user *v1pb.User, updateMasks []string) (*v1pb.User, error) {
	i := slices.Index(updateMasks, fieldPassword)
	if i < 0 {
		return c.Client.UpdateUser(ctx, user, updateMasks)
	}
	if !c.unchanged {
		u, err := c.Client.UpdateUser(ctx, user, updateMasks)
		if err == nil || !strings.Contains(err.Error(), errSamePassword) {
			return u, err
		}
	}
	others := slices.Delete(slices.Clone(updateMasks), i, i+1)
	if len(others) == 0 {
		return c.GetUser(ctx, user.GetName())
	}
	user.Password = ""
	return c.Client.UpdateUser(ctx, user, others)
}
