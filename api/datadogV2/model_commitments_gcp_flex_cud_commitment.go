// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CommitmentsGcpFlexCUDCommitment GCP Flex committed use discount details.
type CommitmentsGcpFlexCUDCommitment struct {
	// The unique identifier of the commitment.
	CommitmentId string `json:"commitment_id"`
	// The hourly committed spend for the commitment. Omitted when the metadata export is unavailable.
	CommittedSpendPerHour *float64 `json:"committed_spend_per_hour,omitempty"`
	// The SKU description of the commitment. Omitted when the metadata export is unavailable.
	Description *string `json:"description,omitempty"`
	// The expiration date of the commitment. Omitted when unknown.
	ExpirationDate *string `json:"expiration_date,omitempty"`
	// The start date of the commitment. Omitted when unknown.
	StartDate *string `json:"start_date,omitempty"`
	// The commitment term in whole months. Omitted when the term is unknown.
	TermLengthMonths *int64 `json:"term_length_months,omitempty"`
	// The utilization percentage of the commitment, from 0 to 100.
	Utilization *float64 `json:"utilization,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewCommitmentsGcpFlexCUDCommitment instantiates a new CommitmentsGcpFlexCUDCommitment object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCommitmentsGcpFlexCUDCommitment(commitmentId string) *CommitmentsGcpFlexCUDCommitment {
	this := CommitmentsGcpFlexCUDCommitment{}
	this.CommitmentId = commitmentId
	return &this
}

// NewCommitmentsGcpFlexCUDCommitmentWithDefaults instantiates a new CommitmentsGcpFlexCUDCommitment object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCommitmentsGcpFlexCUDCommitmentWithDefaults() *CommitmentsGcpFlexCUDCommitment {
	this := CommitmentsGcpFlexCUDCommitment{}
	return &this
}

// GetCommitmentId returns the CommitmentId field value.
func (o *CommitmentsGcpFlexCUDCommitment) GetCommitmentId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.CommitmentId
}

// GetCommitmentIdOk returns a tuple with the CommitmentId field value
// and a boolean to check if the value has been set.
func (o *CommitmentsGcpFlexCUDCommitment) GetCommitmentIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CommitmentId, true
}

// SetCommitmentId sets field value.
func (o *CommitmentsGcpFlexCUDCommitment) SetCommitmentId(v string) {
	o.CommitmentId = v
}

// GetCommittedSpendPerHour returns the CommittedSpendPerHour field value if set, zero value otherwise.
func (o *CommitmentsGcpFlexCUDCommitment) GetCommittedSpendPerHour() float64 {
	if o == nil || o.CommittedSpendPerHour == nil {
		var ret float64
		return ret
	}
	return *o.CommittedSpendPerHour
}

// GetCommittedSpendPerHourOk returns a tuple with the CommittedSpendPerHour field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CommitmentsGcpFlexCUDCommitment) GetCommittedSpendPerHourOk() (*float64, bool) {
	if o == nil || o.CommittedSpendPerHour == nil {
		return nil, false
	}
	return o.CommittedSpendPerHour, true
}

// HasCommittedSpendPerHour returns a boolean if a field has been set.
func (o *CommitmentsGcpFlexCUDCommitment) HasCommittedSpendPerHour() bool {
	return o != nil && o.CommittedSpendPerHour != nil
}

// SetCommittedSpendPerHour gets a reference to the given float64 and assigns it to the CommittedSpendPerHour field.
func (o *CommitmentsGcpFlexCUDCommitment) SetCommittedSpendPerHour(v float64) {
	o.CommittedSpendPerHour = &v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *CommitmentsGcpFlexCUDCommitment) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CommitmentsGcpFlexCUDCommitment) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *CommitmentsGcpFlexCUDCommitment) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *CommitmentsGcpFlexCUDCommitment) SetDescription(v string) {
	o.Description = &v
}

// GetExpirationDate returns the ExpirationDate field value if set, zero value otherwise.
func (o *CommitmentsGcpFlexCUDCommitment) GetExpirationDate() string {
	if o == nil || o.ExpirationDate == nil {
		var ret string
		return ret
	}
	return *o.ExpirationDate
}

// GetExpirationDateOk returns a tuple with the ExpirationDate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CommitmentsGcpFlexCUDCommitment) GetExpirationDateOk() (*string, bool) {
	if o == nil || o.ExpirationDate == nil {
		return nil, false
	}
	return o.ExpirationDate, true
}

// HasExpirationDate returns a boolean if a field has been set.
func (o *CommitmentsGcpFlexCUDCommitment) HasExpirationDate() bool {
	return o != nil && o.ExpirationDate != nil
}

// SetExpirationDate gets a reference to the given string and assigns it to the ExpirationDate field.
func (o *CommitmentsGcpFlexCUDCommitment) SetExpirationDate(v string) {
	o.ExpirationDate = &v
}

// GetStartDate returns the StartDate field value if set, zero value otherwise.
func (o *CommitmentsGcpFlexCUDCommitment) GetStartDate() string {
	if o == nil || o.StartDate == nil {
		var ret string
		return ret
	}
	return *o.StartDate
}

// GetStartDateOk returns a tuple with the StartDate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CommitmentsGcpFlexCUDCommitment) GetStartDateOk() (*string, bool) {
	if o == nil || o.StartDate == nil {
		return nil, false
	}
	return o.StartDate, true
}

// HasStartDate returns a boolean if a field has been set.
func (o *CommitmentsGcpFlexCUDCommitment) HasStartDate() bool {
	return o != nil && o.StartDate != nil
}

// SetStartDate gets a reference to the given string and assigns it to the StartDate field.
func (o *CommitmentsGcpFlexCUDCommitment) SetStartDate(v string) {
	o.StartDate = &v
}

// GetTermLengthMonths returns the TermLengthMonths field value if set, zero value otherwise.
func (o *CommitmentsGcpFlexCUDCommitment) GetTermLengthMonths() int64 {
	if o == nil || o.TermLengthMonths == nil {
		var ret int64
		return ret
	}
	return *o.TermLengthMonths
}

// GetTermLengthMonthsOk returns a tuple with the TermLengthMonths field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CommitmentsGcpFlexCUDCommitment) GetTermLengthMonthsOk() (*int64, bool) {
	if o == nil || o.TermLengthMonths == nil {
		return nil, false
	}
	return o.TermLengthMonths, true
}

// HasTermLengthMonths returns a boolean if a field has been set.
func (o *CommitmentsGcpFlexCUDCommitment) HasTermLengthMonths() bool {
	return o != nil && o.TermLengthMonths != nil
}

// SetTermLengthMonths gets a reference to the given int64 and assigns it to the TermLengthMonths field.
func (o *CommitmentsGcpFlexCUDCommitment) SetTermLengthMonths(v int64) {
	o.TermLengthMonths = &v
}

// GetUtilization returns the Utilization field value if set, zero value otherwise.
func (o *CommitmentsGcpFlexCUDCommitment) GetUtilization() float64 {
	if o == nil || o.Utilization == nil {
		var ret float64
		return ret
	}
	return *o.Utilization
}

// GetUtilizationOk returns a tuple with the Utilization field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CommitmentsGcpFlexCUDCommitment) GetUtilizationOk() (*float64, bool) {
	if o == nil || o.Utilization == nil {
		return nil, false
	}
	return o.Utilization, true
}

// HasUtilization returns a boolean if a field has been set.
func (o *CommitmentsGcpFlexCUDCommitment) HasUtilization() bool {
	return o != nil && o.Utilization != nil
}

// SetUtilization gets a reference to the given float64 and assigns it to the Utilization field.
func (o *CommitmentsGcpFlexCUDCommitment) SetUtilization(v float64) {
	o.Utilization = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o CommitmentsGcpFlexCUDCommitment) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["commitment_id"] = o.CommitmentId
	if o.CommittedSpendPerHour != nil {
		toSerialize["committed_spend_per_hour"] = o.CommittedSpendPerHour
	}
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}
	if o.ExpirationDate != nil {
		toSerialize["expiration_date"] = o.ExpirationDate
	}
	if o.StartDate != nil {
		toSerialize["start_date"] = o.StartDate
	}
	if o.TermLengthMonths != nil {
		toSerialize["term_length_months"] = o.TermLengthMonths
	}
	if o.Utilization != nil {
		toSerialize["utilization"] = o.Utilization
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *CommitmentsGcpFlexCUDCommitment) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CommitmentId          *string  `json:"commitment_id"`
		CommittedSpendPerHour *float64 `json:"committed_spend_per_hour,omitempty"`
		Description           *string  `json:"description,omitempty"`
		ExpirationDate        *string  `json:"expiration_date,omitempty"`
		StartDate             *string  `json:"start_date,omitempty"`
		TermLengthMonths      *int64   `json:"term_length_months,omitempty"`
		Utilization           *float64 `json:"utilization,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.CommitmentId == nil {
		return fmt.Errorf("required field commitment_id missing")
	}
	o.CommitmentId = *all.CommitmentId
	o.CommittedSpendPerHour = all.CommittedSpendPerHour
	o.Description = all.Description
	o.ExpirationDate = all.ExpirationDate
	o.StartDate = all.StartDate
	o.TermLengthMonths = all.TermLengthMonths
	o.Utilization = all.Utilization

	return nil
}
