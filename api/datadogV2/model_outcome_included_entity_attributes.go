// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// OutcomeIncludedEntityAttributes Attributes of an entity.
type OutcomeIncludedEntityAttributes struct {
	// The API version of the entity definition.
	DefinitionApiVersion *string `json:"definition_api_version,omitempty"`
	// How the entity definition was ingested.
	DefinitionIngestionSource *string `json:"definition_ingestion_source,omitempty"`
	// The display name of the entity.
	DisplayName *string `json:"display_name,omitempty"`
	// The kind of the entity.
	Kind *string `json:"kind,omitempty"`
	// The languages of the entity.
	Languages []string `json:"languages,omitempty"`
	// The lifecycle of the entity.
	Lifecycle *string `json:"lifecycle,omitempty"`
	// The name of the entity.
	Name *string `json:"name,omitempty"`
	// The namespace of the entity.
	Namespace *string `json:"namespace,omitempty"`
	// The team that owns the entity.
	Owner *string `json:"owner,omitempty"`
	// The tags of the entity.
	Tags []string `json:"tags,omitempty"`
	// The tier of the entity.
	Tier *string `json:"tier,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewOutcomeIncludedEntityAttributes instantiates a new OutcomeIncludedEntityAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewOutcomeIncludedEntityAttributes() *OutcomeIncludedEntityAttributes {
	this := OutcomeIncludedEntityAttributes{}
	return &this
}

// NewOutcomeIncludedEntityAttributesWithDefaults instantiates a new OutcomeIncludedEntityAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewOutcomeIncludedEntityAttributesWithDefaults() *OutcomeIncludedEntityAttributes {
	this := OutcomeIncludedEntityAttributes{}
	return &this
}

// GetDefinitionApiVersion returns the DefinitionApiVersion field value if set, zero value otherwise.
func (o *OutcomeIncludedEntityAttributes) GetDefinitionApiVersion() string {
	if o == nil || o.DefinitionApiVersion == nil {
		var ret string
		return ret
	}
	return *o.DefinitionApiVersion
}

// GetDefinitionApiVersionOk returns a tuple with the DefinitionApiVersion field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OutcomeIncludedEntityAttributes) GetDefinitionApiVersionOk() (*string, bool) {
	if o == nil || o.DefinitionApiVersion == nil {
		return nil, false
	}
	return o.DefinitionApiVersion, true
}

// HasDefinitionApiVersion returns a boolean if a field has been set.
func (o *OutcomeIncludedEntityAttributes) HasDefinitionApiVersion() bool {
	return o != nil && o.DefinitionApiVersion != nil
}

// SetDefinitionApiVersion gets a reference to the given string and assigns it to the DefinitionApiVersion field.
func (o *OutcomeIncludedEntityAttributes) SetDefinitionApiVersion(v string) {
	o.DefinitionApiVersion = &v
}

// GetDefinitionIngestionSource returns the DefinitionIngestionSource field value if set, zero value otherwise.
func (o *OutcomeIncludedEntityAttributes) GetDefinitionIngestionSource() string {
	if o == nil || o.DefinitionIngestionSource == nil {
		var ret string
		return ret
	}
	return *o.DefinitionIngestionSource
}

// GetDefinitionIngestionSourceOk returns a tuple with the DefinitionIngestionSource field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OutcomeIncludedEntityAttributes) GetDefinitionIngestionSourceOk() (*string, bool) {
	if o == nil || o.DefinitionIngestionSource == nil {
		return nil, false
	}
	return o.DefinitionIngestionSource, true
}

// HasDefinitionIngestionSource returns a boolean if a field has been set.
func (o *OutcomeIncludedEntityAttributes) HasDefinitionIngestionSource() bool {
	return o != nil && o.DefinitionIngestionSource != nil
}

// SetDefinitionIngestionSource gets a reference to the given string and assigns it to the DefinitionIngestionSource field.
func (o *OutcomeIncludedEntityAttributes) SetDefinitionIngestionSource(v string) {
	o.DefinitionIngestionSource = &v
}

// GetDisplayName returns the DisplayName field value if set, zero value otherwise.
func (o *OutcomeIncludedEntityAttributes) GetDisplayName() string {
	if o == nil || o.DisplayName == nil {
		var ret string
		return ret
	}
	return *o.DisplayName
}

// GetDisplayNameOk returns a tuple with the DisplayName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OutcomeIncludedEntityAttributes) GetDisplayNameOk() (*string, bool) {
	if o == nil || o.DisplayName == nil {
		return nil, false
	}
	return o.DisplayName, true
}

// HasDisplayName returns a boolean if a field has been set.
func (o *OutcomeIncludedEntityAttributes) HasDisplayName() bool {
	return o != nil && o.DisplayName != nil
}

// SetDisplayName gets a reference to the given string and assigns it to the DisplayName field.
func (o *OutcomeIncludedEntityAttributes) SetDisplayName(v string) {
	o.DisplayName = &v
}

// GetKind returns the Kind field value if set, zero value otherwise.
func (o *OutcomeIncludedEntityAttributes) GetKind() string {
	if o == nil || o.Kind == nil {
		var ret string
		return ret
	}
	return *o.Kind
}

// GetKindOk returns a tuple with the Kind field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OutcomeIncludedEntityAttributes) GetKindOk() (*string, bool) {
	if o == nil || o.Kind == nil {
		return nil, false
	}
	return o.Kind, true
}

// HasKind returns a boolean if a field has been set.
func (o *OutcomeIncludedEntityAttributes) HasKind() bool {
	return o != nil && o.Kind != nil
}

// SetKind gets a reference to the given string and assigns it to the Kind field.
func (o *OutcomeIncludedEntityAttributes) SetKind(v string) {
	o.Kind = &v
}

// GetLanguages returns the Languages field value if set, zero value otherwise.
func (o *OutcomeIncludedEntityAttributes) GetLanguages() []string {
	if o == nil || o.Languages == nil {
		var ret []string
		return ret
	}
	return o.Languages
}

// GetLanguagesOk returns a tuple with the Languages field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OutcomeIncludedEntityAttributes) GetLanguagesOk() (*[]string, bool) {
	if o == nil || o.Languages == nil {
		return nil, false
	}
	return &o.Languages, true
}

// HasLanguages returns a boolean if a field has been set.
func (o *OutcomeIncludedEntityAttributes) HasLanguages() bool {
	return o != nil && o.Languages != nil
}

// SetLanguages gets a reference to the given []string and assigns it to the Languages field.
func (o *OutcomeIncludedEntityAttributes) SetLanguages(v []string) {
	o.Languages = v
}

// GetLifecycle returns the Lifecycle field value if set, zero value otherwise.
func (o *OutcomeIncludedEntityAttributes) GetLifecycle() string {
	if o == nil || o.Lifecycle == nil {
		var ret string
		return ret
	}
	return *o.Lifecycle
}

// GetLifecycleOk returns a tuple with the Lifecycle field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OutcomeIncludedEntityAttributes) GetLifecycleOk() (*string, bool) {
	if o == nil || o.Lifecycle == nil {
		return nil, false
	}
	return o.Lifecycle, true
}

// HasLifecycle returns a boolean if a field has been set.
func (o *OutcomeIncludedEntityAttributes) HasLifecycle() bool {
	return o != nil && o.Lifecycle != nil
}

// SetLifecycle gets a reference to the given string and assigns it to the Lifecycle field.
func (o *OutcomeIncludedEntityAttributes) SetLifecycle(v string) {
	o.Lifecycle = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *OutcomeIncludedEntityAttributes) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OutcomeIncludedEntityAttributes) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *OutcomeIncludedEntityAttributes) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *OutcomeIncludedEntityAttributes) SetName(v string) {
	o.Name = &v
}

// GetNamespace returns the Namespace field value if set, zero value otherwise.
func (o *OutcomeIncludedEntityAttributes) GetNamespace() string {
	if o == nil || o.Namespace == nil {
		var ret string
		return ret
	}
	return *o.Namespace
}

// GetNamespaceOk returns a tuple with the Namespace field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OutcomeIncludedEntityAttributes) GetNamespaceOk() (*string, bool) {
	if o == nil || o.Namespace == nil {
		return nil, false
	}
	return o.Namespace, true
}

// HasNamespace returns a boolean if a field has been set.
func (o *OutcomeIncludedEntityAttributes) HasNamespace() bool {
	return o != nil && o.Namespace != nil
}

// SetNamespace gets a reference to the given string and assigns it to the Namespace field.
func (o *OutcomeIncludedEntityAttributes) SetNamespace(v string) {
	o.Namespace = &v
}

// GetOwner returns the Owner field value if set, zero value otherwise.
func (o *OutcomeIncludedEntityAttributes) GetOwner() string {
	if o == nil || o.Owner == nil {
		var ret string
		return ret
	}
	return *o.Owner
}

// GetOwnerOk returns a tuple with the Owner field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OutcomeIncludedEntityAttributes) GetOwnerOk() (*string, bool) {
	if o == nil || o.Owner == nil {
		return nil, false
	}
	return o.Owner, true
}

// HasOwner returns a boolean if a field has been set.
func (o *OutcomeIncludedEntityAttributes) HasOwner() bool {
	return o != nil && o.Owner != nil
}

// SetOwner gets a reference to the given string and assigns it to the Owner field.
func (o *OutcomeIncludedEntityAttributes) SetOwner(v string) {
	o.Owner = &v
}

// GetTags returns the Tags field value if set, zero value otherwise.
func (o *OutcomeIncludedEntityAttributes) GetTags() []string {
	if o == nil || o.Tags == nil {
		var ret []string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OutcomeIncludedEntityAttributes) GetTagsOk() (*[]string, bool) {
	if o == nil || o.Tags == nil {
		return nil, false
	}
	return &o.Tags, true
}

// HasTags returns a boolean if a field has been set.
func (o *OutcomeIncludedEntityAttributes) HasTags() bool {
	return o != nil && o.Tags != nil
}

// SetTags gets a reference to the given []string and assigns it to the Tags field.
func (o *OutcomeIncludedEntityAttributes) SetTags(v []string) {
	o.Tags = v
}

// GetTier returns the Tier field value if set, zero value otherwise.
func (o *OutcomeIncludedEntityAttributes) GetTier() string {
	if o == nil || o.Tier == nil {
		var ret string
		return ret
	}
	return *o.Tier
}

// GetTierOk returns a tuple with the Tier field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OutcomeIncludedEntityAttributes) GetTierOk() (*string, bool) {
	if o == nil || o.Tier == nil {
		return nil, false
	}
	return o.Tier, true
}

// HasTier returns a boolean if a field has been set.
func (o *OutcomeIncludedEntityAttributes) HasTier() bool {
	return o != nil && o.Tier != nil
}

// SetTier gets a reference to the given string and assigns it to the Tier field.
func (o *OutcomeIncludedEntityAttributes) SetTier(v string) {
	o.Tier = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o OutcomeIncludedEntityAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.DefinitionApiVersion != nil {
		toSerialize["definition_api_version"] = o.DefinitionApiVersion
	}
	if o.DefinitionIngestionSource != nil {
		toSerialize["definition_ingestion_source"] = o.DefinitionIngestionSource
	}
	if o.DisplayName != nil {
		toSerialize["display_name"] = o.DisplayName
	}
	if o.Kind != nil {
		toSerialize["kind"] = o.Kind
	}
	if o.Languages != nil {
		toSerialize["languages"] = o.Languages
	}
	if o.Lifecycle != nil {
		toSerialize["lifecycle"] = o.Lifecycle
	}
	if o.Name != nil {
		toSerialize["name"] = o.Name
	}
	if o.Namespace != nil {
		toSerialize["namespace"] = o.Namespace
	}
	if o.Owner != nil {
		toSerialize["owner"] = o.Owner
	}
	if o.Tags != nil {
		toSerialize["tags"] = o.Tags
	}
	if o.Tier != nil {
		toSerialize["tier"] = o.Tier
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *OutcomeIncludedEntityAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		DefinitionApiVersion      *string  `json:"definition_api_version,omitempty"`
		DefinitionIngestionSource *string  `json:"definition_ingestion_source,omitempty"`
		DisplayName               *string  `json:"display_name,omitempty"`
		Kind                      *string  `json:"kind,omitempty"`
		Languages                 []string `json:"languages,omitempty"`
		Lifecycle                 *string  `json:"lifecycle,omitempty"`
		Name                      *string  `json:"name,omitempty"`
		Namespace                 *string  `json:"namespace,omitempty"`
		Owner                     *string  `json:"owner,omitempty"`
		Tags                      []string `json:"tags,omitempty"`
		Tier                      *string  `json:"tier,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"definition_api_version", "definition_ingestion_source", "display_name", "kind", "languages", "lifecycle", "name", "namespace", "owner", "tags", "tier"})
	} else {
		return err
	}
	o.DefinitionApiVersion = all.DefinitionApiVersion
	o.DefinitionIngestionSource = all.DefinitionIngestionSource
	o.DisplayName = all.DisplayName
	o.Kind = all.Kind
	o.Languages = all.Languages
	o.Lifecycle = all.Lifecycle
	o.Name = all.Name
	o.Namespace = all.Namespace
	o.Owner = all.Owner
	o.Tags = all.Tags
	o.Tier = all.Tier

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
