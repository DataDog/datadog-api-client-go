// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityMonitoringRuleHealthLogCount The log count of a field for one day.
type SecurityMonitoringRuleHealthLogCount struct {
	// The day the log count covers, in `YYYY-MM-DD` format.
	CoveredDate string `json:"coveredDate"`
	// The number of logs containing the field on that day.
	LogCount int64 `json:"logCount"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityMonitoringRuleHealthLogCount instantiates a new SecurityMonitoringRuleHealthLogCount object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityMonitoringRuleHealthLogCount(coveredDate string, logCount int64) *SecurityMonitoringRuleHealthLogCount {
	this := SecurityMonitoringRuleHealthLogCount{}
	this.CoveredDate = coveredDate
	this.LogCount = logCount
	return &this
}

// NewSecurityMonitoringRuleHealthLogCountWithDefaults instantiates a new SecurityMonitoringRuleHealthLogCount object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityMonitoringRuleHealthLogCountWithDefaults() *SecurityMonitoringRuleHealthLogCount {
	this := SecurityMonitoringRuleHealthLogCount{}
	return &this
}

// GetCoveredDate returns the CoveredDate field value.
func (o *SecurityMonitoringRuleHealthLogCount) GetCoveredDate() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.CoveredDate
}

// GetCoveredDateOk returns a tuple with the CoveredDate field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHealthLogCount) GetCoveredDateOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CoveredDate, true
}

// SetCoveredDate sets field value.
func (o *SecurityMonitoringRuleHealthLogCount) SetCoveredDate(v string) {
	o.CoveredDate = v
}

// GetLogCount returns the LogCount field value.
func (o *SecurityMonitoringRuleHealthLogCount) GetLogCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.LogCount
}

// GetLogCountOk returns a tuple with the LogCount field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHealthLogCount) GetLogCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.LogCount, true
}

// SetLogCount sets field value.
func (o *SecurityMonitoringRuleHealthLogCount) SetLogCount(v int64) {
	o.LogCount = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityMonitoringRuleHealthLogCount) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["coveredDate"] = o.CoveredDate
	toSerialize["logCount"] = o.LogCount

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityMonitoringRuleHealthLogCount) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CoveredDate *string `json:"coveredDate"`
		LogCount    *int64  `json:"logCount"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.CoveredDate == nil {
		return fmt.Errorf("required field coveredDate missing")
	}
	if all.LogCount == nil {
		return fmt.Errorf("required field logCount missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"coveredDate", "logCount"})
	} else {
		return err
	}
	o.CoveredDate = *all.CoveredDate
	o.LogCount = *all.LogCount

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
