// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityMonitoringFailedScheduledRuleAttributes Details about the failing rule.
type SecurityMonitoringFailedScheduledRuleAttributes struct {
	// The most recent execution failure on the current compatible version.
	LastFailedExecution SecurityMonitoringScheduledRuleLastFailure `json:"lastFailedExecution"`
	// The rule name.
	Name string `json:"name"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityMonitoringFailedScheduledRuleAttributes instantiates a new SecurityMonitoringFailedScheduledRuleAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityMonitoringFailedScheduledRuleAttributes(lastFailedExecution SecurityMonitoringScheduledRuleLastFailure, name string) *SecurityMonitoringFailedScheduledRuleAttributes {
	this := SecurityMonitoringFailedScheduledRuleAttributes{}
	this.LastFailedExecution = lastFailedExecution
	this.Name = name
	return &this
}

// NewSecurityMonitoringFailedScheduledRuleAttributesWithDefaults instantiates a new SecurityMonitoringFailedScheduledRuleAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityMonitoringFailedScheduledRuleAttributesWithDefaults() *SecurityMonitoringFailedScheduledRuleAttributes {
	this := SecurityMonitoringFailedScheduledRuleAttributes{}
	return &this
}

// GetLastFailedExecution returns the LastFailedExecution field value.
func (o *SecurityMonitoringFailedScheduledRuleAttributes) GetLastFailedExecution() SecurityMonitoringScheduledRuleLastFailure {
	if o == nil {
		var ret SecurityMonitoringScheduledRuleLastFailure
		return ret
	}
	return o.LastFailedExecution
}

// GetLastFailedExecutionOk returns a tuple with the LastFailedExecution field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringFailedScheduledRuleAttributes) GetLastFailedExecutionOk() (*SecurityMonitoringScheduledRuleLastFailure, bool) {
	if o == nil {
		return nil, false
	}
	return &o.LastFailedExecution, true
}

// SetLastFailedExecution sets field value.
func (o *SecurityMonitoringFailedScheduledRuleAttributes) SetLastFailedExecution(v SecurityMonitoringScheduledRuleLastFailure) {
	o.LastFailedExecution = v
}

// GetName returns the Name field value.
func (o *SecurityMonitoringFailedScheduledRuleAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringFailedScheduledRuleAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *SecurityMonitoringFailedScheduledRuleAttributes) SetName(v string) {
	o.Name = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityMonitoringFailedScheduledRuleAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["lastFailedExecution"] = o.LastFailedExecution
	toSerialize["name"] = o.Name

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityMonitoringFailedScheduledRuleAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		LastFailedExecution *SecurityMonitoringScheduledRuleLastFailure `json:"lastFailedExecution"`
		Name                *string                                     `json:"name"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.LastFailedExecution == nil {
		return fmt.Errorf("required field lastFailedExecution missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"lastFailedExecution", "name"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.LastFailedExecution.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.LastFailedExecution = *all.LastFailedExecution
	o.Name = *all.Name

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
