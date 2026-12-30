package config

import (
	// Note(turkenh): we are importing this to embed provider schema document
	_ "embed"

	"github.com/bytebase/terraform-provider-bytebase/provider"
	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
	"github.com/crossplane/upjet/v2/pkg/types/name"

	"github.com/crossplane-contrib/provider-bytebase/config/environment"
	"github.com/crossplane-contrib/provider-bytebase/config/iam"
	"github.com/crossplane-contrib/provider-bytebase/config/instance"
	"github.com/crossplane-contrib/provider-bytebase/config/policy"
	"github.com/crossplane-contrib/provider-bytebase/config/project"
	"github.com/crossplane-contrib/provider-bytebase/config/workspace"
)

const (
	resourcePrefix = "bytebase"
	modulePath     = "github.com/crossplane-contrib/provider-bytebase"
)

//go:embed schema.json
var providerSchema string

//go:embed provider-metadata.yaml
var providerMetadata string

func init() {
	// Upjet derives the names of Secret references twice. With the acronym CA,
	// ssl_ca became sslcaSecretRef in the CRD, but sslCaSecretRef at runtime, so
	// that the reference was ignored.
	name.AddAcronym("ca", "Ca")
}

// GetProvider returns the configuration of the cluster-scoped resources.
func GetProvider() *ujconfig.Provider {
	return newProvider("bytebase.crossplane.io")
}

// GetProviderNamespaced returns the configuration of the namespaced resources.
func GetProviderNamespaced() *ujconfig.Provider {
	return newProvider("bytebase.m.crossplane.io",
		ujconfig.WithExampleManifestConfiguration(ujconfig.ExampleManifestConfiguration{
			ManagedResourceNamespace: "crossplane-system",
		}))
}

// newProvider builds a provider configuration. The resources are configured
// identically for both scopes. Cross-resource references are declared with
// Terraform resource names, which upjet resolves to the types of the same
// scope.
func newProvider(rootGroup string, opts ...ujconfig.ProviderOption) *ujconfig.Provider {
	pc := ujconfig.NewProvider([]byte(providerSchema), resourcePrefix, modulePath, []byte(providerMetadata),
		append([]ujconfig.ProviderOption{
			ujconfig.WithRootGroup(rootGroup),
			ujconfig.WithIncludeList(includeList(CLIReconciledExternalNameConfigs)),
			ujconfig.WithTerraformPluginSDKIncludeList(includeList(SDKReconciledExternalNameConfigs)),
			ujconfig.WithTerraformProvider(provider.NewProvider()),
			ujconfig.WithFeaturesPackage("internal/features"),
			ujconfig.WithDefaultResourceOptions(ExternalNameConfigurations()),
			// Generate blocks with at most one item as objects, not as lists.
			ujconfig.WithSchemaTraversers(&ujconfig.SingletonListEmbedder{}),
		}, opts...)...)

	for _, r := range pc.Resources {
		// Convert the embedded objects to and from singleton lists at runtime.
		if len(r.CRDListConversionPaths()) > 0 {
			r.TerraformConversions = append(r.TerraformConversions, ujconfig.NewTFSingletonConversion())
		}
	}

	for _, configure := range []func(provider *ujconfig.Provider){
		environment.Configure,
		iam.Configure,
		instance.Configure,
		policy.Configure,
		project.Configure,
		workspace.Configure,
	} {
		configure(pc)
	}

	pc.ConfigureResources()
	return pc
}
