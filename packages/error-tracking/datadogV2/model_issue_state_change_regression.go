// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"time"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// IssueStateChangeRegression The regression that reopened the issue.
type IssueStateChangeRegression struct {
	// Timestamp when the issue regressed.
	RegressedAt *time.Time `json:"regressed_at,omitempty"`
	// Version in which the issue regressed.
	RegressedAtVersion *string `json:"regressed_at_version,omitempty"`
	// Timestamp when the issue was resolved before the regression.
	ResolvedAt *time.Time `json:"resolved_at,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewIssueStateChangeRegression instantiates a new IssueStateChangeRegression object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIssueStateChangeRegression() *IssueStateChangeRegression {
	this := IssueStateChangeRegression{}
	return &this
}

// NewIssueStateChangeRegressionWithDefaults instantiates a new IssueStateChangeRegression object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIssueStateChangeRegressionWithDefaults() *IssueStateChangeRegression {
	this := IssueStateChangeRegression{}
	return &this
}

// GetRegressedAt returns the RegressedAt field value if set, zero value otherwise.
func (o *IssueStateChangeRegression) GetRegressedAt() time.Time {
	if o == nil || o.RegressedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.RegressedAt
}

// GetRegressedAtOk returns a tuple with the RegressedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IssueStateChangeRegression) GetRegressedAtOk() (*time.Time, bool) {
	if o == nil || o.RegressedAt == nil {
		return nil, false
	}
	return o.RegressedAt, true
}

// HasRegressedAt returns a boolean if a field has been set.
func (o *IssueStateChangeRegression) HasRegressedAt() bool {
	return o != nil && o.RegressedAt != nil
}

// SetRegressedAt gets a reference to the given time.Time and assigns it to the RegressedAt field.
func (o *IssueStateChangeRegression) SetRegressedAt(v time.Time) {
	o.RegressedAt = &v
}

// GetRegressedAtVersion returns the RegressedAtVersion field value if set, zero value otherwise.
func (o *IssueStateChangeRegression) GetRegressedAtVersion() string {
	if o == nil || o.RegressedAtVersion == nil {
		var ret string
		return ret
	}
	return *o.RegressedAtVersion
}

// GetRegressedAtVersionOk returns a tuple with the RegressedAtVersion field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IssueStateChangeRegression) GetRegressedAtVersionOk() (*string, bool) {
	if o == nil || o.RegressedAtVersion == nil {
		return nil, false
	}
	return o.RegressedAtVersion, true
}

// HasRegressedAtVersion returns a boolean if a field has been set.
func (o *IssueStateChangeRegression) HasRegressedAtVersion() bool {
	return o != nil && o.RegressedAtVersion != nil
}

// SetRegressedAtVersion gets a reference to the given string and assigns it to the RegressedAtVersion field.
func (o *IssueStateChangeRegression) SetRegressedAtVersion(v string) {
	o.RegressedAtVersion = &v
}

// GetResolvedAt returns the ResolvedAt field value if set, zero value otherwise.
func (o *IssueStateChangeRegression) GetResolvedAt() time.Time {
	if o == nil || o.ResolvedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.ResolvedAt
}

// GetResolvedAtOk returns a tuple with the ResolvedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IssueStateChangeRegression) GetResolvedAtOk() (*time.Time, bool) {
	if o == nil || o.ResolvedAt == nil {
		return nil, false
	}
	return o.ResolvedAt, true
}

// HasResolvedAt returns a boolean if a field has been set.
func (o *IssueStateChangeRegression) HasResolvedAt() bool {
	return o != nil && o.ResolvedAt != nil
}

// SetResolvedAt gets a reference to the given time.Time and assigns it to the ResolvedAt field.
func (o *IssueStateChangeRegression) SetResolvedAt(v time.Time) {
	o.ResolvedAt = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o IssueStateChangeRegression) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.RegressedAt != nil {
		if o.RegressedAt.Nanosecond() == 0 {
			toSerialize["regressed_at"] = o.RegressedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["regressed_at"] = o.RegressedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.RegressedAtVersion != nil {
		toSerialize["regressed_at_version"] = o.RegressedAtVersion
	}
	if o.ResolvedAt != nil {
		if o.ResolvedAt.Nanosecond() == 0 {
			toSerialize["resolved_at"] = o.ResolvedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["resolved_at"] = o.ResolvedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *IssueStateChangeRegression) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		RegressedAt        *time.Time `json:"regressed_at,omitempty"`
		RegressedAtVersion *string    `json:"regressed_at_version,omitempty"`
		ResolvedAt         *time.Time `json:"resolved_at,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"regressed_at", "regressed_at_version", "resolved_at"})
	} else {
		return err
	}
	o.RegressedAt = all.RegressedAt
	o.RegressedAtVersion = all.RegressedAtVersion
	o.ResolvedAt = all.ResolvedAt

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
