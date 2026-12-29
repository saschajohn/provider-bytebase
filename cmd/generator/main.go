package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/crossplane/upjet/v2/pkg/pipeline"

	"github.com/crossplane-contrib/provider-bytebase/config"
)

func main() {
	if len(os.Args) < 2 || os.Args[1] == "" {
		panic("root directory is required to be given as argument")
	}
	rootDir := os.Args[1]
	absRootDir, err := filepath.Abs(rootDir)
	if err != nil {
		panic(fmt.Sprintf("cannot calculate the absolute path with %s", rootDir))
	}
	p := config.GetProvider()
	pipeline.Run(p, config.GetProviderNamespaced(), absRootDir)
	if err := writeResourceList(filepath.Join(absRootDir, "config", "generated.lst"), slices.Sorted(maps.Keys(p.Resources))); err != nil {
		panic(fmt.Sprintf("cannot write the list of generated resources: %v", err))
	}
}

// writeResourceList writes the names of the generated Terraform resources,
// which "make schema-version-diff" compares between provider versions.
func writeResourceList(path string, names []string) error {
	b, err := json.MarshalIndent(names, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o600) //nolint:gosec // The path is given by the developer.
}
