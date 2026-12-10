// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSituationalKnowledgeCount The number of entries in one group. Only the grouped-by fields are set.
type SecurityAgentSituationalKnowledgeCount struct {
	// The UUID of the user who saved the entries, when grouping by `author_uuid`.
	AuthorUuid *string `json:"author_uuid,omitempty"`
	// The number of entries in the group.
	Count int64 `json:"count"`
	// Whether the entries are expired, when grouping by `expired`.
	Expired *bool `json:"expired,omitempty"`
	// The status of an entry. Bits Security Analyst reads `enabled` entries only. `pending_approval` marks an entry
	// Bits Security Analyst suggested, which waits for review. `deleted` is only returned by the delete endpoint.
	Status *SecurityAgentSituationalKnowledgeStatus `json:"status,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentSituationalKnowledgeCount instantiates a new SecurityAgentSituationalKnowledgeCount object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentSituationalKnowledgeCount(count int64) *SecurityAgentSituationalKnowledgeCount {
	this := SecurityAgentSituationalKnowledgeCount{}
	this.Count = count
	return &this
}

// NewSecurityAgentSituationalKnowledgeCountWithDefaults instantiates a new SecurityAgentSituationalKnowledgeCount object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentSituationalKnowledgeCountWithDefaults() *SecurityAgentSituationalKnowledgeCount {
	this := SecurityAgentSituationalKnowledgeCount{}
	return &this
}

// GetAuthorUuid returns the AuthorUuid field value if set, zero value otherwise.
func (o *SecurityAgentSituationalKnowledgeCount) GetAuthorUuid() string {
	if o == nil || o.AuthorUuid == nil {
		var ret string
		return ret
	}
	return *o.AuthorUuid
}

// GetAuthorUuidOk returns a tuple with the AuthorUuid field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeCount) GetAuthorUuidOk() (*string, bool) {
	if o == nil || o.AuthorUuid == nil {
		return nil, false
	}
	return o.AuthorUuid, true
}

// HasAuthorUuid returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeCount) HasAuthorUuid() bool {
	return o != nil && o.AuthorUuid != nil
}

// SetAuthorUuid gets a reference to the given string and assigns it to the AuthorUuid field.
func (o *SecurityAgentSituationalKnowledgeCount) SetAuthorUuid(v string) {
	o.AuthorUuid = &v
}

// GetCount returns the Count field value.
func (o *SecurityAgentSituationalKnowledgeCount) GetCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Count
}

// GetCountOk returns a tuple with the Count field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeCount) GetCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Count, true
}

// SetCount sets field value.
func (o *SecurityAgentSituationalKnowledgeCount) SetCount(v int64) {
	o.Count = v
}

// GetExpired returns the Expired field value if set, zero value otherwise.
func (o *SecurityAgentSituationalKnowledgeCount) GetExpired() bool {
	if o == nil || o.Expired == nil {
		var ret bool
		return ret
	}
	return *o.Expired
}

// GetExpiredOk returns a tuple with the Expired field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeCount) GetExpiredOk() (*bool, bool) {
	if o == nil || o.Expired == nil {
		return nil, false
	}
	return o.Expired, true
}

// HasExpired returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeCount) HasExpired() bool {
	return o != nil && o.Expired != nil
}

// SetExpired gets a reference to the given bool and assigns it to the Expired field.
func (o *SecurityAgentSituationalKnowledgeCount) SetExpired(v bool) {
	o.Expired = &v
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *SecurityAgentSituationalKnowledgeCount) GetStatus() SecurityAgentSituationalKnowledgeStatus {
	if o == nil || o.Status == nil {
		var ret SecurityAgentSituationalKnowledgeStatus
		return ret
	}
	return *o.Status
}

// GetStatusOk returns a tuple with the Status field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeCount) GetStatusOk() (*SecurityAgentSituationalKnowledgeStatus, bool) {
	if o == nil || o.Status == nil {
		return nil, false
	}
	return o.Status, true
}

// HasStatus returns a boolean if a field has been set.
func (o *SecurityAgentSituationalKnowledgeCount) HasStatus() bool {
	return o != nil && o.Status != nil
}

// SetStatus gets a reference to the given SecurityAgentSituationalKnowledgeStatus and assigns it to the Status field.
func (o *SecurityAgentSituationalKnowledgeCount) SetStatus(v SecurityAgentSituationalKnowledgeStatus) {
	o.Status = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentSituationalKnowledgeCount) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.AuthorUuid != nil {
		toSerialize["author_uuid"] = o.AuthorUuid
	}
	toSerialize["count"] = o.Count
	if o.Expired != nil {
		toSerialize["expired"] = o.Expired
	}
	if o.Status != nil {
		toSerialize["status"] = o.Status
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentSituationalKnowledgeCount) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AuthorUuid *string                                  `json:"author_uuid,omitempty"`
		Count      *int64                                   `json:"count"`
		Expired    *bool                                    `json:"expired,omitempty"`
		Status     *SecurityAgentSituationalKnowledgeStatus `json:"status,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Count == nil {
		return fmt.Errorf("required field count missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"author_uuid", "count", "expired", "status"})
	} else {
		return err
	}

	hasInvalidField := false
	o.AuthorUuid = all.AuthorUuid
	o.Count = *all.Count
	o.Expired = all.Expired
	if all.Status != nil && !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = all.Status
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
