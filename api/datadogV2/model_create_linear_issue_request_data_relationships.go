// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CreateLinearIssueRequestDataRelationships Relationships of the Linear issue to create.
type CreateLinearIssueRequestDataRelationships struct {
	// A list of security findings.
	Findings Findings `json:"findings"`
	// Work Management integration template.
	IntegrationTemplate *CaseManagementIntegrationTemplate `json:"integration_template,omitempty"`
	// Work Management project.
	Project *CaseManagementProject `json:"project,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewCreateLinearIssueRequestDataRelationships instantiates a new CreateLinearIssueRequestDataRelationships object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCreateLinearIssueRequestDataRelationships(findings Findings) *CreateLinearIssueRequestDataRelationships {
	this := CreateLinearIssueRequestDataRelationships{}
	this.Findings = findings
	return &this
}

// NewCreateLinearIssueRequestDataRelationshipsWithDefaults instantiates a new CreateLinearIssueRequestDataRelationships object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCreateLinearIssueRequestDataRelationshipsWithDefaults() *CreateLinearIssueRequestDataRelationships {
	this := CreateLinearIssueRequestDataRelationships{}
	return &this
}

// GetFindings returns the Findings field value.
func (o *CreateLinearIssueRequestDataRelationships) GetFindings() Findings {
	if o == nil {
		var ret Findings
		return ret
	}
	return o.Findings
}

// GetFindingsOk returns a tuple with the Findings field value
// and a boolean to check if the value has been set.
func (o *CreateLinearIssueRequestDataRelationships) GetFindingsOk() (*Findings, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Findings, true
}

// SetFindings sets field value.
func (o *CreateLinearIssueRequestDataRelationships) SetFindings(v Findings) {
	o.Findings = v
}

// GetIntegrationTemplate returns the IntegrationTemplate field value if set, zero value otherwise.
func (o *CreateLinearIssueRequestDataRelationships) GetIntegrationTemplate() CaseManagementIntegrationTemplate {
	if o == nil || o.IntegrationTemplate == nil {
		var ret CaseManagementIntegrationTemplate
		return ret
	}
	return *o.IntegrationTemplate
}

// GetIntegrationTemplateOk returns a tuple with the IntegrationTemplate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateLinearIssueRequestDataRelationships) GetIntegrationTemplateOk() (*CaseManagementIntegrationTemplate, bool) {
	if o == nil || o.IntegrationTemplate == nil {
		return nil, false
	}
	return o.IntegrationTemplate, true
}

// HasIntegrationTemplate returns a boolean if a field has been set.
func (o *CreateLinearIssueRequestDataRelationships) HasIntegrationTemplate() bool {
	return o != nil && o.IntegrationTemplate != nil
}

// SetIntegrationTemplate gets a reference to the given CaseManagementIntegrationTemplate and assigns it to the IntegrationTemplate field.
func (o *CreateLinearIssueRequestDataRelationships) SetIntegrationTemplate(v CaseManagementIntegrationTemplate) {
	o.IntegrationTemplate = &v
}

// GetProject returns the Project field value if set, zero value otherwise.
func (o *CreateLinearIssueRequestDataRelationships) GetProject() CaseManagementProject {
	if o == nil || o.Project == nil {
		var ret CaseManagementProject
		return ret
	}
	return *o.Project
}

// GetProjectOk returns a tuple with the Project field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateLinearIssueRequestDataRelationships) GetProjectOk() (*CaseManagementProject, bool) {
	if o == nil || o.Project == nil {
		return nil, false
	}
	return o.Project, true
}

// HasProject returns a boolean if a field has been set.
func (o *CreateLinearIssueRequestDataRelationships) HasProject() bool {
	return o != nil && o.Project != nil
}

// SetProject gets a reference to the given CaseManagementProject and assigns it to the Project field.
func (o *CreateLinearIssueRequestDataRelationships) SetProject(v CaseManagementProject) {
	o.Project = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o CreateLinearIssueRequestDataRelationships) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["findings"] = o.Findings
	if o.IntegrationTemplate != nil {
		toSerialize["integration_template"] = o.IntegrationTemplate
	}
	if o.Project != nil {
		toSerialize["project"] = o.Project
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *CreateLinearIssueRequestDataRelationships) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Findings            *Findings                          `json:"findings"`
		IntegrationTemplate *CaseManagementIntegrationTemplate `json:"integration_template,omitempty"`
		Project             *CaseManagementProject             `json:"project,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Findings == nil {
		return fmt.Errorf("required field findings missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"findings", "integration_template", "project"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Findings.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Findings = *all.Findings
	if all.IntegrationTemplate != nil && all.IntegrationTemplate.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.IntegrationTemplate = all.IntegrationTemplate
	if all.Project != nil && all.Project.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Project = all.Project

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
