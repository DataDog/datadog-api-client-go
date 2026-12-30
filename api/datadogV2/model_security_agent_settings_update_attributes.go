// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSettingsUpdateAttributes The settings to change. At least one is required.
type SecurityAgentSettingsUpdateAttributes struct {
	// The lowest signal severity that Bits Security Analyst investigates automatically. It is `medium` until the
	// organization changes it, and goes back to `medium` when Bits Security Analyst is turned off. It does not turn
	// on any detection rule: a lower severity adds investigations only for rules that Bits Security Analyst is
	// already turned on for. The query filter and the supported sources still apply. It does not apply to
	// investigations started by a person or through the API.
	MinimumSeverity *SecurityAgentMinimumSeverity `json:"minimum_severity,omitempty"`
	// The query that a signal must match for Bits Security Analyst to investigate it automatically. It uses the
	// signal search syntax, without the full-text search on all attributes (`*:`). Values are case-sensitive, and
	// operators such as `AND` and `OR` must be uppercase. An empty string means no filter: send one to remove the
	// filter. A query that is not valid, or `null`, gets a `400` and changes nothing. A valid query that matches no
	// signal stops all automatic investigations. A signal that matches must still come from an enabled detection
	// rule and a supported source, and reach the minimum severity. The filter is removed when Bits Security Analyst
	// is turned off. It does not apply to investigations that a person or an API call starts on a specific signal.
	// It does apply when you catch up on signals that were skipped because of a usage limit.
	QueryFilter *string `json:"query_filter,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentSettingsUpdateAttributes instantiates a new SecurityAgentSettingsUpdateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentSettingsUpdateAttributes() *SecurityAgentSettingsUpdateAttributes {
	this := SecurityAgentSettingsUpdateAttributes{}
	return &this
}

// NewSecurityAgentSettingsUpdateAttributesWithDefaults instantiates a new SecurityAgentSettingsUpdateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentSettingsUpdateAttributesWithDefaults() *SecurityAgentSettingsUpdateAttributes {
	this := SecurityAgentSettingsUpdateAttributes{}
	return &this
}

// GetMinimumSeverity returns the MinimumSeverity field value if set, zero value otherwise.
func (o *SecurityAgentSettingsUpdateAttributes) GetMinimumSeverity() SecurityAgentMinimumSeverity {
	if o == nil || o.MinimumSeverity == nil {
		var ret SecurityAgentMinimumSeverity
		return ret
	}
	return *o.MinimumSeverity
}

// GetMinimumSeverityOk returns a tuple with the MinimumSeverity field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSettingsUpdateAttributes) GetMinimumSeverityOk() (*SecurityAgentMinimumSeverity, bool) {
	if o == nil || o.MinimumSeverity == nil {
		return nil, false
	}
	return o.MinimumSeverity, true
}

// HasMinimumSeverity returns a boolean if a field has been set.
func (o *SecurityAgentSettingsUpdateAttributes) HasMinimumSeverity() bool {
	return o != nil && o.MinimumSeverity != nil
}

// SetMinimumSeverity gets a reference to the given SecurityAgentMinimumSeverity and assigns it to the MinimumSeverity field.
func (o *SecurityAgentSettingsUpdateAttributes) SetMinimumSeverity(v SecurityAgentMinimumSeverity) {
	o.MinimumSeverity = &v
}

// GetQueryFilter returns the QueryFilter field value if set, zero value otherwise.
func (o *SecurityAgentSettingsUpdateAttributes) GetQueryFilter() string {
	if o == nil || o.QueryFilter == nil {
		var ret string
		return ret
	}
	return *o.QueryFilter
}

// GetQueryFilterOk returns a tuple with the QueryFilter field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSettingsUpdateAttributes) GetQueryFilterOk() (*string, bool) {
	if o == nil || o.QueryFilter == nil {
		return nil, false
	}
	return o.QueryFilter, true
}

// HasQueryFilter returns a boolean if a field has been set.
func (o *SecurityAgentSettingsUpdateAttributes) HasQueryFilter() bool {
	return o != nil && o.QueryFilter != nil
}

// SetQueryFilter gets a reference to the given string and assigns it to the QueryFilter field.
func (o *SecurityAgentSettingsUpdateAttributes) SetQueryFilter(v string) {
	o.QueryFilter = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentSettingsUpdateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.MinimumSeverity != nil {
		toSerialize["minimum_severity"] = o.MinimumSeverity
	}
	if o.QueryFilter != nil {
		toSerialize["query_filter"] = o.QueryFilter
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentSettingsUpdateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		MinimumSeverity *SecurityAgentMinimumSeverity `json:"minimum_severity,omitempty"`
		QueryFilter     *string                       `json:"query_filter,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"minimum_severity", "query_filter"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.MinimumSeverity != nil && !all.MinimumSeverity.IsValid() {
		hasInvalidField = true
	} else {
		o.MinimumSeverity = all.MinimumSeverity
	}
	o.QueryFilter = all.QueryFilter

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
