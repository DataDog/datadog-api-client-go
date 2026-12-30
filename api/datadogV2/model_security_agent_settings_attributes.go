// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSettingsAttributes The Bits Security Analyst settings of the organization.
type SecurityAgentSettingsAttributes struct {
	// The lowest signal severity that Bits Security Analyst investigates automatically. It is `medium` until the
	// organization changes it, and goes back to `medium` when Bits Security Analyst is turned off. It does not turn
	// on any detection rule: a lower severity adds investigations only for rules that Bits Security Analyst is
	// already turned on for. The query filter and the supported sources still apply. It does not apply to
	// investigations started by a person or through the API.
	MinimumSeverity SecurityAgentMinimumSeverity `json:"minimum_severity"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentSettingsAttributes instantiates a new SecurityAgentSettingsAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentSettingsAttributes(minimumSeverity SecurityAgentMinimumSeverity) *SecurityAgentSettingsAttributes {
	this := SecurityAgentSettingsAttributes{}
	this.MinimumSeverity = minimumSeverity
	return &this
}

// NewSecurityAgentSettingsAttributesWithDefaults instantiates a new SecurityAgentSettingsAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentSettingsAttributesWithDefaults() *SecurityAgentSettingsAttributes {
	this := SecurityAgentSettingsAttributes{}
	return &this
}

// GetMinimumSeverity returns the MinimumSeverity field value.
func (o *SecurityAgentSettingsAttributes) GetMinimumSeverity() SecurityAgentMinimumSeverity {
	if o == nil {
		var ret SecurityAgentMinimumSeverity
		return ret
	}
	return o.MinimumSeverity
}

// GetMinimumSeverityOk returns a tuple with the MinimumSeverity field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSettingsAttributes) GetMinimumSeverityOk() (*SecurityAgentMinimumSeverity, bool) {
	if o == nil {
		return nil, false
	}
	return &o.MinimumSeverity, true
}

// SetMinimumSeverity sets field value.
func (o *SecurityAgentSettingsAttributes) SetMinimumSeverity(v SecurityAgentMinimumSeverity) {
	o.MinimumSeverity = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentSettingsAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["minimum_severity"] = o.MinimumSeverity

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentSettingsAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		MinimumSeverity *SecurityAgentMinimumSeverity `json:"minimum_severity"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.MinimumSeverity == nil {
		return fmt.Errorf("required field minimum_severity missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"minimum_severity"})
	} else {
		return err
	}

	hasInvalidField := false
	if !all.MinimumSeverity.IsValid() {
		hasInvalidField = true
	} else {
		o.MinimumSeverity = *all.MinimumSeverity
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
