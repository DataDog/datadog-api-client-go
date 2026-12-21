// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FolderAuthor The user who created the notebook folder.
type FolderAuthor struct {
	// Whether the user is disabled.
	Disabled datadog.NullableBool `json:"disabled"`
	// The user's email address.
	Email datadog.NullableString `json:"email"`
	// The user's handle.
	Handle datadog.NullableString `json:"handle"`
	// The URL of the user's icon.
	Icon datadog.NullableString `json:"icon"`
	// The numeric user ID.
	Id datadog.NullableInt64 `json:"id"`
	// The user's display name.
	Name datadog.NullableString `json:"name"`
	// The user's title.
	Title datadog.NullableString `json:"title"`
	// The user UUID.
	Uuid datadog.NullableUUID `json:"uuid"`
	// Whether the user is verified.
	Verified datadog.NullableBool `json:"verified"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewFolderAuthor instantiates a new FolderAuthor object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewFolderAuthor(disabled datadog.NullableBool, email datadog.NullableString, handle datadog.NullableString, icon datadog.NullableString, id datadog.NullableInt64, name datadog.NullableString, title datadog.NullableString, uuid datadog.NullableUUID, verified datadog.NullableBool) *FolderAuthor {
	this := FolderAuthor{}
	this.Disabled = disabled
	this.Email = email
	this.Handle = handle
	this.Icon = icon
	this.Id = id
	this.Name = name
	this.Title = title
	this.Uuid = uuid
	this.Verified = verified
	return &this
}

// NewFolderAuthorWithDefaults instantiates a new FolderAuthor object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewFolderAuthorWithDefaults() *FolderAuthor {
	this := FolderAuthor{}
	return &this
}

// GetDisabled returns the Disabled field value.
// If the value is explicit nil, the zero value for bool will be returned.
func (o *FolderAuthor) GetDisabled() bool {
	if o == nil || o.Disabled.Get() == nil {
		var ret bool
		return ret
	}
	return *o.Disabled.Get()
}

// GetDisabledOk returns a tuple with the Disabled field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *FolderAuthor) GetDisabledOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return o.Disabled.Get(), o.Disabled.IsSet()
}

// SetDisabled sets field value.
func (o *FolderAuthor) SetDisabled(v bool) {
	o.Disabled.Set(&v)
}

// GetEmail returns the Email field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *FolderAuthor) GetEmail() string {
	if o == nil || o.Email.Get() == nil {
		var ret string
		return ret
	}
	return *o.Email.Get()
}

// GetEmailOk returns a tuple with the Email field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *FolderAuthor) GetEmailOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Email.Get(), o.Email.IsSet()
}

// SetEmail sets field value.
func (o *FolderAuthor) SetEmail(v string) {
	o.Email.Set(&v)
}

// GetHandle returns the Handle field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *FolderAuthor) GetHandle() string {
	if o == nil || o.Handle.Get() == nil {
		var ret string
		return ret
	}
	return *o.Handle.Get()
}

// GetHandleOk returns a tuple with the Handle field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *FolderAuthor) GetHandleOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Handle.Get(), o.Handle.IsSet()
}

// SetHandle sets field value.
func (o *FolderAuthor) SetHandle(v string) {
	o.Handle.Set(&v)
}

// GetIcon returns the Icon field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *FolderAuthor) GetIcon() string {
	if o == nil || o.Icon.Get() == nil {
		var ret string
		return ret
	}
	return *o.Icon.Get()
}

// GetIconOk returns a tuple with the Icon field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *FolderAuthor) GetIconOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Icon.Get(), o.Icon.IsSet()
}

// SetIcon sets field value.
func (o *FolderAuthor) SetIcon(v string) {
	o.Icon.Set(&v)
}

// GetId returns the Id field value.
// If the value is explicit nil, the zero value for int64 will be returned.
func (o *FolderAuthor) GetId() int64 {
	if o == nil || o.Id.Get() == nil {
		var ret int64
		return ret
	}
	return *o.Id.Get()
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *FolderAuthor) GetIdOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return o.Id.Get(), o.Id.IsSet()
}

// SetId sets field value.
func (o *FolderAuthor) SetId(v int64) {
	o.Id.Set(&v)
}

// GetName returns the Name field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *FolderAuthor) GetName() string {
	if o == nil || o.Name.Get() == nil {
		var ret string
		return ret
	}
	return *o.Name.Get()
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *FolderAuthor) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Name.Get(), o.Name.IsSet()
}

// SetName sets field value.
func (o *FolderAuthor) SetName(v string) {
	o.Name.Set(&v)
}

// GetTitle returns the Title field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *FolderAuthor) GetTitle() string {
	if o == nil || o.Title.Get() == nil {
		var ret string
		return ret
	}
	return *o.Title.Get()
}

// GetTitleOk returns a tuple with the Title field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *FolderAuthor) GetTitleOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Title.Get(), o.Title.IsSet()
}

// SetTitle sets field value.
func (o *FolderAuthor) SetTitle(v string) {
	o.Title.Set(&v)
}

// GetUuid returns the Uuid field value.
// If the value is explicit nil, the zero value for uuid.UUID will be returned.
func (o *FolderAuthor) GetUuid() uuid.UUID {
	if o == nil || o.Uuid.Get() == nil {
		var ret uuid.UUID
		return ret
	}
	return *o.Uuid.Get()
}

// GetUuidOk returns a tuple with the Uuid field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *FolderAuthor) GetUuidOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return o.Uuid.Get(), o.Uuid.IsSet()
}

// SetUuid sets field value.
func (o *FolderAuthor) SetUuid(v uuid.UUID) {
	o.Uuid.Set(&v)
}

// GetVerified returns the Verified field value.
// If the value is explicit nil, the zero value for bool will be returned.
func (o *FolderAuthor) GetVerified() bool {
	if o == nil || o.Verified.Get() == nil {
		var ret bool
		return ret
	}
	return *o.Verified.Get()
}

// GetVerifiedOk returns a tuple with the Verified field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *FolderAuthor) GetVerifiedOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return o.Verified.Get(), o.Verified.IsSet()
}

// SetVerified sets field value.
func (o *FolderAuthor) SetVerified(v bool) {
	o.Verified.Set(&v)
}

// MarshalJSON serializes the struct using spec logic.
func (o FolderAuthor) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["disabled"] = o.Disabled.Get()
	toSerialize["email"] = o.Email.Get()
	toSerialize["handle"] = o.Handle.Get()
	toSerialize["icon"] = o.Icon.Get()
	toSerialize["id"] = o.Id.Get()
	toSerialize["name"] = o.Name.Get()
	toSerialize["title"] = o.Title.Get()
	toSerialize["uuid"] = o.Uuid.Get()
	toSerialize["verified"] = o.Verified.Get()

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *FolderAuthor) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Disabled datadog.NullableBool   `json:"disabled"`
		Email    datadog.NullableString `json:"email"`
		Handle   datadog.NullableString `json:"handle"`
		Icon     datadog.NullableString `json:"icon"`
		Id       datadog.NullableInt64  `json:"id"`
		Name     datadog.NullableString `json:"name"`
		Title    datadog.NullableString `json:"title"`
		Uuid     datadog.NullableUUID   `json:"uuid"`
		Verified datadog.NullableBool   `json:"verified"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if !all.Disabled.IsSet() {
		return fmt.Errorf("required field disabled missing")
	}
	if !all.Email.IsSet() {
		return fmt.Errorf("required field email missing")
	}
	if !all.Handle.IsSet() {
		return fmt.Errorf("required field handle missing")
	}
	if !all.Icon.IsSet() {
		return fmt.Errorf("required field icon missing")
	}
	if !all.Id.IsSet() {
		return fmt.Errorf("required field id missing")
	}
	if !all.Name.IsSet() {
		return fmt.Errorf("required field name missing")
	}
	if !all.Title.IsSet() {
		return fmt.Errorf("required field title missing")
	}
	if !all.Uuid.IsSet() {
		return fmt.Errorf("required field uuid missing")
	}
	if !all.Verified.IsSet() {
		return fmt.Errorf("required field verified missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"disabled", "email", "handle", "icon", "id", "name", "title", "uuid", "verified"})
	} else {
		return err
	}
	o.Disabled = all.Disabled
	o.Email = all.Email
	o.Handle = all.Handle
	o.Icon = all.Icon
	o.Id = all.Id
	o.Name = all.Name
	o.Title = all.Title
	o.Uuid = all.Uuid
	o.Verified = all.Verified

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}

// NullableFolderAuthor handles when a null is used for FolderAuthor.
type NullableFolderAuthor struct {
	value *FolderAuthor
	isSet bool
}

// Get returns the associated value.
func (v NullableFolderAuthor) Get() *FolderAuthor {
	return v.value
}

// Set changes the value and indicates it's been called.
func (v *NullableFolderAuthor) Set(val *FolderAuthor) {
	v.value = val
	v.isSet = true
}

// IsSet returns whether Set has been called.
func (v NullableFolderAuthor) IsSet() bool {
	return v.isSet
}

// Unset sets the value to nil and resets the set flag/
func (v *NullableFolderAuthor) Unset() {
	v.value = nil
	v.isSet = false
}

// NewNullableFolderAuthor initializes the struct as if Set has been called.
func NewNullableFolderAuthor(val *FolderAuthor) *NullableFolderAuthor {
	return &NullableFolderAuthor{value: val, isSet: true}
}

// MarshalJSON serializes the associated value.
func (v NullableFolderAuthor) MarshalJSON() ([]byte, error) {
	return datadog.Marshal(v.value)
}

// UnmarshalJSON deserializes the payload and sets the flag as if Set has been called.
func (v *NullableFolderAuthor) UnmarshalJSON(src []byte) error {
	v.isSet = true

	// this object is nullable so check if the payload is null or empty string
	if string(src) == "" || string(src) == "{}" {
		return nil
	}

	return datadog.Unmarshal(src, &v.value)
}
