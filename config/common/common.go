// Package common contains helpers shared by the resource configurations.
package common

import (
	"strconv"
	"strings"

	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// ExtractResourceID extracts the full Bytebase name of the referenced resource,
// e.g. projects/sample, which is the format Bytebase expects in arguments that
// refer to other resources.
const ExtractResourceID = "github.com/crossplane/upjet/v2/pkg/resource.ExtractResourceID()"

// ReferenceTo returns a reference to the given Terraform resource.
func ReferenceTo(terraformName string) config.Reference {
	return config.Reference{
		TerraformName: terraformName,
		Extractor:     ExtractResourceID,
	}
}

// MarkWriteOnlySensitive marks all write-only arguments of the resource as
// sensitive, so that they are read from Secrets instead of being exposed in
// the spec. The Terraform provider does not mark most of them as sensitive.
// It returns the paths of the write-only arguments, without list indices.
func MarkWriteOnlySensitive(r *config.Resource) map[string]bool {
	paths := map[string]bool{}
	markWriteOnly(r.TerraformResource.Schema, "", paths)
	return paths
}

func markWriteOnly(m map[string]*schema.Schema, prefix string, paths map[string]bool) {
	for name, s := range m {
		if s.WriteOnly {
			s.Sensitive = true
			paths[prefix+name] = true
		}
		if e, ok := s.Elem.(*schema.Resource); ok {
			markWriteOnly(e.Schema, prefix+name+".", paths)
		}
	}
}

// IgnoreUnreadableDiff returns a diff customization for resources whose
// write-only arguments are dropped from the state on each read. Bytebase does
// not return them, so they would otherwise be seen as changed, and be sent
// again, on each reconciliation. They are still sent with any other change,
// because the Terraform provider reads them from the configuration.
func IgnoreUnreadableDiff(writeOnly map[string]bool) config.CustomDiff {
	return func(diff *terraform.InstanceDiff, state *terraform.InstanceState, _ *terraform.ResourceConfig) (*terraform.InstanceDiff, error) {
		if diff == nil || diff.Destroy || state == nil || state.ID == "" {
			return diff, nil
		}
		for path, attr := range diff.Attributes {
			if attr != nil && attr.Old == "" && writeOnly[withoutIndices(path)] {
				delete(diff.Attributes, path)
			}
		}
		return diff, nil
	}
}

// withoutIndices removes the list indices from a flatmap path, e.g.
// app_im.0.slack.0.token becomes app_im.slack.token.
func withoutIndices(path string) string {
	parts := strings.Split(path, ".")
	kept := make([]string, 0, len(parts))
	for _, p := range parts {
		if _, err := strconv.Atoi(p); err != nil {
			kept = append(kept, p)
		}
	}
	return strings.Join(kept, ".")
}
