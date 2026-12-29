package environment

import (
	"context"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestSerialized(t *testing.T) {
	if serialized(nil) != nil {
		t.Error("an undefined operation must stay undefined")
	}
	// The race detector or a lost increment reveals unserialized operations.
	count := 0
	fn := serialized(func(context.Context, *schema.ResourceData, any) diag.Diagnostics {
		c := count
		count = c + 1
		return nil
	})
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() { fn(context.Background(), nil, nil) })
	}
	wg.Wait()
	if count != 100 {
		t.Errorf("want 100 operations, got %d", count)
	}
}
