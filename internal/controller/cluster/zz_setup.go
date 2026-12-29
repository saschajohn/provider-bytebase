// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	environment "github.com/crossplane-contrib/provider-bytebase/internal/controller/cluster/environment/environment"
	group "github.com/crossplane-contrib/provider-bytebase/internal/controller/cluster/iam/group"
	iampolicy "github.com/crossplane-contrib/provider-bytebase/internal/controller/cluster/iam/iampolicy"
	identityprovider "github.com/crossplane-contrib/provider-bytebase/internal/controller/cluster/iam/identityprovider"
	role "github.com/crossplane-contrib/provider-bytebase/internal/controller/cluster/iam/role"
	serviceaccount "github.com/crossplane-contrib/provider-bytebase/internal/controller/cluster/iam/serviceaccount"
	user "github.com/crossplane-contrib/provider-bytebase/internal/controller/cluster/iam/user"
	workloadidentity "github.com/crossplane-contrib/provider-bytebase/internal/controller/cluster/iam/workloadidentity"
	database "github.com/crossplane-contrib/provider-bytebase/internal/controller/cluster/instance/database"
	instance "github.com/crossplane-contrib/provider-bytebase/internal/controller/cluster/instance/instance"
	policy "github.com/crossplane-contrib/provider-bytebase/internal/controller/cluster/policy/policy"
	reviewconfig "github.com/crossplane-contrib/provider-bytebase/internal/controller/cluster/policy/reviewconfig"
	databasegroup "github.com/crossplane-contrib/provider-bytebase/internal/controller/cluster/project/databasegroup"
	project "github.com/crossplane-contrib/provider-bytebase/internal/controller/cluster/project/project"
	providerconfig "github.com/crossplane-contrib/provider-bytebase/internal/controller/cluster/providerconfig"
	setting "github.com/crossplane-contrib/provider-bytebase/internal/controller/cluster/workspace/setting"
	workspace "github.com/crossplane-contrib/provider-bytebase/internal/controller/cluster/workspace/workspace"
)

// Setup creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		environment.Setup,
		group.Setup,
		iampolicy.Setup,
		identityprovider.Setup,
		role.Setup,
		serviceaccount.Setup,
		user.Setup,
		workloadidentity.Setup,
		database.Setup,
		instance.Setup,
		policy.Setup,
		reviewconfig.Setup,
		databasegroup.Setup,
		project.Setup,
		providerconfig.Setup,
		setting.Setup,
		workspace.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated creates all controllers with the supplied logger and adds them to
// the supplied manager gated.
func SetupGated(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		environment.SetupGated,
		group.SetupGated,
		iampolicy.SetupGated,
		identityprovider.SetupGated,
		role.SetupGated,
		serviceaccount.SetupGated,
		user.SetupGated,
		workloadidentity.SetupGated,
		database.SetupGated,
		instance.SetupGated,
		policy.SetupGated,
		reviewconfig.SetupGated,
		databasegroup.SetupGated,
		project.SetupGated,
		providerconfig.SetupGated,
		setting.SetupGated,
		workspace.SetupGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupWebhookWithManager registers conversion webhooks for all resource kinds in the group.
func SetupWebhookWithManager(mgr ctrl.Manager) error {
	for _, setup := range []func(ctrl.Manager) error{
		environment.SetupWebhookWithManager,
		group.SetupWebhookWithManager,
		iampolicy.SetupWebhookWithManager,
		identityprovider.SetupWebhookWithManager,
		role.SetupWebhookWithManager,
		serviceaccount.SetupWebhookWithManager,
		user.SetupWebhookWithManager,
		workloadidentity.SetupWebhookWithManager,
		database.SetupWebhookWithManager,
		instance.SetupWebhookWithManager,
		policy.SetupWebhookWithManager,
		reviewconfig.SetupWebhookWithManager,
		databasegroup.SetupWebhookWithManager,
		project.SetupWebhookWithManager,
		providerconfig.SetupWebhookWithManager,
		setting.SetupWebhookWithManager,
		workspace.SetupWebhookWithManager,
	} {
		if err := setup(mgr); err != nil {
			return err
		}
	}
	return nil
}
