// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// SecurityMonitoringBatchMigrationResourceLogCoverage How many of the logs the translated rule matches are analyzed by Cloud SIEM.
type SecurityMonitoringBatchMigrationResourceLogCoverage struct {
	// When the counts were computed, in RFC 3339 format.
	CreatedAt time.Time `json:"created_at"`
	// One entry per counted query, in the order of the rule's queries.
	Queries []SecurityMonitoringBatchMigrationResourceLogCoverageQuery `json:"queries"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityMonitoringBatchMigrationResourceLogCoverage instantiates a new SecurityMonitoringBatchMigrationResourceLogCoverage object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityMonitoringBatchMigrationResourceLogCoverage(createdAt time.Time, queries []SecurityMonitoringBatchMigrationResourceLogCoverageQuery) *SecurityMonitoringBatchMigrationResourceLogCoverage {
	this := SecurityMonitoringBatchMigrationResourceLogCoverage{}
	this.CreatedAt = createdAt
	this.Queries = queries
	return &this
}

// NewSecurityMonitoringBatchMigrationResourceLogCoverageWithDefaults instantiates a new SecurityMonitoringBatchMigrationResourceLogCoverage object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityMonitoringBatchMigrationResourceLogCoverageWithDefaults() *SecurityMonitoringBatchMigrationResourceLogCoverage {
	this := SecurityMonitoringBatchMigrationResourceLogCoverage{}
	return &this
}

// GetCreatedAt returns the CreatedAt field value.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverage) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverage) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverage) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// GetQueries returns the Queries field value.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverage) GetQueries() []SecurityMonitoringBatchMigrationResourceLogCoverageQuery {
	if o == nil {
		var ret []SecurityMonitoringBatchMigrationResourceLogCoverageQuery
		return ret
	}
	return o.Queries
}

// GetQueriesOk returns a tuple with the Queries field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverage) GetQueriesOk() (*[]SecurityMonitoringBatchMigrationResourceLogCoverageQuery, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Queries, true
}

// SetQueries sets field value.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverage) SetQueries(v []SecurityMonitoringBatchMigrationResourceLogCoverageQuery) {
	o.Queries = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityMonitoringBatchMigrationResourceLogCoverage) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.CreatedAt.Nanosecond() == 0 {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["queries"] = o.Queries

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverage) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CreatedAt *time.Time                                                  `json:"created_at"`
		Queries   *[]SecurityMonitoringBatchMigrationResourceLogCoverageQuery `json:"queries"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.CreatedAt == nil {
		return fmt.Errorf("required field created_at missing")
	}
	if all.Queries == nil {
		return fmt.Errorf("required field queries missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"created_at", "queries"})
	} else {
		return err
	}
	o.CreatedAt = *all.CreatedAt
	o.Queries = *all.Queries

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}

// NullableSecurityMonitoringBatchMigrationResourceLogCoverage handles when a null is used for SecurityMonitoringBatchMigrationResourceLogCoverage.
type NullableSecurityMonitoringBatchMigrationResourceLogCoverage struct {
	value *SecurityMonitoringBatchMigrationResourceLogCoverage
	isSet bool
}

// Get returns the associated value.
func (v NullableSecurityMonitoringBatchMigrationResourceLogCoverage) Get() *SecurityMonitoringBatchMigrationResourceLogCoverage {
	return v.value
}

// Set changes the value and indicates it's been called.
func (v *NullableSecurityMonitoringBatchMigrationResourceLogCoverage) Set(val *SecurityMonitoringBatchMigrationResourceLogCoverage) {
	v.value = val
	v.isSet = true
}

// IsSet returns whether Set has been called.
func (v NullableSecurityMonitoringBatchMigrationResourceLogCoverage) IsSet() bool {
	return v.isSet
}

// Unset sets the value to nil and resets the set flag/
func (v *NullableSecurityMonitoringBatchMigrationResourceLogCoverage) Unset() {
	v.value = nil
	v.isSet = false
}

// NewNullableSecurityMonitoringBatchMigrationResourceLogCoverage initializes the struct as if Set has been called.
func NewNullableSecurityMonitoringBatchMigrationResourceLogCoverage(val *SecurityMonitoringBatchMigrationResourceLogCoverage) *NullableSecurityMonitoringBatchMigrationResourceLogCoverage {
	return &NullableSecurityMonitoringBatchMigrationResourceLogCoverage{value: val, isSet: true}
}

// MarshalJSON serializes the associated value.
func (v NullableSecurityMonitoringBatchMigrationResourceLogCoverage) MarshalJSON() ([]byte, error) {
	return datadog.Marshal(v.value)
}

// UnmarshalJSON deserializes the payload and sets the flag as if Set has been called.
func (v *NullableSecurityMonitoringBatchMigrationResourceLogCoverage) UnmarshalJSON(src []byte) error {
	v.isSet = true

	// this object is nullable so check if the payload is null or empty string
	if string(src) == "" || string(src) == "{}" {
		return nil
	}

	return datadog.Unmarshal(src, &v.value)
}
