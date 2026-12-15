// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// SecurityIaCCustomRulePlatform The IaC (Infrastructure as Code) platform of the files that the rule scans.
// - `ansible`: Ansible playbooks.
// - `cicd`: GitHub Actions workflows.
// - `cloudformation`: AWS CloudFormation templates.
// - `docker_compose`: Docker Compose files.
// - `dockerfile`: Dockerfiles.
// - `kubernetes`: Kubernetes manifests.
// - `terraform`: Terraform configuration files.
//
// List operations filter on it with `filter[platform]=terraform`.
type SecurityIaCCustomRulePlatform string

// List of SecurityIaCCustomRulePlatform.
const (
	SECURITYIACCUSTOMRULEPLATFORM_ANSIBLE        SecurityIaCCustomRulePlatform = "ansible"
	SECURITYIACCUSTOMRULEPLATFORM_CICD           SecurityIaCCustomRulePlatform = "cicd"
	SECURITYIACCUSTOMRULEPLATFORM_CLOUDFORMATION SecurityIaCCustomRulePlatform = "cloudformation"
	SECURITYIACCUSTOMRULEPLATFORM_DOCKER_COMPOSE SecurityIaCCustomRulePlatform = "docker_compose"
	SECURITYIACCUSTOMRULEPLATFORM_DOCKERFILE     SecurityIaCCustomRulePlatform = "dockerfile"
	SECURITYIACCUSTOMRULEPLATFORM_KUBERNETES     SecurityIaCCustomRulePlatform = "kubernetes"
	SECURITYIACCUSTOMRULEPLATFORM_TERRAFORM      SecurityIaCCustomRulePlatform = "terraform"
)

var allowedSecurityIaCCustomRulePlatformEnumValues = []SecurityIaCCustomRulePlatform{
	SECURITYIACCUSTOMRULEPLATFORM_ANSIBLE,
	SECURITYIACCUSTOMRULEPLATFORM_CICD,
	SECURITYIACCUSTOMRULEPLATFORM_CLOUDFORMATION,
	SECURITYIACCUSTOMRULEPLATFORM_DOCKER_COMPOSE,
	SECURITYIACCUSTOMRULEPLATFORM_DOCKERFILE,
	SECURITYIACCUSTOMRULEPLATFORM_KUBERNETES,
	SECURITYIACCUSTOMRULEPLATFORM_TERRAFORM,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityIaCCustomRulePlatform) GetAllowedValues() []SecurityIaCCustomRulePlatform {
	return allowedSecurityIaCCustomRulePlatformEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityIaCCustomRulePlatform) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityIaCCustomRulePlatform(value)
	return nil
}

// NewSecurityIaCCustomRulePlatformFromValue returns a pointer to a valid SecurityIaCCustomRulePlatform
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityIaCCustomRulePlatformFromValue(v string) (*SecurityIaCCustomRulePlatform, error) {
	ev := SecurityIaCCustomRulePlatform(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityIaCCustomRulePlatform: valid values are %v", v, allowedSecurityIaCCustomRulePlatformEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityIaCCustomRulePlatform) IsValid() bool {
	for _, existing := range allowedSecurityIaCCustomRulePlatformEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityIaCCustomRulePlatform value.
func (v SecurityIaCCustomRulePlatform) Ptr() *SecurityIaCCustomRulePlatform {
	return &v
}
