// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityEntityIdentityAttributes Identity-provider attributes associated with the entity.
// Every field is optional and only present when the underlying identity source provides it.
// Array-valued fields can hold multiple values when several identity sources map to the same entity.
type SecurityEntityIdentityAttributes struct {
	// Account statuses reported by identity providers.
	AccountStatus []string `json:"accountStatus,omitempty"`
	// Account status details reported by identity providers.
	AccountStatusDetail []string `json:"accountStatusDetail,omitempty"`
	// Timestamps at which the identity was created, one per identity source.
	CreationTime []int64 `json:"creationTime,omitempty"`
	// Departments reported by identity providers.
	Department []string `json:"department,omitempty"`
	// Identity providers that surfaced this entity.
	IdentitySource []string `json:"identitySource,omitempty"`
	// Job titles reported by identity providers.
	JobTitle []string `json:"jobTitle,omitempty"`
	// Timestamps of the last password change, one per identity source.
	LastPasswordChange []int64 `json:"lastPasswordChange,omitempty"`
	// Timestamps at which the identity was last seen, one per identity source.
	LastSeen []int64 `json:"lastSeen,omitempty"`
	// MFA enforcement flags reported by identity providers.
	MfaEnforced []string `json:"mfaEnforced,omitempty"`
	// MFA enrollment flags reported by identity providers.
	MfaEnrolled []string `json:"mfaEnrolled,omitempty"`
	// Office locations reported by identity providers.
	OfficeLocation []string `json:"officeLocation,omitempty"`
	// Principal identifier used by the identity provider.
	PrincipalId *string `json:"principalId,omitempty"`
	// User types reported by identity providers.
	UserType []string `json:"userType,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityEntityIdentityAttributes instantiates a new SecurityEntityIdentityAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityEntityIdentityAttributes() *SecurityEntityIdentityAttributes {
	this := SecurityEntityIdentityAttributes{}
	return &this
}

// NewSecurityEntityIdentityAttributesWithDefaults instantiates a new SecurityEntityIdentityAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityEntityIdentityAttributesWithDefaults() *SecurityEntityIdentityAttributes {
	this := SecurityEntityIdentityAttributes{}
	return &this
}

// GetAccountStatus returns the AccountStatus field value if set, zero value otherwise.
func (o *SecurityEntityIdentityAttributes) GetAccountStatus() []string {
	if o == nil || o.AccountStatus == nil {
		var ret []string
		return ret
	}
	return o.AccountStatus
}

// GetAccountStatusOk returns a tuple with the AccountStatus field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityEntityIdentityAttributes) GetAccountStatusOk() (*[]string, bool) {
	if o == nil || o.AccountStatus == nil {
		return nil, false
	}
	return &o.AccountStatus, true
}

// HasAccountStatus returns a boolean if a field has been set.
func (o *SecurityEntityIdentityAttributes) HasAccountStatus() bool {
	return o != nil && o.AccountStatus != nil
}

// SetAccountStatus gets a reference to the given []string and assigns it to the AccountStatus field.
func (o *SecurityEntityIdentityAttributes) SetAccountStatus(v []string) {
	o.AccountStatus = v
}

// GetAccountStatusDetail returns the AccountStatusDetail field value if set, zero value otherwise.
func (o *SecurityEntityIdentityAttributes) GetAccountStatusDetail() []string {
	if o == nil || o.AccountStatusDetail == nil {
		var ret []string
		return ret
	}
	return o.AccountStatusDetail
}

// GetAccountStatusDetailOk returns a tuple with the AccountStatusDetail field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityEntityIdentityAttributes) GetAccountStatusDetailOk() (*[]string, bool) {
	if o == nil || o.AccountStatusDetail == nil {
		return nil, false
	}
	return &o.AccountStatusDetail, true
}

// HasAccountStatusDetail returns a boolean if a field has been set.
func (o *SecurityEntityIdentityAttributes) HasAccountStatusDetail() bool {
	return o != nil && o.AccountStatusDetail != nil
}

// SetAccountStatusDetail gets a reference to the given []string and assigns it to the AccountStatusDetail field.
func (o *SecurityEntityIdentityAttributes) SetAccountStatusDetail(v []string) {
	o.AccountStatusDetail = v
}

// GetCreationTime returns the CreationTime field value if set, zero value otherwise.
func (o *SecurityEntityIdentityAttributes) GetCreationTime() []int64 {
	if o == nil || o.CreationTime == nil {
		var ret []int64
		return ret
	}
	return o.CreationTime
}

// GetCreationTimeOk returns a tuple with the CreationTime field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityEntityIdentityAttributes) GetCreationTimeOk() (*[]int64, bool) {
	if o == nil || o.CreationTime == nil {
		return nil, false
	}
	return &o.CreationTime, true
}

// HasCreationTime returns a boolean if a field has been set.
func (o *SecurityEntityIdentityAttributes) HasCreationTime() bool {
	return o != nil && o.CreationTime != nil
}

// SetCreationTime gets a reference to the given []int64 and assigns it to the CreationTime field.
func (o *SecurityEntityIdentityAttributes) SetCreationTime(v []int64) {
	o.CreationTime = v
}

// GetDepartment returns the Department field value if set, zero value otherwise.
func (o *SecurityEntityIdentityAttributes) GetDepartment() []string {
	if o == nil || o.Department == nil {
		var ret []string
		return ret
	}
	return o.Department
}

// GetDepartmentOk returns a tuple with the Department field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityEntityIdentityAttributes) GetDepartmentOk() (*[]string, bool) {
	if o == nil || o.Department == nil {
		return nil, false
	}
	return &o.Department, true
}

// HasDepartment returns a boolean if a field has been set.
func (o *SecurityEntityIdentityAttributes) HasDepartment() bool {
	return o != nil && o.Department != nil
}

// SetDepartment gets a reference to the given []string and assigns it to the Department field.
func (o *SecurityEntityIdentityAttributes) SetDepartment(v []string) {
	o.Department = v
}

// GetIdentitySource returns the IdentitySource field value if set, zero value otherwise.
func (o *SecurityEntityIdentityAttributes) GetIdentitySource() []string {
	if o == nil || o.IdentitySource == nil {
		var ret []string
		return ret
	}
	return o.IdentitySource
}

// GetIdentitySourceOk returns a tuple with the IdentitySource field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityEntityIdentityAttributes) GetIdentitySourceOk() (*[]string, bool) {
	if o == nil || o.IdentitySource == nil {
		return nil, false
	}
	return &o.IdentitySource, true
}

// HasIdentitySource returns a boolean if a field has been set.
func (o *SecurityEntityIdentityAttributes) HasIdentitySource() bool {
	return o != nil && o.IdentitySource != nil
}

// SetIdentitySource gets a reference to the given []string and assigns it to the IdentitySource field.
func (o *SecurityEntityIdentityAttributes) SetIdentitySource(v []string) {
	o.IdentitySource = v
}

// GetJobTitle returns the JobTitle field value if set, zero value otherwise.
func (o *SecurityEntityIdentityAttributes) GetJobTitle() []string {
	if o == nil || o.JobTitle == nil {
		var ret []string
		return ret
	}
	return o.JobTitle
}

// GetJobTitleOk returns a tuple with the JobTitle field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityEntityIdentityAttributes) GetJobTitleOk() (*[]string, bool) {
	if o == nil || o.JobTitle == nil {
		return nil, false
	}
	return &o.JobTitle, true
}

// HasJobTitle returns a boolean if a field has been set.
func (o *SecurityEntityIdentityAttributes) HasJobTitle() bool {
	return o != nil && o.JobTitle != nil
}

// SetJobTitle gets a reference to the given []string and assigns it to the JobTitle field.
func (o *SecurityEntityIdentityAttributes) SetJobTitle(v []string) {
	o.JobTitle = v
}

// GetLastPasswordChange returns the LastPasswordChange field value if set, zero value otherwise.
func (o *SecurityEntityIdentityAttributes) GetLastPasswordChange() []int64 {
	if o == nil || o.LastPasswordChange == nil {
		var ret []int64
		return ret
	}
	return o.LastPasswordChange
}

// GetLastPasswordChangeOk returns a tuple with the LastPasswordChange field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityEntityIdentityAttributes) GetLastPasswordChangeOk() (*[]int64, bool) {
	if o == nil || o.LastPasswordChange == nil {
		return nil, false
	}
	return &o.LastPasswordChange, true
}

// HasLastPasswordChange returns a boolean if a field has been set.
func (o *SecurityEntityIdentityAttributes) HasLastPasswordChange() bool {
	return o != nil && o.LastPasswordChange != nil
}

// SetLastPasswordChange gets a reference to the given []int64 and assigns it to the LastPasswordChange field.
func (o *SecurityEntityIdentityAttributes) SetLastPasswordChange(v []int64) {
	o.LastPasswordChange = v
}

// GetLastSeen returns the LastSeen field value if set, zero value otherwise.
func (o *SecurityEntityIdentityAttributes) GetLastSeen() []int64 {
	if o == nil || o.LastSeen == nil {
		var ret []int64
		return ret
	}
	return o.LastSeen
}

// GetLastSeenOk returns a tuple with the LastSeen field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityEntityIdentityAttributes) GetLastSeenOk() (*[]int64, bool) {
	if o == nil || o.LastSeen == nil {
		return nil, false
	}
	return &o.LastSeen, true
}

// HasLastSeen returns a boolean if a field has been set.
func (o *SecurityEntityIdentityAttributes) HasLastSeen() bool {
	return o != nil && o.LastSeen != nil
}

// SetLastSeen gets a reference to the given []int64 and assigns it to the LastSeen field.
func (o *SecurityEntityIdentityAttributes) SetLastSeen(v []int64) {
	o.LastSeen = v
}

// GetMfaEnforced returns the MfaEnforced field value if set, zero value otherwise.
func (o *SecurityEntityIdentityAttributes) GetMfaEnforced() []string {
	if o == nil || o.MfaEnforced == nil {
		var ret []string
		return ret
	}
	return o.MfaEnforced
}

// GetMfaEnforcedOk returns a tuple with the MfaEnforced field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityEntityIdentityAttributes) GetMfaEnforcedOk() (*[]string, bool) {
	if o == nil || o.MfaEnforced == nil {
		return nil, false
	}
	return &o.MfaEnforced, true
}

// HasMfaEnforced returns a boolean if a field has been set.
func (o *SecurityEntityIdentityAttributes) HasMfaEnforced() bool {
	return o != nil && o.MfaEnforced != nil
}

// SetMfaEnforced gets a reference to the given []string and assigns it to the MfaEnforced field.
func (o *SecurityEntityIdentityAttributes) SetMfaEnforced(v []string) {
	o.MfaEnforced = v
}

// GetMfaEnrolled returns the MfaEnrolled field value if set, zero value otherwise.
func (o *SecurityEntityIdentityAttributes) GetMfaEnrolled() []string {
	if o == nil || o.MfaEnrolled == nil {
		var ret []string
		return ret
	}
	return o.MfaEnrolled
}

// GetMfaEnrolledOk returns a tuple with the MfaEnrolled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityEntityIdentityAttributes) GetMfaEnrolledOk() (*[]string, bool) {
	if o == nil || o.MfaEnrolled == nil {
		return nil, false
	}
	return &o.MfaEnrolled, true
}

// HasMfaEnrolled returns a boolean if a field has been set.
func (o *SecurityEntityIdentityAttributes) HasMfaEnrolled() bool {
	return o != nil && o.MfaEnrolled != nil
}

// SetMfaEnrolled gets a reference to the given []string and assigns it to the MfaEnrolled field.
func (o *SecurityEntityIdentityAttributes) SetMfaEnrolled(v []string) {
	o.MfaEnrolled = v
}

// GetOfficeLocation returns the OfficeLocation field value if set, zero value otherwise.
func (o *SecurityEntityIdentityAttributes) GetOfficeLocation() []string {
	if o == nil || o.OfficeLocation == nil {
		var ret []string
		return ret
	}
	return o.OfficeLocation
}

// GetOfficeLocationOk returns a tuple with the OfficeLocation field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityEntityIdentityAttributes) GetOfficeLocationOk() (*[]string, bool) {
	if o == nil || o.OfficeLocation == nil {
		return nil, false
	}
	return &o.OfficeLocation, true
}

// HasOfficeLocation returns a boolean if a field has been set.
func (o *SecurityEntityIdentityAttributes) HasOfficeLocation() bool {
	return o != nil && o.OfficeLocation != nil
}

// SetOfficeLocation gets a reference to the given []string and assigns it to the OfficeLocation field.
func (o *SecurityEntityIdentityAttributes) SetOfficeLocation(v []string) {
	o.OfficeLocation = v
}

// GetPrincipalId returns the PrincipalId field value if set, zero value otherwise.
func (o *SecurityEntityIdentityAttributes) GetPrincipalId() string {
	if o == nil || o.PrincipalId == nil {
		var ret string
		return ret
	}
	return *o.PrincipalId
}

// GetPrincipalIdOk returns a tuple with the PrincipalId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityEntityIdentityAttributes) GetPrincipalIdOk() (*string, bool) {
	if o == nil || o.PrincipalId == nil {
		return nil, false
	}
	return o.PrincipalId, true
}

// HasPrincipalId returns a boolean if a field has been set.
func (o *SecurityEntityIdentityAttributes) HasPrincipalId() bool {
	return o != nil && o.PrincipalId != nil
}

// SetPrincipalId gets a reference to the given string and assigns it to the PrincipalId field.
func (o *SecurityEntityIdentityAttributes) SetPrincipalId(v string) {
	o.PrincipalId = &v
}

// GetUserType returns the UserType field value if set, zero value otherwise.
func (o *SecurityEntityIdentityAttributes) GetUserType() []string {
	if o == nil || o.UserType == nil {
		var ret []string
		return ret
	}
	return o.UserType
}

// GetUserTypeOk returns a tuple with the UserType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityEntityIdentityAttributes) GetUserTypeOk() (*[]string, bool) {
	if o == nil || o.UserType == nil {
		return nil, false
	}
	return &o.UserType, true
}

// HasUserType returns a boolean if a field has been set.
func (o *SecurityEntityIdentityAttributes) HasUserType() bool {
	return o != nil && o.UserType != nil
}

// SetUserType gets a reference to the given []string and assigns it to the UserType field.
func (o *SecurityEntityIdentityAttributes) SetUserType(v []string) {
	o.UserType = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityEntityIdentityAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.AccountStatus != nil {
		toSerialize["accountStatus"] = o.AccountStatus
	}
	if o.AccountStatusDetail != nil {
		toSerialize["accountStatusDetail"] = o.AccountStatusDetail
	}
	if o.CreationTime != nil {
		toSerialize["creationTime"] = o.CreationTime
	}
	if o.Department != nil {
		toSerialize["department"] = o.Department
	}
	if o.IdentitySource != nil {
		toSerialize["identitySource"] = o.IdentitySource
	}
	if o.JobTitle != nil {
		toSerialize["jobTitle"] = o.JobTitle
	}
	if o.LastPasswordChange != nil {
		toSerialize["lastPasswordChange"] = o.LastPasswordChange
	}
	if o.LastSeen != nil {
		toSerialize["lastSeen"] = o.LastSeen
	}
	if o.MfaEnforced != nil {
		toSerialize["mfaEnforced"] = o.MfaEnforced
	}
	if o.MfaEnrolled != nil {
		toSerialize["mfaEnrolled"] = o.MfaEnrolled
	}
	if o.OfficeLocation != nil {
		toSerialize["officeLocation"] = o.OfficeLocation
	}
	if o.PrincipalId != nil {
		toSerialize["principalId"] = o.PrincipalId
	}
	if o.UserType != nil {
		toSerialize["userType"] = o.UserType
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityEntityIdentityAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AccountStatus       []string `json:"accountStatus,omitempty"`
		AccountStatusDetail []string `json:"accountStatusDetail,omitempty"`
		CreationTime        []int64  `json:"creationTime,omitempty"`
		Department          []string `json:"department,omitempty"`
		IdentitySource      []string `json:"identitySource,omitempty"`
		JobTitle            []string `json:"jobTitle,omitempty"`
		LastPasswordChange  []int64  `json:"lastPasswordChange,omitempty"`
		LastSeen            []int64  `json:"lastSeen,omitempty"`
		MfaEnforced         []string `json:"mfaEnforced,omitempty"`
		MfaEnrolled         []string `json:"mfaEnrolled,omitempty"`
		OfficeLocation      []string `json:"officeLocation,omitempty"`
		PrincipalId         *string  `json:"principalId,omitempty"`
		UserType            []string `json:"userType,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"accountStatus", "accountStatusDetail", "creationTime", "department", "identitySource", "jobTitle", "lastPasswordChange", "lastSeen", "mfaEnforced", "mfaEnrolled", "officeLocation", "principalId", "userType"})
	} else {
		return err
	}
	o.AccountStatus = all.AccountStatus
	o.AccountStatusDetail = all.AccountStatusDetail
	o.CreationTime = all.CreationTime
	o.Department = all.Department
	o.IdentitySource = all.IdentitySource
	o.JobTitle = all.JobTitle
	o.LastPasswordChange = all.LastPasswordChange
	o.LastSeen = all.LastSeen
	o.MfaEnforced = all.MfaEnforced
	o.MfaEnrolled = all.MfaEnrolled
	o.OfficeLocation = all.OfficeLocation
	o.PrincipalId = all.PrincipalId
	o.UserType = all.UserType

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
