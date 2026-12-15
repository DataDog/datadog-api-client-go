// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// AWSManagedPolicyValidationResponseAttributes Attributes for an AWS managed policy validation response.
type AWSManagedPolicyValidationResponseAttributes struct {
	// Name of the IAM role or IAM user that was checked. Omitted when Datadog could not determine it.
	IamIdentityName *string `json:"iam_identity_name,omitempty"`
	// Result of the managed policy check. `VALIDATION_STATUS_OK` means the policy is attached and
	// `VALIDATION_STATUS_MISSING_POLICY` means it is not. `VALIDATION_STATUS_CREDENTIAL_ERROR` and
	// `VALIDATION_STATUS_PERMISSION_ERROR` mean Datadog could not complete the check because it could
	// not assume the integration's credentials or was not allowed to list its attached policies.
	// `VALIDATION_STATUS_UNSPECIFIED` is the default value and is not returned for a completed check;
	// treat it as an unknown result.
	Status AWSManagedPolicyValidationStatus `json:"status"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAWSManagedPolicyValidationResponseAttributes instantiates a new AWSManagedPolicyValidationResponseAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAWSManagedPolicyValidationResponseAttributes(status AWSManagedPolicyValidationStatus) *AWSManagedPolicyValidationResponseAttributes {
	this := AWSManagedPolicyValidationResponseAttributes{}
	this.Status = status
	return &this
}

// NewAWSManagedPolicyValidationResponseAttributesWithDefaults instantiates a new AWSManagedPolicyValidationResponseAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAWSManagedPolicyValidationResponseAttributesWithDefaults() *AWSManagedPolicyValidationResponseAttributes {
	this := AWSManagedPolicyValidationResponseAttributes{}
	return &this
}

// GetIamIdentityName returns the IamIdentityName field value if set, zero value otherwise.
func (o *AWSManagedPolicyValidationResponseAttributes) GetIamIdentityName() string {
	if o == nil || o.IamIdentityName == nil {
		var ret string
		return ret
	}
	return *o.IamIdentityName
}

// GetIamIdentityNameOk returns a tuple with the IamIdentityName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AWSManagedPolicyValidationResponseAttributes) GetIamIdentityNameOk() (*string, bool) {
	if o == nil || o.IamIdentityName == nil {
		return nil, false
	}
	return o.IamIdentityName, true
}

// HasIamIdentityName returns a boolean if a field has been set.
func (o *AWSManagedPolicyValidationResponseAttributes) HasIamIdentityName() bool {
	return o != nil && o.IamIdentityName != nil
}

// SetIamIdentityName gets a reference to the given string and assigns it to the IamIdentityName field.
func (o *AWSManagedPolicyValidationResponseAttributes) SetIamIdentityName(v string) {
	o.IamIdentityName = &v
}

// GetStatus returns the Status field value.
func (o *AWSManagedPolicyValidationResponseAttributes) GetStatus() AWSManagedPolicyValidationStatus {
	if o == nil {
		var ret AWSManagedPolicyValidationStatus
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *AWSManagedPolicyValidationResponseAttributes) GetStatusOk() (*AWSManagedPolicyValidationStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *AWSManagedPolicyValidationResponseAttributes) SetStatus(v AWSManagedPolicyValidationStatus) {
	o.Status = v
}

// MarshalJSON serializes the struct using spec logic.
func (o AWSManagedPolicyValidationResponseAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.IamIdentityName != nil {
		toSerialize["iam_identity_name"] = o.IamIdentityName
	}
	toSerialize["status"] = o.Status

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AWSManagedPolicyValidationResponseAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		IamIdentityName *string                           `json:"iam_identity_name,omitempty"`
		Status          *AWSManagedPolicyValidationStatus `json:"status"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Status == nil {
		return fmt.Errorf("required field status missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"iam_identity_name", "status"})
	} else {
		return err
	}

	hasInvalidField := false
	o.IamIdentityName = all.IamIdentityName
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
