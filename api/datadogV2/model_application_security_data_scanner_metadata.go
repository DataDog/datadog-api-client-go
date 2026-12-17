// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ApplicationSecurityDataScannerMetadata Who added and last modified the API data scanner, and when. Read-only.
type ApplicationSecurityDataScannerMetadata struct {
	// When the scanner was added, in milliseconds since the Unix epoch (UTC).
	AddedAt *int64 `json:"added_at,omitempty"`
	// The handle of the user who added the scanner.
	AddedBy *string `json:"added_by,omitempty"`
	// The name of the user who added the scanner.
	AddedByName *string `json:"added_by_name,omitempty"`
	// When the scanner was last modified, in milliseconds since the Unix epoch (UTC).
	ModifiedAt *int64 `json:"modified_at,omitempty"`
	// The handle of the user who last modified the scanner.
	ModifiedBy *string `json:"modified_by,omitempty"`
	// The name of the user who last modified the scanner.
	ModifiedByName *string `json:"modified_by_name,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewApplicationSecurityDataScannerMetadata instantiates a new ApplicationSecurityDataScannerMetadata object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewApplicationSecurityDataScannerMetadata() *ApplicationSecurityDataScannerMetadata {
	this := ApplicationSecurityDataScannerMetadata{}
	return &this
}

// NewApplicationSecurityDataScannerMetadataWithDefaults instantiates a new ApplicationSecurityDataScannerMetadata object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewApplicationSecurityDataScannerMetadataWithDefaults() *ApplicationSecurityDataScannerMetadata {
	this := ApplicationSecurityDataScannerMetadata{}
	return &this
}

// GetAddedAt returns the AddedAt field value if set, zero value otherwise.
func (o *ApplicationSecurityDataScannerMetadata) GetAddedAt() int64 {
	if o == nil || o.AddedAt == nil {
		var ret int64
		return ret
	}
	return *o.AddedAt
}

// GetAddedAtOk returns a tuple with the AddedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerMetadata) GetAddedAtOk() (*int64, bool) {
	if o == nil || o.AddedAt == nil {
		return nil, false
	}
	return o.AddedAt, true
}

// HasAddedAt returns a boolean if a field has been set.
func (o *ApplicationSecurityDataScannerMetadata) HasAddedAt() bool {
	return o != nil && o.AddedAt != nil
}

// SetAddedAt gets a reference to the given int64 and assigns it to the AddedAt field.
func (o *ApplicationSecurityDataScannerMetadata) SetAddedAt(v int64) {
	o.AddedAt = &v
}

// GetAddedBy returns the AddedBy field value if set, zero value otherwise.
func (o *ApplicationSecurityDataScannerMetadata) GetAddedBy() string {
	if o == nil || o.AddedBy == nil {
		var ret string
		return ret
	}
	return *o.AddedBy
}

// GetAddedByOk returns a tuple with the AddedBy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerMetadata) GetAddedByOk() (*string, bool) {
	if o == nil || o.AddedBy == nil {
		return nil, false
	}
	return o.AddedBy, true
}

// HasAddedBy returns a boolean if a field has been set.
func (o *ApplicationSecurityDataScannerMetadata) HasAddedBy() bool {
	return o != nil && o.AddedBy != nil
}

// SetAddedBy gets a reference to the given string and assigns it to the AddedBy field.
func (o *ApplicationSecurityDataScannerMetadata) SetAddedBy(v string) {
	o.AddedBy = &v
}

// GetAddedByName returns the AddedByName field value if set, zero value otherwise.
func (o *ApplicationSecurityDataScannerMetadata) GetAddedByName() string {
	if o == nil || o.AddedByName == nil {
		var ret string
		return ret
	}
	return *o.AddedByName
}

// GetAddedByNameOk returns a tuple with the AddedByName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerMetadata) GetAddedByNameOk() (*string, bool) {
	if o == nil || o.AddedByName == nil {
		return nil, false
	}
	return o.AddedByName, true
}

// HasAddedByName returns a boolean if a field has been set.
func (o *ApplicationSecurityDataScannerMetadata) HasAddedByName() bool {
	return o != nil && o.AddedByName != nil
}

// SetAddedByName gets a reference to the given string and assigns it to the AddedByName field.
func (o *ApplicationSecurityDataScannerMetadata) SetAddedByName(v string) {
	o.AddedByName = &v
}

// GetModifiedAt returns the ModifiedAt field value if set, zero value otherwise.
func (o *ApplicationSecurityDataScannerMetadata) GetModifiedAt() int64 {
	if o == nil || o.ModifiedAt == nil {
		var ret int64
		return ret
	}
	return *o.ModifiedAt
}

// GetModifiedAtOk returns a tuple with the ModifiedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerMetadata) GetModifiedAtOk() (*int64, bool) {
	if o == nil || o.ModifiedAt == nil {
		return nil, false
	}
	return o.ModifiedAt, true
}

// HasModifiedAt returns a boolean if a field has been set.
func (o *ApplicationSecurityDataScannerMetadata) HasModifiedAt() bool {
	return o != nil && o.ModifiedAt != nil
}

// SetModifiedAt gets a reference to the given int64 and assigns it to the ModifiedAt field.
func (o *ApplicationSecurityDataScannerMetadata) SetModifiedAt(v int64) {
	o.ModifiedAt = &v
}

// GetModifiedBy returns the ModifiedBy field value if set, zero value otherwise.
func (o *ApplicationSecurityDataScannerMetadata) GetModifiedBy() string {
	if o == nil || o.ModifiedBy == nil {
		var ret string
		return ret
	}
	return *o.ModifiedBy
}

// GetModifiedByOk returns a tuple with the ModifiedBy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerMetadata) GetModifiedByOk() (*string, bool) {
	if o == nil || o.ModifiedBy == nil {
		return nil, false
	}
	return o.ModifiedBy, true
}

// HasModifiedBy returns a boolean if a field has been set.
func (o *ApplicationSecurityDataScannerMetadata) HasModifiedBy() bool {
	return o != nil && o.ModifiedBy != nil
}

// SetModifiedBy gets a reference to the given string and assigns it to the ModifiedBy field.
func (o *ApplicationSecurityDataScannerMetadata) SetModifiedBy(v string) {
	o.ModifiedBy = &v
}

// GetModifiedByName returns the ModifiedByName field value if set, zero value otherwise.
func (o *ApplicationSecurityDataScannerMetadata) GetModifiedByName() string {
	if o == nil || o.ModifiedByName == nil {
		var ret string
		return ret
	}
	return *o.ModifiedByName
}

// GetModifiedByNameOk returns a tuple with the ModifiedByName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerMetadata) GetModifiedByNameOk() (*string, bool) {
	if o == nil || o.ModifiedByName == nil {
		return nil, false
	}
	return o.ModifiedByName, true
}

// HasModifiedByName returns a boolean if a field has been set.
func (o *ApplicationSecurityDataScannerMetadata) HasModifiedByName() bool {
	return o != nil && o.ModifiedByName != nil
}

// SetModifiedByName gets a reference to the given string and assigns it to the ModifiedByName field.
func (o *ApplicationSecurityDataScannerMetadata) SetModifiedByName(v string) {
	o.ModifiedByName = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ApplicationSecurityDataScannerMetadata) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.AddedAt != nil {
		toSerialize["added_at"] = o.AddedAt
	}
	if o.AddedBy != nil {
		toSerialize["added_by"] = o.AddedBy
	}
	if o.AddedByName != nil {
		toSerialize["added_by_name"] = o.AddedByName
	}
	if o.ModifiedAt != nil {
		toSerialize["modified_at"] = o.ModifiedAt
	}
	if o.ModifiedBy != nil {
		toSerialize["modified_by"] = o.ModifiedBy
	}
	if o.ModifiedByName != nil {
		toSerialize["modified_by_name"] = o.ModifiedByName
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ApplicationSecurityDataScannerMetadata) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AddedAt        *int64  `json:"added_at,omitempty"`
		AddedBy        *string `json:"added_by,omitempty"`
		AddedByName    *string `json:"added_by_name,omitempty"`
		ModifiedAt     *int64  `json:"modified_at,omitempty"`
		ModifiedBy     *string `json:"modified_by,omitempty"`
		ModifiedByName *string `json:"modified_by_name,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"added_at", "added_by", "added_by_name", "modified_at", "modified_by", "modified_by_name"})
	} else {
		return err
	}
	o.AddedAt = all.AddedAt
	o.AddedBy = all.AddedBy
	o.AddedByName = all.AddedByName
	o.ModifiedAt = all.ModifiedAt
	o.ModifiedBy = all.ModifiedBy
	o.ModifiedByName = all.ModifiedByName

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
