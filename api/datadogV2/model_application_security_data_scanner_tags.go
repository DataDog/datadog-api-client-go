// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ApplicationSecurityDataScannerTags The tags of the API data scanner. `category` and `type` are required; other tags are kept as given.
type ApplicationSecurityDataScannerTags struct {
	// The category of the data detected by the scanner.
	Category string `json:"category"`
	// The type of the data detected by the scanner.
	Type string `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]string      `json:"-"`
}

// NewApplicationSecurityDataScannerTags instantiates a new ApplicationSecurityDataScannerTags object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewApplicationSecurityDataScannerTags(category string, typeVar string) *ApplicationSecurityDataScannerTags {
	this := ApplicationSecurityDataScannerTags{}
	this.Category = category
	this.Type = typeVar
	return &this
}

// NewApplicationSecurityDataScannerTagsWithDefaults instantiates a new ApplicationSecurityDataScannerTags object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewApplicationSecurityDataScannerTagsWithDefaults() *ApplicationSecurityDataScannerTags {
	this := ApplicationSecurityDataScannerTags{}
	return &this
}

// GetCategory returns the Category field value.
func (o *ApplicationSecurityDataScannerTags) GetCategory() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Category
}

// GetCategoryOk returns a tuple with the Category field value
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerTags) GetCategoryOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Category, true
}

// SetCategory sets field value.
func (o *ApplicationSecurityDataScannerTags) SetCategory(v string) {
	o.Category = v
}

// GetType returns the Type field value.
func (o *ApplicationSecurityDataScannerTags) GetType() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerTags) GetTypeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *ApplicationSecurityDataScannerTags) SetType(v string) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ApplicationSecurityDataScannerTags) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["category"] = o.Category
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ApplicationSecurityDataScannerTags) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Category *string `json:"category"`
		Type     *string `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Category == nil {
		return fmt.Errorf("required field category missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]string)
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"category", "type"})
	} else {
		return err
	}
	o.Category = *all.Category
	o.Type = *all.Type

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
