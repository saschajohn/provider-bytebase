package clients

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestProviderConfiguration(t *testing.T) {
	cases := map[string]struct {
		in   string
		want map[string]any
		err  string
	}{
		"ServiceAccount": {
			in:   `{"url":"u","service_account":"a","service_key":"k"}`,
			want: map[string]any{"url": "u", "service_account": "a", "service_key": "k"},
		},
		"WorkloadIdentityWithHeader": {
			in: `{"url":"u","workload_identity_email":"w","workload_identity_token_file":"/f","custom_header":[{"name":"X","value":"v"}]}`,
			want: map[string]any{
				"url": "u", "workload_identity_email": "w", "workload_identity_token_file": "/f",
				"custom_header": []any{map[string]any{"name": "X", "value": "v"}},
			},
		},
		"NoURL":         {in: `{"service_account":"a","service_key":"k"}`, err: "must contain url"},
		"NoAuth":        {in: `{"url":"u"}`, err: "a service account or a workload identity"},
		"NoKey":         {in: `{"url":"u","service_account":"a"}`, err: "both service_account and service_key"},
		"MixedAuth":     {in: `{"url":"u","service_key":"k","workload_identity_email":"w"}`, err: "not both"},
		"NoToken":       {in: `{"url":"u","workload_identity_email":"w"}`, err: "exactly one of"},
		"TwoTokens":     {in: `{"url":"u","workload_identity_email":"w","workload_identity_token":"t","workload_identity_token_file":"/f"}`, err: "exactly one of"},
		"NoEmail":       {in: `{"url":"u","workload_identity_token":"t"}`, err: "workload_identity_email"},
		"UnnamedHeader": {in: `{"url":"u","service_account":"a","service_key":"k","custom_header":[{"value":"v"}]}`, err: "must have a name"},
		"InvalidJSON":   {in: `hunter2`, err: errUnmarshalCredentials},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := providerConfiguration([]byte(tc.in))
			if tc.err != "" {
				if err == nil || !strings.Contains(err.Error(), tc.err) {
					t.Fatalf("want error containing %q, got %v", tc.err, err)
				}
				if strings.Contains(err.Error(), "hunter2") {
					t.Error("error must not contain the credentials")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("want %v, got %v", tc.want, got)
			}
		})
	}
}

func TestMetaCache(t *testing.T) {
	calls := 0
	fail := false
	c := newMetaCache(func(context.Context, map[string]any) (any, error) {
		calls++
		if fail {
			return nil, errors.New("boom")
		}
		return calls, nil
	})
	now := time.Now()
	c.now = func() time.Time { return now }
	get := func(key string, want int) {
		t.Helper()
		got, err := c.get(context.Background(), map[string]any{"service_key": key})
		if err != nil || got != want {
			t.Fatalf("want %d, got %v, %v", want, got, err)
		}
	}

	get("a", 1)
	get("a", 1) // Reused.
	get("b", 2) // Different credentials.
	now = now.Add(metaTTL)
	get("a", 3) // Expired.
	if len(c.entries) != 1 {
		t.Errorf("expired entries must be removed, got %d entries", len(c.entries))
	}

	fail = true
	if _, err := c.get(context.Background(), map[string]any{"service_key": "c"}); err == nil {
		t.Fatal("want an error")
	}
	fail = false
	get("c", 5) // Errors are not cached.
}
