// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// TimelineCellContentLifecycle The content of a `CASE_LIFECYCLE` timeline cell. A `field` of `status_name` is a status change.
type TimelineCellContentLifecycle struct {
	// The lifecycle field that changed, for example `status_name`.
	Field string `json:"field"`
	// The name of the maintenance window that caused the change, if any.
	MaintenanceWindowName *string `json:"maintenance_window_name,omitempty"`
	// The new value of the field.
	Value interface{} `json:"value"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewTimelineCellContentLifecycle instantiates a new TimelineCellContentLifecycle object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewTimelineCellContentLifecycle(field string, value interface{}) *TimelineCellContentLifecycle {
	this := TimelineCellContentLifecycle{}
	this.Field = field
	this.Value = value
	return &this
}

// NewTimelineCellContentLifecycleWithDefaults instantiates a new TimelineCellContentLifecycle object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewTimelineCellContentLifecycleWithDefaults() *TimelineCellContentLifecycle {
	this := TimelineCellContentLifecycle{}
	return &this
}

// GetField returns the Field field value.
func (o *TimelineCellContentLifecycle) GetField() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Field
}

// GetFieldOk returns a tuple with the Field field value
// and a boolean to check if the value has been set.
func (o *TimelineCellContentLifecycle) GetFieldOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Field, true
}

// SetField sets field value.
func (o *TimelineCellContentLifecycle) SetField(v string) {
	o.Field = v
}

// GetMaintenanceWindowName returns the MaintenanceWindowName field value if set, zero value otherwise.
func (o *TimelineCellContentLifecycle) GetMaintenanceWindowName() string {
	if o == nil || o.MaintenanceWindowName == nil {
		var ret string
		return ret
	}
	return *o.MaintenanceWindowName
}

// GetMaintenanceWindowNameOk returns a tuple with the MaintenanceWindowName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TimelineCellContentLifecycle) GetMaintenanceWindowNameOk() (*string, bool) {
	if o == nil || o.MaintenanceWindowName == nil {
		return nil, false
	}
	return o.MaintenanceWindowName, true
}

// HasMaintenanceWindowName returns a boolean if a field has been set.
func (o *TimelineCellContentLifecycle) HasMaintenanceWindowName() bool {
	return o != nil && o.MaintenanceWindowName != nil
}

// SetMaintenanceWindowName gets a reference to the given string and assigns it to the MaintenanceWindowName field.
func (o *TimelineCellContentLifecycle) SetMaintenanceWindowName(v string) {
	o.MaintenanceWindowName = &v
}

// GetValue returns the Value field value.
func (o *TimelineCellContentLifecycle) GetValue() interface{} {
	if o == nil {
		var ret interface{}
		return ret
	}
	return o.Value
}

// GetValueOk returns a tuple with the Value field value
// and a boolean to check if the value has been set.
func (o *TimelineCellContentLifecycle) GetValueOk() (*interface{}, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Value, true
}

// SetValue sets field value.
func (o *TimelineCellContentLifecycle) SetValue(v interface{}) {
	o.Value = v
}

// MarshalJSON serializes the struct using spec logic.
func (o TimelineCellContentLifecycle) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["field"] = o.Field
	if o.MaintenanceWindowName != nil {
		toSerialize["maintenance_window_name"] = o.MaintenanceWindowName
	}
	toSerialize["value"] = o.Value

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *TimelineCellContentLifecycle) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Field                 *string      `json:"field"`
		MaintenanceWindowName *string      `json:"maintenance_window_name,omitempty"`
		Value                 *interface{} `json:"value"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Field == nil {
		return fmt.Errorf("required field field missing")
	}
	if all.Value == nil {
		return fmt.Errorf("required field value missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"field", "maintenance_window_name", "value"})
	} else {
		return err
	}
	o.Field = *all.Field
	o.MaintenanceWindowName = all.MaintenanceWindowName
	o.Value = *all.Value

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
