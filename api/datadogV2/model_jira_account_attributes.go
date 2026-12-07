// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// JiraAccountAttributes Attributes of a Jira account
type JiraAccountAttributes struct {
	// The ID of the Atlassian OAuth 2.0 account linked to this Jira account. Only present for accounts connected with OAuth 2.0.
	AtlassianOauthAccountId *uuid.UUID `json:"atlassian_oauth_account_id,omitempty"`
	// The Atlassian cloud ID of the Jira site. Only present for accounts connected with OAuth 2.0.
	CloudId *uuid.UUID `json:"cloud_id,omitempty"`
	// The consumer key for the Jira account. Null for accounts connected with OAuth 2.0.
	ConsumerKey datadog.NullableString `json:"consumer_key"`
	// The Atlassian user that authorized the OAuth 2.0 connection. Only present for accounts connected with OAuth 2.0.
	ExternalUserAccount *JiraAccountExternalUserAccount `json:"external_user_account,omitempty"`
	// Timestamp when the OAuth 2.0 connection was installed. Only present for accounts connected with OAuth 2.0.
	InstalledAt *time.Time `json:"installed_at,omitempty"`
	// The URL of the Jira instance
	InstanceUrl string `json:"instance_url"`
	// Timestamp of the last webhook received
	LastWebhookTimestamp *time.Time `json:"last_webhook_timestamp,omitempty"`
	// Status of the OAuth 2.0 connection for a Jira account. Only present for accounts connected with OAuth 2.0.
	Status *JiraAccountStatus `json:"status,omitempty"`
	// Details about the status of the OAuth 2.0 connection, such as the reason for an error.
	StatusMessage *string `json:"status_message,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewJiraAccountAttributes instantiates a new JiraAccountAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewJiraAccountAttributes(consumerKey datadog.NullableString, instanceUrl string) *JiraAccountAttributes {
	this := JiraAccountAttributes{}
	this.ConsumerKey = consumerKey
	this.InstanceUrl = instanceUrl
	return &this
}

// NewJiraAccountAttributesWithDefaults instantiates a new JiraAccountAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewJiraAccountAttributesWithDefaults() *JiraAccountAttributes {
	this := JiraAccountAttributes{}
	return &this
}

// GetAtlassianOauthAccountId returns the AtlassianOauthAccountId field value if set, zero value otherwise.
func (o *JiraAccountAttributes) GetAtlassianOauthAccountId() uuid.UUID {
	if o == nil || o.AtlassianOauthAccountId == nil {
		var ret uuid.UUID
		return ret
	}
	return *o.AtlassianOauthAccountId
}

// GetAtlassianOauthAccountIdOk returns a tuple with the AtlassianOauthAccountId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *JiraAccountAttributes) GetAtlassianOauthAccountIdOk() (*uuid.UUID, bool) {
	if o == nil || o.AtlassianOauthAccountId == nil {
		return nil, false
	}
	return o.AtlassianOauthAccountId, true
}

// HasAtlassianOauthAccountId returns a boolean if a field has been set.
func (o *JiraAccountAttributes) HasAtlassianOauthAccountId() bool {
	return o != nil && o.AtlassianOauthAccountId != nil
}

// SetAtlassianOauthAccountId gets a reference to the given uuid.UUID and assigns it to the AtlassianOauthAccountId field.
func (o *JiraAccountAttributes) SetAtlassianOauthAccountId(v uuid.UUID) {
	o.AtlassianOauthAccountId = &v
}

// GetCloudId returns the CloudId field value if set, zero value otherwise.
func (o *JiraAccountAttributes) GetCloudId() uuid.UUID {
	if o == nil || o.CloudId == nil {
		var ret uuid.UUID
		return ret
	}
	return *o.CloudId
}

// GetCloudIdOk returns a tuple with the CloudId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *JiraAccountAttributes) GetCloudIdOk() (*uuid.UUID, bool) {
	if o == nil || o.CloudId == nil {
		return nil, false
	}
	return o.CloudId, true
}

// HasCloudId returns a boolean if a field has been set.
func (o *JiraAccountAttributes) HasCloudId() bool {
	return o != nil && o.CloudId != nil
}

// SetCloudId gets a reference to the given uuid.UUID and assigns it to the CloudId field.
func (o *JiraAccountAttributes) SetCloudId(v uuid.UUID) {
	o.CloudId = &v
}

// GetConsumerKey returns the ConsumerKey field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *JiraAccountAttributes) GetConsumerKey() string {
	if o == nil || o.ConsumerKey.Get() == nil {
		var ret string
		return ret
	}
	return *o.ConsumerKey.Get()
}

// GetConsumerKeyOk returns a tuple with the ConsumerKey field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *JiraAccountAttributes) GetConsumerKeyOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.ConsumerKey.Get(), o.ConsumerKey.IsSet()
}

// SetConsumerKey sets field value.
func (o *JiraAccountAttributes) SetConsumerKey(v string) {
	o.ConsumerKey.Set(&v)
}

// GetExternalUserAccount returns the ExternalUserAccount field value if set, zero value otherwise.
func (o *JiraAccountAttributes) GetExternalUserAccount() JiraAccountExternalUserAccount {
	if o == nil || o.ExternalUserAccount == nil {
		var ret JiraAccountExternalUserAccount
		return ret
	}
	return *o.ExternalUserAccount
}

// GetExternalUserAccountOk returns a tuple with the ExternalUserAccount field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *JiraAccountAttributes) GetExternalUserAccountOk() (*JiraAccountExternalUserAccount, bool) {
	if o == nil || o.ExternalUserAccount == nil {
		return nil, false
	}
	return o.ExternalUserAccount, true
}

// HasExternalUserAccount returns a boolean if a field has been set.
func (o *JiraAccountAttributes) HasExternalUserAccount() bool {
	return o != nil && o.ExternalUserAccount != nil
}

// SetExternalUserAccount gets a reference to the given JiraAccountExternalUserAccount and assigns it to the ExternalUserAccount field.
func (o *JiraAccountAttributes) SetExternalUserAccount(v JiraAccountExternalUserAccount) {
	o.ExternalUserAccount = &v
}

// GetInstalledAt returns the InstalledAt field value if set, zero value otherwise.
func (o *JiraAccountAttributes) GetInstalledAt() time.Time {
	if o == nil || o.InstalledAt == nil {
		var ret time.Time
		return ret
	}
	return *o.InstalledAt
}

// GetInstalledAtOk returns a tuple with the InstalledAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *JiraAccountAttributes) GetInstalledAtOk() (*time.Time, bool) {
	if o == nil || o.InstalledAt == nil {
		return nil, false
	}
	return o.InstalledAt, true
}

// HasInstalledAt returns a boolean if a field has been set.
func (o *JiraAccountAttributes) HasInstalledAt() bool {
	return o != nil && o.InstalledAt != nil
}

// SetInstalledAt gets a reference to the given time.Time and assigns it to the InstalledAt field.
func (o *JiraAccountAttributes) SetInstalledAt(v time.Time) {
	o.InstalledAt = &v
}

// GetInstanceUrl returns the InstanceUrl field value.
func (o *JiraAccountAttributes) GetInstanceUrl() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.InstanceUrl
}

// GetInstanceUrlOk returns a tuple with the InstanceUrl field value
// and a boolean to check if the value has been set.
func (o *JiraAccountAttributes) GetInstanceUrlOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.InstanceUrl, true
}

// SetInstanceUrl sets field value.
func (o *JiraAccountAttributes) SetInstanceUrl(v string) {
	o.InstanceUrl = v
}

// GetLastWebhookTimestamp returns the LastWebhookTimestamp field value if set, zero value otherwise.
func (o *JiraAccountAttributes) GetLastWebhookTimestamp() time.Time {
	if o == nil || o.LastWebhookTimestamp == nil {
		var ret time.Time
		return ret
	}
	return *o.LastWebhookTimestamp
}

// GetLastWebhookTimestampOk returns a tuple with the LastWebhookTimestamp field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *JiraAccountAttributes) GetLastWebhookTimestampOk() (*time.Time, bool) {
	if o == nil || o.LastWebhookTimestamp == nil {
		return nil, false
	}
	return o.LastWebhookTimestamp, true
}

// HasLastWebhookTimestamp returns a boolean if a field has been set.
func (o *JiraAccountAttributes) HasLastWebhookTimestamp() bool {
	return o != nil && o.LastWebhookTimestamp != nil
}

// SetLastWebhookTimestamp gets a reference to the given time.Time and assigns it to the LastWebhookTimestamp field.
func (o *JiraAccountAttributes) SetLastWebhookTimestamp(v time.Time) {
	o.LastWebhookTimestamp = &v
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *JiraAccountAttributes) GetStatus() JiraAccountStatus {
	if o == nil || o.Status == nil {
		var ret JiraAccountStatus
		return ret
	}
	return *o.Status
}

// GetStatusOk returns a tuple with the Status field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *JiraAccountAttributes) GetStatusOk() (*JiraAccountStatus, bool) {
	if o == nil || o.Status == nil {
		return nil, false
	}
	return o.Status, true
}

// HasStatus returns a boolean if a field has been set.
func (o *JiraAccountAttributes) HasStatus() bool {
	return o != nil && o.Status != nil
}

// SetStatus gets a reference to the given JiraAccountStatus and assigns it to the Status field.
func (o *JiraAccountAttributes) SetStatus(v JiraAccountStatus) {
	o.Status = &v
}

// GetStatusMessage returns the StatusMessage field value if set, zero value otherwise.
func (o *JiraAccountAttributes) GetStatusMessage() string {
	if o == nil || o.StatusMessage == nil {
		var ret string
		return ret
	}
	return *o.StatusMessage
}

// GetStatusMessageOk returns a tuple with the StatusMessage field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *JiraAccountAttributes) GetStatusMessageOk() (*string, bool) {
	if o == nil || o.StatusMessage == nil {
		return nil, false
	}
	return o.StatusMessage, true
}

// HasStatusMessage returns a boolean if a field has been set.
func (o *JiraAccountAttributes) HasStatusMessage() bool {
	return o != nil && o.StatusMessage != nil
}

// SetStatusMessage gets a reference to the given string and assigns it to the StatusMessage field.
func (o *JiraAccountAttributes) SetStatusMessage(v string) {
	o.StatusMessage = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o JiraAccountAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.AtlassianOauthAccountId != nil {
		toSerialize["atlassian_oauth_account_id"] = o.AtlassianOauthAccountId
	}
	if o.CloudId != nil {
		toSerialize["cloud_id"] = o.CloudId
	}
	toSerialize["consumer_key"] = o.ConsumerKey.Get()
	if o.ExternalUserAccount != nil {
		toSerialize["external_user_account"] = o.ExternalUserAccount
	}
	if o.InstalledAt != nil {
		if o.InstalledAt.Nanosecond() == 0 {
			toSerialize["installed_at"] = o.InstalledAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["installed_at"] = o.InstalledAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	toSerialize["instance_url"] = o.InstanceUrl
	if o.LastWebhookTimestamp != nil {
		if o.LastWebhookTimestamp.Nanosecond() == 0 {
			toSerialize["last_webhook_timestamp"] = o.LastWebhookTimestamp.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["last_webhook_timestamp"] = o.LastWebhookTimestamp.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.Status != nil {
		toSerialize["status"] = o.Status
	}
	if o.StatusMessage != nil {
		toSerialize["status_message"] = o.StatusMessage
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *JiraAccountAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AtlassianOauthAccountId *uuid.UUID                      `json:"atlassian_oauth_account_id,omitempty"`
		CloudId                 *uuid.UUID                      `json:"cloud_id,omitempty"`
		ConsumerKey             datadog.NullableString          `json:"consumer_key"`
		ExternalUserAccount     *JiraAccountExternalUserAccount `json:"external_user_account,omitempty"`
		InstalledAt             *time.Time                      `json:"installed_at,omitempty"`
		InstanceUrl             *string                         `json:"instance_url"`
		LastWebhookTimestamp    *time.Time                      `json:"last_webhook_timestamp,omitempty"`
		Status                  *JiraAccountStatus              `json:"status,omitempty"`
		StatusMessage           *string                         `json:"status_message,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if !all.ConsumerKey.IsSet() {
		return fmt.Errorf("required field consumer_key missing")
	}
	if all.InstanceUrl == nil {
		return fmt.Errorf("required field instance_url missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"atlassian_oauth_account_id", "cloud_id", "consumer_key", "external_user_account", "installed_at", "instance_url", "last_webhook_timestamp", "status", "status_message"})
	} else {
		return err
	}

	hasInvalidField := false
	o.AtlassianOauthAccountId = all.AtlassianOauthAccountId
	o.CloudId = all.CloudId
	o.ConsumerKey = all.ConsumerKey
	if all.ExternalUserAccount != nil && all.ExternalUserAccount.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.ExternalUserAccount = all.ExternalUserAccount
	o.InstalledAt = all.InstalledAt
	o.InstanceUrl = *all.InstanceUrl
	o.LastWebhookTimestamp = all.LastWebhookTimestamp
	if all.Status != nil && !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = all.Status
	}
	o.StatusMessage = all.StatusMessage

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
