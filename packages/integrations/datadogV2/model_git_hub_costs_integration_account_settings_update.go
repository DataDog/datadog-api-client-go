// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// GitHubCostsIntegrationAccountSettingsUpdate Settings for updating the GitHub Costs integration account. Only the provided fields are changed.
type GitHubCostsIntegrationAccountSettingsUpdate struct {
	// Slug of the GitHub enterprise, as in `https://github.com/enterprises/<enterprise-name>`, or login of a GitHub organization, as in `https://github.com/<organization-name>`. An enterprise covers every organization it owns. Connecting both an enterprise and one of its organizations counts that organization's costs twice. The token in `authentication` must match: classic for an enterprise, fine-grained for an organization.
	EnterpriseName *string `json:"enterprise_name,omitempty"`
	// Comma-separated list of custom tags for this GitHub Costs account.
	Tags *string `json:"tags,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewGitHubCostsIntegrationAccountSettingsUpdate instantiates a new GitHubCostsIntegrationAccountSettingsUpdate object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGitHubCostsIntegrationAccountSettingsUpdate() *GitHubCostsIntegrationAccountSettingsUpdate {
	this := GitHubCostsIntegrationAccountSettingsUpdate{}
	return &this
}

// NewGitHubCostsIntegrationAccountSettingsUpdateWithDefaults instantiates a new GitHubCostsIntegrationAccountSettingsUpdate object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGitHubCostsIntegrationAccountSettingsUpdateWithDefaults() *GitHubCostsIntegrationAccountSettingsUpdate {
	this := GitHubCostsIntegrationAccountSettingsUpdate{}
	return &this
}

// GetEnterpriseName returns the EnterpriseName field value if set, zero value otherwise.
func (o *GitHubCostsIntegrationAccountSettingsUpdate) GetEnterpriseName() string {
	if o == nil || o.EnterpriseName == nil {
		var ret string
		return ret
	}
	return *o.EnterpriseName
}

// GetEnterpriseNameOk returns a tuple with the EnterpriseName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GitHubCostsIntegrationAccountSettingsUpdate) GetEnterpriseNameOk() (*string, bool) {
	if o == nil || o.EnterpriseName == nil {
		return nil, false
	}
	return o.EnterpriseName, true
}

// HasEnterpriseName returns a boolean if a field has been set.
func (o *GitHubCostsIntegrationAccountSettingsUpdate) HasEnterpriseName() bool {
	return o != nil && o.EnterpriseName != nil
}

// SetEnterpriseName gets a reference to the given string and assigns it to the EnterpriseName field.
func (o *GitHubCostsIntegrationAccountSettingsUpdate) SetEnterpriseName(v string) {
	o.EnterpriseName = &v
}

// GetTags returns the Tags field value if set, zero value otherwise.
func (o *GitHubCostsIntegrationAccountSettingsUpdate) GetTags() string {
	if o == nil || o.Tags == nil {
		var ret string
		return ret
	}
	return *o.Tags
}

// GetTagsOk returns a tuple with the Tags field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GitHubCostsIntegrationAccountSettingsUpdate) GetTagsOk() (*string, bool) {
	if o == nil || o.Tags == nil {
		return nil, false
	}
	return o.Tags, true
}

// HasTags returns a boolean if a field has been set.
func (o *GitHubCostsIntegrationAccountSettingsUpdate) HasTags() bool {
	return o != nil && o.Tags != nil
}

// SetTags gets a reference to the given string and assigns it to the Tags field.
func (o *GitHubCostsIntegrationAccountSettingsUpdate) SetTags(v string) {
	o.Tags = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o GitHubCostsIntegrationAccountSettingsUpdate) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.EnterpriseName != nil {
		toSerialize["enterprise_name"] = o.EnterpriseName
	}
	if o.Tags != nil {
		toSerialize["tags"] = o.Tags
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GitHubCostsIntegrationAccountSettingsUpdate) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		EnterpriseName *string `json:"enterprise_name,omitempty"`
		Tags           *string `json:"tags,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	o.EnterpriseName = all.EnterpriseName
	o.Tags = all.Tags

	return nil
}
