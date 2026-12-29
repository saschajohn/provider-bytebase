package config

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func assertWriteOnlySensitive(t *testing.T, path string, r *schema.Resource) {
	t.Helper()
	for name, s := range r.Schema {
		if s.WriteOnly && !s.Sensitive {
			t.Errorf("%s.%s is write-only but not sensitive", path, name)
		}
		if e, ok := s.Elem.(*schema.Resource); ok {
			assertWriteOnlySensitive(t, path+"."+name, e)
		}
	}
}
