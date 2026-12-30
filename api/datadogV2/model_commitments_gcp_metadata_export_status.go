// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CommitmentsGcpMetadataExportStatus Health of the committed use discount metadata export of a GCP billing account.
type CommitmentsGcpMetadataExportStatus struct {
	// The GCP billing account ID.
	BillingAccountId string `json:"billing_account_id"`
	// Error codes reported for the metadata export. Omitted when there are none.
	ErrorCodes []int32 `json:"error_codes,omitempty"`
	// State of the committed use discount metadata export of a GCP billing account.
	Status CommitmentsGcpMetadataExportState `json:"status"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewCommitmentsGcpMetadataExportStatus instantiates a new CommitmentsGcpMetadataExportStatus object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCommitmentsGcpMetadataExportStatus(billingAccountId string, status CommitmentsGcpMetadataExportState) *CommitmentsGcpMetadataExportStatus {
	this := CommitmentsGcpMetadataExportStatus{}
	this.BillingAccountId = billingAccountId
	this.Status = status
	return &this
}

// NewCommitmentsGcpMetadataExportStatusWithDefaults instantiates a new CommitmentsGcpMetadataExportStatus object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCommitmentsGcpMetadataExportStatusWithDefaults() *CommitmentsGcpMetadataExportStatus {
	this := CommitmentsGcpMetadataExportStatus{}
	return &this
}

// GetBillingAccountId returns the BillingAccountId field value.
func (o *CommitmentsGcpMetadataExportStatus) GetBillingAccountId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.BillingAccountId
}

// GetBillingAccountIdOk returns a tuple with the BillingAccountId field value
// and a boolean to check if the value has been set.
func (o *CommitmentsGcpMetadataExportStatus) GetBillingAccountIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.BillingAccountId, true
}

// SetBillingAccountId sets field value.
func (o *CommitmentsGcpMetadataExportStatus) SetBillingAccountId(v string) {
	o.BillingAccountId = v
}

// GetErrorCodes returns the ErrorCodes field value if set, zero value otherwise.
func (o *CommitmentsGcpMetadataExportStatus) GetErrorCodes() []int32 {
	if o == nil || o.ErrorCodes == nil {
		var ret []int32
		return ret
	}
	return o.ErrorCodes
}

// GetErrorCodesOk returns a tuple with the ErrorCodes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CommitmentsGcpMetadataExportStatus) GetErrorCodesOk() (*[]int32, bool) {
	if o == nil || o.ErrorCodes == nil {
		return nil, false
	}
	return &o.ErrorCodes, true
}

// HasErrorCodes returns a boolean if a field has been set.
func (o *CommitmentsGcpMetadataExportStatus) HasErrorCodes() bool {
	return o != nil && o.ErrorCodes != nil
}

// SetErrorCodes gets a reference to the given []int32 and assigns it to the ErrorCodes field.
func (o *CommitmentsGcpMetadataExportStatus) SetErrorCodes(v []int32) {
	o.ErrorCodes = v
}

// GetStatus returns the Status field value.
func (o *CommitmentsGcpMetadataExportStatus) GetStatus() CommitmentsGcpMetadataExportState {
	if o == nil {
		var ret CommitmentsGcpMetadataExportState
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *CommitmentsGcpMetadataExportStatus) GetStatusOk() (*CommitmentsGcpMetadataExportState, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *CommitmentsGcpMetadataExportStatus) SetStatus(v CommitmentsGcpMetadataExportState) {
	o.Status = v
}

// MarshalJSON serializes the struct using spec logic.
func (o CommitmentsGcpMetadataExportStatus) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["billing_account_id"] = o.BillingAccountId
	if o.ErrorCodes != nil {
		toSerialize["error_codes"] = o.ErrorCodes
	}
	toSerialize["status"] = o.Status

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *CommitmentsGcpMetadataExportStatus) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		BillingAccountId *string                            `json:"billing_account_id"`
		ErrorCodes       []int32                            `json:"error_codes,omitempty"`
		Status           *CommitmentsGcpMetadataExportState `json:"status"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.BillingAccountId == nil {
		return fmt.Errorf("required field billing_account_id missing")
	}
	if all.Status == nil {
		return fmt.Errorf("required field status missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"billing_account_id", "error_codes", "status"})
	} else {
		return err
	}

	hasInvalidField := false
	o.BillingAccountId = *all.BillingAccountId
	o.ErrorCodes = all.ErrorCodes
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
