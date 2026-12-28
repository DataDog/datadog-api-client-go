// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DeploymentGateFeedbackPage Cursor pagination information for deployment gate feedback.
type DeploymentGateFeedbackPage struct {
	// Cursor used for the current page. Empty string on the first page.
	Cursor string `json:"cursor"`
	// Opaque cursor for the next page. Absent on the final page.
	NextCursor *string `json:"next_cursor,omitempty"`
	// Requested maximum number of feedback records in this page.
	Size int64 `json:"size"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewDeploymentGateFeedbackPage instantiates a new DeploymentGateFeedbackPage object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewDeploymentGateFeedbackPage(cursor string, size int64) *DeploymentGateFeedbackPage {
	this := DeploymentGateFeedbackPage{}
	this.Cursor = cursor
	this.Size = size
	return &this
}

// NewDeploymentGateFeedbackPageWithDefaults instantiates a new DeploymentGateFeedbackPage object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewDeploymentGateFeedbackPageWithDefaults() *DeploymentGateFeedbackPage {
	this := DeploymentGateFeedbackPage{}
	return &this
}

// GetCursor returns the Cursor field value.
func (o *DeploymentGateFeedbackPage) GetCursor() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Cursor
}

// GetCursorOk returns a tuple with the Cursor field value
// and a boolean to check if the value has been set.
func (o *DeploymentGateFeedbackPage) GetCursorOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Cursor, true
}

// SetCursor sets field value.
func (o *DeploymentGateFeedbackPage) SetCursor(v string) {
	o.Cursor = v
}

// GetNextCursor returns the NextCursor field value if set, zero value otherwise.
func (o *DeploymentGateFeedbackPage) GetNextCursor() string {
	if o == nil || o.NextCursor == nil {
		var ret string
		return ret
	}
	return *o.NextCursor
}

// GetNextCursorOk returns a tuple with the NextCursor field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DeploymentGateFeedbackPage) GetNextCursorOk() (*string, bool) {
	if o == nil || o.NextCursor == nil {
		return nil, false
	}
	return o.NextCursor, true
}

// HasNextCursor returns a boolean if a field has been set.
func (o *DeploymentGateFeedbackPage) HasNextCursor() bool {
	return o != nil && o.NextCursor != nil
}

// SetNextCursor gets a reference to the given string and assigns it to the NextCursor field.
func (o *DeploymentGateFeedbackPage) SetNextCursor(v string) {
	o.NextCursor = &v
}

// GetSize returns the Size field value.
func (o *DeploymentGateFeedbackPage) GetSize() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Size
}

// GetSizeOk returns a tuple with the Size field value
// and a boolean to check if the value has been set.
func (o *DeploymentGateFeedbackPage) GetSizeOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Size, true
}

// SetSize sets field value.
func (o *DeploymentGateFeedbackPage) SetSize(v int64) {
	o.Size = v
}

// MarshalJSON serializes the struct using spec logic.
func (o DeploymentGateFeedbackPage) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["cursor"] = o.Cursor
	if o.NextCursor != nil {
		toSerialize["next_cursor"] = o.NextCursor
	}
	toSerialize["size"] = o.Size

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *DeploymentGateFeedbackPage) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Cursor     *string `json:"cursor"`
		NextCursor *string `json:"next_cursor,omitempty"`
		Size       *int64  `json:"size"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Cursor == nil {
		return fmt.Errorf("required field cursor missing")
	}
	if all.Size == nil {
		return fmt.Errorf("required field size missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"cursor", "next_cursor", "size"})
	} else {
		return err
	}
	o.Cursor = *all.Cursor
	o.NextCursor = all.NextCursor
	o.Size = *all.Size

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
