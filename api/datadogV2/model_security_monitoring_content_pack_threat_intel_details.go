// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityMonitoringContentPackThreatIntelDetails Details for a threat intelligence content pack.
type SecurityMonitoringContentPackThreatIntelDetails struct {
	// The activation status of a content pack.
	CpActivation SecurityMonitoringContentPackActivation `json:"cp_activation"`
	// Timestamp bucket indicating when logs were last collected.
	DataLastSeen NullableSecurityMonitoringContentPackTimestampBucket `json:"data_last_seen"`
	// The installation status of the related integration.
	IntegrationInstalledStatus NullableSecurityMonitoringContentPackIntegrationStatus `json:"integration_installed_status"`
	// Type for threat intelligence content pack details.
	Type SecurityMonitoringContentPackThreatIntelDetailsType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityMonitoringContentPackThreatIntelDetails instantiates a new SecurityMonitoringContentPackThreatIntelDetails object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityMonitoringContentPackThreatIntelDetails(cpActivation SecurityMonitoringContentPackActivation, dataLastSeen NullableSecurityMonitoringContentPackTimestampBucket, integrationInstalledStatus NullableSecurityMonitoringContentPackIntegrationStatus, typeVar SecurityMonitoringContentPackThreatIntelDetailsType) *SecurityMonitoringContentPackThreatIntelDetails {
	this := SecurityMonitoringContentPackThreatIntelDetails{}
	this.CpActivation = cpActivation
	this.DataLastSeen = dataLastSeen
	this.IntegrationInstalledStatus = integrationInstalledStatus
	this.Type = typeVar
	return &this
}

// NewSecurityMonitoringContentPackThreatIntelDetailsWithDefaults instantiates a new SecurityMonitoringContentPackThreatIntelDetails object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityMonitoringContentPackThreatIntelDetailsWithDefaults() *SecurityMonitoringContentPackThreatIntelDetails {
	this := SecurityMonitoringContentPackThreatIntelDetails{}
	return &this
}

// GetCpActivation returns the CpActivation field value.
func (o *SecurityMonitoringContentPackThreatIntelDetails) GetCpActivation() SecurityMonitoringContentPackActivation {
	if o == nil {
		var ret SecurityMonitoringContentPackActivation
		return ret
	}
	return o.CpActivation
}

// GetCpActivationOk returns a tuple with the CpActivation field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringContentPackThreatIntelDetails) GetCpActivationOk() (*SecurityMonitoringContentPackActivation, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CpActivation, true
}

// SetCpActivation sets field value.
func (o *SecurityMonitoringContentPackThreatIntelDetails) SetCpActivation(v SecurityMonitoringContentPackActivation) {
	o.CpActivation = v
}

// GetDataLastSeen returns the DataLastSeen field value.
// If the value is explicit nil, the zero value for SecurityMonitoringContentPackTimestampBucket will be returned.
func (o *SecurityMonitoringContentPackThreatIntelDetails) GetDataLastSeen() SecurityMonitoringContentPackTimestampBucket {
	if o == nil || o.DataLastSeen.Get() == nil {
		var ret SecurityMonitoringContentPackTimestampBucket
		return ret
	}
	return *o.DataLastSeen.Get()
}

// GetDataLastSeenOk returns a tuple with the DataLastSeen field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityMonitoringContentPackThreatIntelDetails) GetDataLastSeenOk() (*SecurityMonitoringContentPackTimestampBucket, bool) {
	if o == nil {
		return nil, false
	}
	return o.DataLastSeen.Get(), o.DataLastSeen.IsSet()
}

// SetDataLastSeen sets field value.
func (o *SecurityMonitoringContentPackThreatIntelDetails) SetDataLastSeen(v SecurityMonitoringContentPackTimestampBucket) {
	o.DataLastSeen.Set(&v)
}

// GetIntegrationInstalledStatus returns the IntegrationInstalledStatus field value.
// If the value is explicit nil, the zero value for SecurityMonitoringContentPackIntegrationStatus will be returned.
func (o *SecurityMonitoringContentPackThreatIntelDetails) GetIntegrationInstalledStatus() SecurityMonitoringContentPackIntegrationStatus {
	if o == nil || o.IntegrationInstalledStatus.Get() == nil {
		var ret SecurityMonitoringContentPackIntegrationStatus
		return ret
	}
	return *o.IntegrationInstalledStatus.Get()
}

// GetIntegrationInstalledStatusOk returns a tuple with the IntegrationInstalledStatus field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityMonitoringContentPackThreatIntelDetails) GetIntegrationInstalledStatusOk() (*SecurityMonitoringContentPackIntegrationStatus, bool) {
	if o == nil {
		return nil, false
	}
	return o.IntegrationInstalledStatus.Get(), o.IntegrationInstalledStatus.IsSet()
}

// SetIntegrationInstalledStatus sets field value.
func (o *SecurityMonitoringContentPackThreatIntelDetails) SetIntegrationInstalledStatus(v SecurityMonitoringContentPackIntegrationStatus) {
	o.IntegrationInstalledStatus.Set(&v)
}

// GetType returns the Type field value.
func (o *SecurityMonitoringContentPackThreatIntelDetails) GetType() SecurityMonitoringContentPackThreatIntelDetailsType {
	if o == nil {
		var ret SecurityMonitoringContentPackThreatIntelDetailsType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringContentPackThreatIntelDetails) GetTypeOk() (*SecurityMonitoringContentPackThreatIntelDetailsType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *SecurityMonitoringContentPackThreatIntelDetails) SetType(v SecurityMonitoringContentPackThreatIntelDetailsType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityMonitoringContentPackThreatIntelDetails) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["cp_activation"] = o.CpActivation
	toSerialize["data_last_seen"] = o.DataLastSeen.Get()
	toSerialize["integration_installed_status"] = o.IntegrationInstalledStatus.Get()
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityMonitoringContentPackThreatIntelDetails) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CpActivation               *SecurityMonitoringContentPackActivation               `json:"cp_activation"`
		DataLastSeen               NullableSecurityMonitoringContentPackTimestampBucket   `json:"data_last_seen"`
		IntegrationInstalledStatus NullableSecurityMonitoringContentPackIntegrationStatus `json:"integration_installed_status"`
		Type                       *SecurityMonitoringContentPackThreatIntelDetailsType   `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.CpActivation == nil {
		return fmt.Errorf("required field cp_activation missing")
	}
	if !all.DataLastSeen.IsSet() {
		return fmt.Errorf("required field data_last_seen missing")
	}
	if !all.IntegrationInstalledStatus.IsSet() {
		return fmt.Errorf("required field integration_installed_status missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"cp_activation", "data_last_seen", "integration_installed_status", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	if !all.CpActivation.IsValid() {
		hasInvalidField = true
	} else {
		o.CpActivation = *all.CpActivation
	}
	if all.DataLastSeen.Get() != nil && !all.DataLastSeen.Get().IsValid() {
		hasInvalidField = true
	} else {
		o.DataLastSeen = all.DataLastSeen
	}
	if all.IntegrationInstalledStatus.Get() != nil && !all.IntegrationInstalledStatus.Get().IsValid() {
		hasInvalidField = true
	} else {
		o.IntegrationInstalledStatus = all.IntegrationInstalledStatus
	}
	if !all.Type.IsValid() {
		hasInvalidField = true
	} else {
		o.Type = *all.Type
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
