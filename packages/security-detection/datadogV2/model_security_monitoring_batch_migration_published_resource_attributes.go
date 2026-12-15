// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// SecurityMonitoringBatchMigrationPublishedResourceAttributes Attributes of the publication outcome of a batch migration resource.
type SecurityMonitoringBatchMigrationPublishedResourceAttributes struct {
	// The reason why the resource could not be published.
	Error *SecurityMonitoringBatchMigrationPublishError `json:"error,omitempty"`
	// The ID of the created Cloud SIEM detection rule.
	RuleId *string `json:"ruleId,omitempty"`
	// The outcome of publishing a batch migration resource.
	Status SecurityMonitoringBatchMigrationPublishedResourceStatus `json:"status"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityMonitoringBatchMigrationPublishedResourceAttributes instantiates a new SecurityMonitoringBatchMigrationPublishedResourceAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityMonitoringBatchMigrationPublishedResourceAttributes(status SecurityMonitoringBatchMigrationPublishedResourceStatus) *SecurityMonitoringBatchMigrationPublishedResourceAttributes {
	this := SecurityMonitoringBatchMigrationPublishedResourceAttributes{}
	this.Status = status
	return &this
}

// NewSecurityMonitoringBatchMigrationPublishedResourceAttributesWithDefaults instantiates a new SecurityMonitoringBatchMigrationPublishedResourceAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityMonitoringBatchMigrationPublishedResourceAttributesWithDefaults() *SecurityMonitoringBatchMigrationPublishedResourceAttributes {
	this := SecurityMonitoringBatchMigrationPublishedResourceAttributes{}
	return &this
}

// GetError returns the Error field value if set, zero value otherwise.
func (o *SecurityMonitoringBatchMigrationPublishedResourceAttributes) GetError() SecurityMonitoringBatchMigrationPublishError {
	if o == nil || o.Error == nil {
		var ret SecurityMonitoringBatchMigrationPublishError
		return ret
	}
	return *o.Error
}

// GetErrorOk returns a tuple with the Error field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringBatchMigrationPublishedResourceAttributes) GetErrorOk() (*SecurityMonitoringBatchMigrationPublishError, bool) {
	if o == nil || o.Error == nil {
		return nil, false
	}
	return o.Error, true
}

// HasError returns a boolean if a field has been set.
func (o *SecurityMonitoringBatchMigrationPublishedResourceAttributes) HasError() bool {
	return o != nil && o.Error != nil
}

// SetError gets a reference to the given SecurityMonitoringBatchMigrationPublishError and assigns it to the Error field.
func (o *SecurityMonitoringBatchMigrationPublishedResourceAttributes) SetError(v SecurityMonitoringBatchMigrationPublishError) {
	o.Error = &v
}

// GetRuleId returns the RuleId field value if set, zero value otherwise.
func (o *SecurityMonitoringBatchMigrationPublishedResourceAttributes) GetRuleId() string {
	if o == nil || o.RuleId == nil {
		var ret string
		return ret
	}
	return *o.RuleId
}

// GetRuleIdOk returns a tuple with the RuleId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringBatchMigrationPublishedResourceAttributes) GetRuleIdOk() (*string, bool) {
	if o == nil || o.RuleId == nil {
		return nil, false
	}
	return o.RuleId, true
}

// HasRuleId returns a boolean if a field has been set.
func (o *SecurityMonitoringBatchMigrationPublishedResourceAttributes) HasRuleId() bool {
	return o != nil && o.RuleId != nil
}

// SetRuleId gets a reference to the given string and assigns it to the RuleId field.
func (o *SecurityMonitoringBatchMigrationPublishedResourceAttributes) SetRuleId(v string) {
	o.RuleId = &v
}

// GetStatus returns the Status field value.
func (o *SecurityMonitoringBatchMigrationPublishedResourceAttributes) GetStatus() SecurityMonitoringBatchMigrationPublishedResourceStatus {
	if o == nil {
		var ret SecurityMonitoringBatchMigrationPublishedResourceStatus
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringBatchMigrationPublishedResourceAttributes) GetStatusOk() (*SecurityMonitoringBatchMigrationPublishedResourceStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *SecurityMonitoringBatchMigrationPublishedResourceAttributes) SetStatus(v SecurityMonitoringBatchMigrationPublishedResourceStatus) {
	o.Status = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityMonitoringBatchMigrationPublishedResourceAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Error != nil {
		toSerialize["error"] = o.Error
	}
	if o.RuleId != nil {
		toSerialize["ruleId"] = o.RuleId
	}
	toSerialize["status"] = o.Status

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityMonitoringBatchMigrationPublishedResourceAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Error  *SecurityMonitoringBatchMigrationPublishError            `json:"error,omitempty"`
		RuleId *string                                                  `json:"ruleId,omitempty"`
		Status *SecurityMonitoringBatchMigrationPublishedResourceStatus `json:"status"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Status == nil {
		return fmt.Errorf("required field status missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"error", "ruleId", "status"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Error != nil && all.Error.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Error = all.Error
	o.RuleId = all.RuleId
	if !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = *all.Status
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
