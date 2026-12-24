// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ActionPlatformCatalogBundleAttributes Action bundle attributes. Property names use camel case.
type ActionPlatformCatalogBundleAttributes struct {
	// Actions in this bundle.
	Actions []map[string]interface{} `json:"actions,omitempty"`
	// Azure authorization scope.
	AzureScope *string `json:"azureScope,omitempty"`
	// Deprecation message.
	Deprecated *string `json:"deprecated,omitempty"`
	// Bundle description.
	Description *string `json:"description,omitempty"`
	// Documentation URL.
	DocumentationUrl *string `json:"documentationUrl,omitempty"`
	// Supported environments.
	Environments []string `json:"environments,omitempty"`
	// Bundle icon data.
	IconData map[string]interface{} `json:"iconData,omitempty"`
	// Integration enum name.
	Integration *string `json:"integration,omitempty"`
	// On-behalf-of authorization metadata.
	OboAuthRegistration map[string]interface{} `json:"oboAuthRegistration,omitempty"`
	// Manifest schema version.
	SchemaVersion *string `json:"schemaVersion,omitempty"`
	// Bundle tags.
	Tags []string `json:"tags,omitempty"`
	// Bundle title.
	Title *string `json:"title,omitempty"`
	// Named JSON schema definitions.
	Types map[string]interface{} `json:"types,omitempty"`
	// Bundle version.
	Version *string `json:"version,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewActionPlatformCatalogBundleAttributes instantiates a new ActionPlatformCatalogBundleAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewActionPlatformCatalogBundleAttributes() *ActionPlatformCatalogBundleAttributes {
	this := ActionPlatformCatalogBundleAttributes{}
	return &this
}

// NewActionPlatformCatalogBundleAttributesWithDefaults instantiates a new ActionPlatformCatalogBundleAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewActionPlatformCatalogBundleAttributesWithDefaults() *ActionPlatformCatalogBundleAttributes {
	this := ActionPlatformCatalogBundleAttributes{}
	return &this
}

// GetActions returns the Actions field value if set, zero value otherwise.
func (o *ActionPlatformCatalogBundleAttributes) GetActions() []map[string]interface{} {
	if o == nil || o.Actions == nil {
		var ret []map[string]interface{}
		return ret
	}
	return o.Actions
}

// GetActionsOk returns a tuple with the Actions field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformCatalogBundleAttributes) GetActionsOk() (*[]map[string]interface{}, bool) {
	if o == nil || o.Actions == nil {
		return nil, false
	}
	return &o.Actions, true
}

// HasActions returns a boolean if a field has been set.
func (o *ActionPlatformCatalogBundleAttributes) HasActions() bool {
	return o != nil && o.Actions != nil
}

// SetActions gets a reference to the given []map[string]interface{} and assigns it to the Actions field.
func (o *ActionPlatformCatalogBundleAttributes) SetActions(v []map[string]interface{}) {
	o.Actions = v
}

// GetAzureScope returns the AzureScope field value if set, zero value otherwise.
func (o *ActionPlatformCatalogBundleAttributes) GetAzureScope() string {
	if o == nil || o.AzureScope == nil {
		var ret string
		return ret
	}
	return *o.AzureScope
}

// GetAzureScopeOk returns a tuple with the AzureScope field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformCatalogBundleAttributes) GetAzureScopeOk() (*string, bool) {
	if o == nil || o.AzureScope == nil {
		return nil, false
	}
	return o.AzureScope, true
}

// HasAzureScope returns a boolean if a field has been set.
func (o *ActionPlatformCatalogBundleAttributes) HasAzureScope() bool {
	return o != nil && o.AzureScope != nil
}

// SetAzureScope gets a reference to the given string and assigns it to the AzureScope field.
func (o *ActionPlatformCatalogBundleAttributes) SetAzureScope(v string) {
	o.AzureScope = &v
}

// GetDeprecated returns the Deprecated field value if set, zero value otherwise.
func (o *ActionPlatformCatalogBundleAttributes) GetDeprecated() string {
	if o == nil || o.Deprecated == nil {
		var ret string
		return ret
	}
	return *o.Deprecated
}

// GetDeprecatedOk returns a tuple with the Deprecated field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformCatalogBundleAttributes) GetDeprecatedOk() (*string, bool) {
	if o == nil || o.Deprecated == nil {
		return nil, false
	}
	return o.Deprecated, true
}

// HasDeprecated returns a boolean if a field has been set.
func (o *ActionPlatformCatalogBundleAttributes) HasDeprecated() bool {
	return o != nil && o.Deprecated != nil
}

// SetDeprecated gets a reference to the given string and assigns it to the Deprecated field.
func (o *ActionPlatformCatalogBundleAttributes) SetDeprecated(v string) {
	o.Deprecated = &v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *ActionPlatformCatalogBundleAttributes) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformCatalogBundleAttributes) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *ActionPlatformCatalogBundleAttributes) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *ActionPlatformCatalogBundleAttributes) SetDescription(v string) {
	o.Description = &v
}

// GetDocumentationUrl returns the DocumentationUrl field value if set, zero value otherwise.
func (o *ActionPlatformCatalogBundleAttributes) GetDocumentationUrl() string {
	if o == nil || o.DocumentationUrl == nil {
		var ret string
		return ret
	}
	return *o.DocumentationUrl
}

// GetDocumentationUrlOk returns a tuple with the DocumentationUrl field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformCatalogBundleAttributes) GetDocumentationUrlOk() (*string, bool) {
	if o == nil || o.DocumentationUrl == nil {
		return nil, false
	}
	return o.DocumentationUrl, true
}

// HasDocumentationUrl returns a boolean if a field has been set.
func (o *ActionPlatformCatalogBundleAttributes) HasDocumentationUrl() bool {
	return o != nil && o.DocumentationUrl != nil
}

// SetDocumentationUrl gets a reference to the given string and assigns it to the DocumentationUrl field.
func (o *ActionPlatformCatalogBundleAttributes) SetDocumentationUrl(v string) {
	o.DocumentationUrl = &v
}

// GetEnvironments returns the Environments field value if set, zero value otherwise.
func (o *ActionPlatformCatalogBundleAttributes) GetEnvironments() []string {
	if o == nil || o.Environments == nil {
		var ret []string
		return ret
	}
	return o.Environments
}

// GetEnvironmentsOk returns a tuple with the Environments field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformCatalogBundleAttributes) GetEnvironmentsOk() (*[]string, bool) {
	if o == nil || o.Environments == nil {
		return nil, false
	}
	return &o.Environments, true
}

// HasEnvironments returns a boolean if a field has been set.
func (o *ActionPlatformCatalogBundleAttributes) HasEnvironments() bool {
	return o != nil && o.Environments != nil
}

// SetEnvironments gets a reference to the given []string and assigns it to the Environments field.
func (o *ActionPlatformCatalogBundleAttributes) SetEnvironments(v []string) {
	o.Environments = v
}

// GetIconData returns the IconData field value if set, zero value otherwise.
func (o *ActionPlatformCatalogBundleAttributes) GetIconData() map[string]interface{} {
	if o == nil || o.IconData == nil {
		var ret map[string]interface{}
		return ret
	}
	return o.IconData
}

// GetIconDataOk returns a tuple with the IconData field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformCatalogBundleAttributes) GetIconDataOk() (*map[string]interface{}, bool) {
	if o == nil || o.IconData == nil {
		return nil, false
	}
	return &o.IconData, true
}

// HasIconData returns a boolean if a field has been set.
func (o *ActionPlatformCatalogBundleAttributes) HasIconData() bool {
	return o != nil && o.IconData != nil
}

// SetIconData gets a reference to the given map[string]interface{} and assigns it to the IconData field.
func (o *ActionPlatformCatalogBundleAttributes) SetIconData(v map[string]interface{}) {
	o.IconData = v
}

// GetIntegration returns the Integration field value if set, zero value otherwise.
func (o *ActionPlatformCatalogBundleAttributes) GetIntegration() string {
	if o == nil || o.Integration == nil {
		var ret string
		return ret
	}
	return *o.Integration
}

// GetIntegrationOk returns a tuple with the Integration field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformCatalogBundleAttributes) GetIntegrationOk() (*string, bool) {
	if o == nil || o.Integration == nil {
		return nil, false
	}
	return o.Integration, true
}

// HasIntegration returns a boolean if a field has been set.
func (o *ActionPlatformCatalogBundleAttributes) HasIntegration() bool {
	return o != nil && o.Integration != nil
}

// SetIntegration gets a reference to the given string and assigns it to the Integration field.
func (o *ActionPlatformCatalogBundleAttributes) SetIntegration(v string) {
	o.Integration = &v
}

// GetOboAuthRegistration returns the OboAuthRegistration field value if set, zero value otherwise.
func (o *ActionPlatformCatalogBundleAttributes) GetOboAuthRegistration() map[string]interface{} {
	if o == nil || o.OboAuthRegistration == nil {
		var ret map[string]interface{}
		return ret
	}
	return o.OboAuthRegistration
}

// GetOboAuthRegistrationOk returns a tuple with the OboAuthRegistration field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformCatalogBundleAttributes) GetOboAuthRegistrationOk() (*map[string]interface{}, bool) {
	if o == nil || o.OboAuthRegistration == nil {
		return nil, false
	}
	return &o.OboAuthRegistration, true
}

// HasOboAuthRegistration returns a boolean if a field has been set.
func (o *ActionPlatformCatalogBundleAttributes) HasOboAuthRegistration() bool {
	return o != nil && o.OboAuthRegistration != nil
}

// SetOboAuthRegistration gets a reference to the given map[string]interface{} and assigns it to the OboAuthRegistration field.
func (o *ActionPlatformCatalogBundleAttributes) SetOboAuthRegistration(v map[string]interface{}) {
	o.OboAuthRegistration = v
}

// GetSchemaVersion returns the SchemaVersion field value if set, zero value otherwise.
func (o *ActionPlatformCatalogBundleAttributes) GetSchemaVersion() string {
	if o == nil || o.SchemaVersion == nil {
		var ret string
		return ret
	}
	return *o.SchemaVersion
}

// GetSchemaVersionOk returns a tuple with the SchemaVersion field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformCatalogBundleAttributes) GetSchemaVersionOk() (*string, bool) {
	if o == nil || o.SchemaVersion == nil {
		return nil, false
	}
	return o.SchemaVersion, true
}

// HasSchemaVersion returns a boolean if a field has been set.
func (o *ActionPlatformCatalogBundleAttributes) HasSchemaVersion() bool {
	return o != nil && o.SchemaVersion != nil
}

// SetSchemaVersion gets a reference to the given string and assigns it to the SchemaVersion field.
func (o *ActionPlatformCatalogBundleAttributes) SetSchemaVersion(v string) {
	o.SchemaVersion = &v
}

// GetTags returns the Tags field value if set, zero value otherwise.
func (o *ActionPlatformCatalogBundleAttributes) GetTags() []string {
	if o == nil || o.Tags == nil {
		var ret []string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformCatalogBundleAttributes) GetTagsOk() (*[]string, bool) {
	if o == nil || o.Tags == nil {
		return nil, false
	}
	return &o.Tags, true
}

// HasTags returns a boolean if a field has been set.
func (o *ActionPlatformCatalogBundleAttributes) HasTags() bool {
	return o != nil && o.Tags != nil
}

// SetTags gets a reference to the given []string and assigns it to the Tags field.
func (o *ActionPlatformCatalogBundleAttributes) SetTags(v []string) {
	o.Tags = v
}

// GetTitle returns the Title field value if set, zero value otherwise.
func (o *ActionPlatformCatalogBundleAttributes) GetTitle() string {
	if o == nil || o.Title == nil {
		var ret string
		return ret
	}
	return *o.Title
}

// GetTitleOk returns a tuple with the Title field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformCatalogBundleAttributes) GetTitleOk() (*string, bool) {
	if o == nil || o.Title == nil {
		return nil, false
	}
	return o.Title, true
}

// HasTitle returns a boolean if a field has been set.
func (o *ActionPlatformCatalogBundleAttributes) HasTitle() bool {
	return o != nil && o.Title != nil
}

// SetTitle gets a reference to the given string and assigns it to the Title field.
func (o *ActionPlatformCatalogBundleAttributes) SetTitle(v string) {
	o.Title = &v
}

// GetTypes returns the Types field value if set, zero value otherwise.
func (o *ActionPlatformCatalogBundleAttributes) GetTypes() map[string]interface{} {
	if o == nil || o.Types == nil {
		var ret map[string]interface{}
		return ret
	}
	return o.Types
}

// GetTypesOk returns a tuple with the Types field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformCatalogBundleAttributes) GetTypesOk() (*map[string]interface{}, bool) {
	if o == nil || o.Types == nil {
		return nil, false
	}
	return &o.Types, true
}

// HasTypes returns a boolean if a field has been set.
func (o *ActionPlatformCatalogBundleAttributes) HasTypes() bool {
	return o != nil && o.Types != nil
}

// SetTypes gets a reference to the given map[string]interface{} and assigns it to the Types field.
func (o *ActionPlatformCatalogBundleAttributes) SetTypes(v map[string]interface{}) {
	o.Types = v
}

// GetVersion returns the Version field value if set, zero value otherwise.
func (o *ActionPlatformCatalogBundleAttributes) GetVersion() string {
	if o == nil || o.Version == nil {
		var ret string
		return ret
	}
	return *o.Version
}

// GetVersionOk returns a tuple with the Version field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformCatalogBundleAttributes) GetVersionOk() (*string, bool) {
	if o == nil || o.Version == nil {
		return nil, false
	}
	return o.Version, true
}

// HasVersion returns a boolean if a field has been set.
func (o *ActionPlatformCatalogBundleAttributes) HasVersion() bool {
	return o != nil && o.Version != nil
}

// SetVersion gets a reference to the given string and assigns it to the Version field.
func (o *ActionPlatformCatalogBundleAttributes) SetVersion(v string) {
	o.Version = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ActionPlatformCatalogBundleAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Actions != nil {
		toSerialize["actions"] = o.Actions
	}
	if o.AzureScope != nil {
		toSerialize["azureScope"] = o.AzureScope
	}
	if o.Deprecated != nil {
		toSerialize["deprecated"] = o.Deprecated
	}
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}
	if o.DocumentationUrl != nil {
		toSerialize["documentationUrl"] = o.DocumentationUrl
	}
	if o.Environments != nil {
		toSerialize["environments"] = o.Environments
	}
	if o.IconData != nil {
		toSerialize["iconData"] = o.IconData
	}
	if o.Integration != nil {
		toSerialize["integration"] = o.Integration
	}
	if o.OboAuthRegistration != nil {
		toSerialize["oboAuthRegistration"] = o.OboAuthRegistration
	}
	if o.SchemaVersion != nil {
		toSerialize["schemaVersion"] = o.SchemaVersion
	}
	if o.Tags != nil {
		toSerialize["tags"] = o.Tags
	}
	if o.Title != nil {
		toSerialize["title"] = o.Title
	}
	if o.Types != nil {
		toSerialize["types"] = o.Types
	}
	if o.Version != nil {
		toSerialize["version"] = o.Version
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ActionPlatformCatalogBundleAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Actions             []map[string]interface{} `json:"actions,omitempty"`
		AzureScope          *string                  `json:"azureScope,omitempty"`
		Deprecated          *string                  `json:"deprecated,omitempty"`
		Description         *string                  `json:"description,omitempty"`
		DocumentationUrl    *string                  `json:"documentationUrl,omitempty"`
		Environments        []string                 `json:"environments,omitempty"`
		IconData            map[string]interface{}   `json:"iconData,omitempty"`
		Integration         *string                  `json:"integration,omitempty"`
		OboAuthRegistration map[string]interface{}   `json:"oboAuthRegistration,omitempty"`
		SchemaVersion       *string                  `json:"schemaVersion,omitempty"`
		Tags                []string                 `json:"tags,omitempty"`
		Title               *string                  `json:"title,omitempty"`
		Types               map[string]interface{}   `json:"types,omitempty"`
		Version             *string                  `json:"version,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"actions", "azureScope", "deprecated", "description", "documentationUrl", "environments", "iconData", "integration", "oboAuthRegistration", "schemaVersion", "tags", "title", "types", "version"})
	} else {
		return err
	}
	o.Actions = all.Actions
	o.AzureScope = all.AzureScope
	o.Deprecated = all.Deprecated
	o.Description = all.Description
	o.DocumentationUrl = all.DocumentationUrl
	o.Environments = all.Environments
	o.IconData = all.IconData
	o.Integration = all.Integration
	o.OboAuthRegistration = all.OboAuthRegistration
	o.SchemaVersion = all.SchemaVersion
	o.Tags = all.Tags
	o.Title = all.Title
	o.Types = all.Types
	o.Version = all.Version

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
