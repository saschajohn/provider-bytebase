package common

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestIgnoreUnreadableDiff(t *testing.T) {
	writeOnly := map[string]bool{"oidc_config.client_secret": true}
	newDiff := func(old string) *terraform.InstanceDiff {
		return &terraform.InstanceDiff{Attributes: map[string]*terraform.ResourceAttrDiff{
			"oidc_config.0.client_secret": {Old: old, New: "secret"},
			"title":                       {Old: "", New: "title"},
		}}
	}
	cases := map[string]struct {
		diff  *terraform.InstanceDiff
		state *terraform.InstanceState
		kept  bool
	}{
		"NotCreatedYet": {newDiff(""), nil, true},
		"NoID":          {newDiff(""), &terraform.InstanceState{}, true},
		"Unreadable":    {newDiff(""), &terraform.InstanceState{ID: "idps/a"}, false},
		"Rotated":       {newDiff("old"), &terraform.InstanceState{ID: "idps/a"}, true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := IgnoreUnreadableDiff(writeOnly)(tc.diff, tc.state, nil)
			if err != nil {
				t.Fatal(err)
			}
			if _, ok := got.Attributes["oidc_config.0.client_secret"]; ok != tc.kept {
				t.Errorf("client_secret in diff: want %t, got %t", tc.kept, ok)
			}
			if _, ok := got.Attributes["title"]; !ok {
				t.Error("title must be kept in the diff")
			}
		})
	}
}

func TestIgnoreUnreadableDiffNil(t *testing.T) {
	got, err := IgnoreUnreadableDiff(nil)(nil, &terraform.InstanceState{ID: "a"}, nil)
	if err != nil || got != nil {
		t.Errorf("want nil diff and error, got %v, %v", got, err)
	}
}

func TestWithoutIndices(t *testing.T) {
	for in, want := range map[string]string{
		"password":               "password",
		"app_im.0.slack.0.token": "app_im.slack.token",
		"a.0.1.b":                "a.b",
		"databases.0":            "databases",
	} {
		if got := withoutIndices(in); got != want {
			t.Errorf("%s: want %q, got %q", in, want, got)
		}
	}
}
