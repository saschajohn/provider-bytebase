package iam

import (
	"context"
	"errors"
	"reflect"
	"testing"

	v1pb "buf.build/gen/go/bytebase/bytebase/protocolbuffers/go/v1"
	"github.com/bytebase/terraform-provider-bytebase/api"
)

const fieldTitle = "title"

type fakeClient struct {
	api.Client
	current string
	err     error
	masks   [][]string
	gets    int
}

func (c *fakeClient) GetUser(context.Context, string) (*v1pb.User, error) {
	c.gets++
	return &v1pb.User{}, nil
}

func (c *fakeClient) UpdateUser(_ context.Context, u *v1pb.User, masks []string) (*v1pb.User, error) {
	c.masks = append(c.masks, masks)
	if c.err != nil {
		return nil, c.err
	}
	if u.GetPassword() == c.current {
		return nil, errors.New("invalid_argument: " + errSamePassword)
	}
	return u, nil
}

func TestUpdateUser(t *testing.T) {
	boom := errors.New("boom")
	cases := map[string]struct {
		unchanged bool
		password  string
		err       error
		masks     []string
		want      [][]string
		gets      int
		wantErr   error
	}{
		"NoPassword":       {masks: []string{fieldTitle}, want: [][]string{{fieldTitle}}},
		"Unchanged":        {unchanged: true, password: "a", masks: []string{fieldTitle, fieldPassword}, want: [][]string{{fieldTitle}}},
		"Changed":          {password: "b", masks: []string{fieldTitle, fieldPassword}, want: [][]string{{fieldTitle, fieldPassword}}},
		"AlreadySet":       {password: "a", masks: []string{fieldTitle, fieldPassword}, want: [][]string{{fieldTitle, fieldPassword}, {fieldTitle}}},
		"OnlyAlreadySet":   {password: "a", masks: []string{fieldPassword}, want: [][]string{{fieldPassword}}, gets: 1},
		"OtherErrorIsKept": {password: "b", err: boom, masks: []string{fieldPassword}, want: [][]string{{fieldPassword}}, wantErr: boom},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			f := &fakeClient{current: "a", err: tc.err}
			c := &passwordClient{Client: f, unchanged: tc.unchanged}
			_, err := c.UpdateUser(context.Background(), &v1pb.User{Password: tc.password}, tc.masks)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("want error %v, got %v", tc.wantErr, err)
			}
			if !reflect.DeepEqual(f.masks, tc.want) || f.gets != tc.gets {
				t.Errorf("want updates %v and %d reads, got %v and %d", tc.want, tc.gets, f.masks, f.gets)
			}
		})
	}
}
