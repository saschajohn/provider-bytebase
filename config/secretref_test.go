package config

import (
	"reflect"
	"strings"
	"testing"

	"github.com/crossplane/upjet/v2/pkg/resource"
	"k8s.io/apimachinery/pkg/runtime"

	apiscluster "github.com/crossplane-contrib/provider-bytebase/apis/cluster"
	apisnamespaced "github.com/crossplane-contrib/provider-bytebase/apis/namespaced"
)

// TestSecretReferencesExist checks that the Secret references read at runtime
// are fields of the API. Upjet silently ignores a reference it cannot find.
func TestSecretReferencesExist(t *testing.T) {
	s := runtime.NewScheme()
	for _, add := range []func(*runtime.Scheme) error{apiscluster.AddToScheme, apisnamespaced.AddToScheme} {
		if err := add(s); err != nil {
			t.Fatal(err)
		}
	}
	checked := 0
	for gvk, typ := range s.AllKnownTypes() {
		tr, ok := reflect.New(typ).Interface().(resource.Terraformed)
		if !ok {
			continue
		}
		for tfPath, path := range tr.GetConnectionDetailsMapping() {
			if strings.HasPrefix(path, "status.") {
				continue
			}
			checked++
			path = "spec.forProvider." + strings.TrimPrefix(path, "spec.forProvider.")
			if !hasField(typ, strings.Split(strings.ReplaceAll(path, "[*]", ""), ".")) {
				t.Errorf("%s: %s is read from %s, which does not exist", gvk, tfPath, path)
			}
		}
	}
	if checked == 0 {
		t.Error("no Secret references found")
	}
}

// hasField reports whether the type has the field with the given JSON path.
func hasField(typ reflect.Type, path []string) bool {
	if len(path) == 0 {
		return true
	}
	for typ.Kind() == reflect.Pointer || typ.Kind() == reflect.Slice {
		typ = typ.Elem()
	}
	if typ.Kind() != reflect.Struct {
		return false
	}
	for i := range typ.NumField() {
		tag, _, _ := strings.Cut(typ.Field(i).Tag.Get("json"), ",")
		if tag == path[0] {
			return hasField(typ.Field(i).Type, path[1:])
		}
	}
	return false
}
