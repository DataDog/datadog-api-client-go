// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// SecurityIaCCustomRuleStoredPlatform The IaC (Infrastructure as Code) platform of the files that the rule scans, as stored.
// Rules created outside this API can have a platform that custom rules don't support.
// Scans don't run these rules, and create, update, and validate requests don't accept that platform.
// - `ansible`: Ansible playbooks.
// - `azure_resource_manager`: Azure Resource Manager templates. Custom rules don't support it.
// - `buildah`: Buildah files. Custom rules don't support it.
// - `cicd`: GitHub Actions workflows.
// - `cloudformation`: AWS CloudFormation templates.
// - `common`: Rules that aren't specific to one platform. Custom rules don't support it.
// - `crossplane`: Crossplane manifests. Custom rules don't support it.
// - `docker_compose`: Docker Compose files.
// - `dockerfile`: Dockerfiles.
// - `google_deployment_manager`: Google Cloud Deployment Manager templates. Custom rules don't support it.
// - `grpc`: gRPC Protocol Buffers definitions. Custom rules don't support it.
// - `knative`: Knative manifests. Custom rules don't support it.
// - `kubernetes`: Kubernetes manifests.
// - `openapi`: OpenAPI definitions. Custom rules don't support it.
// - `pulumi`: Pulumi programs. Custom rules don't support it.
// - `serverless_fw`: Serverless Framework files. Custom rules don't support it.
// - `terraform`: Terraform configuration files.
type SecurityIaCCustomRuleStoredPlatform string

// List of SecurityIaCCustomRuleStoredPlatform.
const (
	SECURITYIACCUSTOMRULESTOREDPLATFORM_ANSIBLE                   SecurityIaCCustomRuleStoredPlatform = "ansible"
	SECURITYIACCUSTOMRULESTOREDPLATFORM_AZURE_RESOURCE_MANAGER    SecurityIaCCustomRuleStoredPlatform = "azure_resource_manager"
	SECURITYIACCUSTOMRULESTOREDPLATFORM_BUILDAH                   SecurityIaCCustomRuleStoredPlatform = "buildah"
	SECURITYIACCUSTOMRULESTOREDPLATFORM_CICD                      SecurityIaCCustomRuleStoredPlatform = "cicd"
	SECURITYIACCUSTOMRULESTOREDPLATFORM_CLOUDFORMATION            SecurityIaCCustomRuleStoredPlatform = "cloudformation"
	SECURITYIACCUSTOMRULESTOREDPLATFORM_COMMON                    SecurityIaCCustomRuleStoredPlatform = "common"
	SECURITYIACCUSTOMRULESTOREDPLATFORM_CROSSPLANE                SecurityIaCCustomRuleStoredPlatform = "crossplane"
	SECURITYIACCUSTOMRULESTOREDPLATFORM_DOCKER_COMPOSE            SecurityIaCCustomRuleStoredPlatform = "docker_compose"
	SECURITYIACCUSTOMRULESTOREDPLATFORM_DOCKERFILE                SecurityIaCCustomRuleStoredPlatform = "dockerfile"
	SECURITYIACCUSTOMRULESTOREDPLATFORM_GOOGLE_DEPLOYMENT_MANAGER SecurityIaCCustomRuleStoredPlatform = "google_deployment_manager"
	SECURITYIACCUSTOMRULESTOREDPLATFORM_GRPC                      SecurityIaCCustomRuleStoredPlatform = "grpc"
	SECURITYIACCUSTOMRULESTOREDPLATFORM_KNATIVE                   SecurityIaCCustomRuleStoredPlatform = "knative"
	SECURITYIACCUSTOMRULESTOREDPLATFORM_KUBERNETES                SecurityIaCCustomRuleStoredPlatform = "kubernetes"
	SECURITYIACCUSTOMRULESTOREDPLATFORM_OPENAPI                   SecurityIaCCustomRuleStoredPlatform = "openapi"
	SECURITYIACCUSTOMRULESTOREDPLATFORM_PULUMI                    SecurityIaCCustomRuleStoredPlatform = "pulumi"
	SECURITYIACCUSTOMRULESTOREDPLATFORM_SERVERLESS_FW             SecurityIaCCustomRuleStoredPlatform = "serverless_fw"
	SECURITYIACCUSTOMRULESTOREDPLATFORM_TERRAFORM                 SecurityIaCCustomRuleStoredPlatform = "terraform"
)

var allowedSecurityIaCCustomRuleStoredPlatformEnumValues = []SecurityIaCCustomRuleStoredPlatform{
	SECURITYIACCUSTOMRULESTOREDPLATFORM_ANSIBLE,
	SECURITYIACCUSTOMRULESTOREDPLATFORM_AZURE_RESOURCE_MANAGER,
	SECURITYIACCUSTOMRULESTOREDPLATFORM_BUILDAH,
	SECURITYIACCUSTOMRULESTOREDPLATFORM_CICD,
	SECURITYIACCUSTOMRULESTOREDPLATFORM_CLOUDFORMATION,
	SECURITYIACCUSTOMRULESTOREDPLATFORM_COMMON,
	SECURITYIACCUSTOMRULESTOREDPLATFORM_CROSSPLANE,
	SECURITYIACCUSTOMRULESTOREDPLATFORM_DOCKER_COMPOSE,
	SECURITYIACCUSTOMRULESTOREDPLATFORM_DOCKERFILE,
	SECURITYIACCUSTOMRULESTOREDPLATFORM_GOOGLE_DEPLOYMENT_MANAGER,
	SECURITYIACCUSTOMRULESTOREDPLATFORM_GRPC,
	SECURITYIACCUSTOMRULESTOREDPLATFORM_KNATIVE,
	SECURITYIACCUSTOMRULESTOREDPLATFORM_KUBERNETES,
	SECURITYIACCUSTOMRULESTOREDPLATFORM_OPENAPI,
	SECURITYIACCUSTOMRULESTOREDPLATFORM_PULUMI,
	SECURITYIACCUSTOMRULESTOREDPLATFORM_SERVERLESS_FW,
	SECURITYIACCUSTOMRULESTOREDPLATFORM_TERRAFORM,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityIaCCustomRuleStoredPlatform) GetAllowedValues() []SecurityIaCCustomRuleStoredPlatform {
	return allowedSecurityIaCCustomRuleStoredPlatformEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityIaCCustomRuleStoredPlatform) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityIaCCustomRuleStoredPlatform(value)
	return nil
}

// NewSecurityIaCCustomRuleStoredPlatformFromValue returns a pointer to a valid SecurityIaCCustomRuleStoredPlatform
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityIaCCustomRuleStoredPlatformFromValue(v string) (*SecurityIaCCustomRuleStoredPlatform, error) {
	ev := SecurityIaCCustomRuleStoredPlatform(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityIaCCustomRuleStoredPlatform: valid values are %v", v, allowedSecurityIaCCustomRuleStoredPlatformEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityIaCCustomRuleStoredPlatform) IsValid() bool {
	for _, existing := range allowedSecurityIaCCustomRuleStoredPlatformEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityIaCCustomRuleStoredPlatform value.
func (v SecurityIaCCustomRuleStoredPlatform) Ptr() *SecurityIaCCustomRuleStoredPlatform {
	return &v
}
