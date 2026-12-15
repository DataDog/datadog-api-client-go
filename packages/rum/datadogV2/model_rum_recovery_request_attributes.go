// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// RUMRecoveryRequestAttributes Recovery progress. Batch-only attributes are omitted for targeted requests; request_type is also omitted for targeted requests.
type RUMRecoveryRequestAttributes struct {
	// Creation time.
	CreatedAt time.Time `json:"created_at"`
	// Batch discovery state. QUEUED indicates that the request is waiting for processing capacity.
	DiscoveryStatus *RUMRecoveryDiscoveryStatus `json:"discovery_status,omitempty"`
	// Failure details, if present.
	ErrorMessage *string `json:"error_message,omitempty"`
	// Batch estimate stored at creation, when present. New batches use a fresh server estimate; older batches may contain a client-supplied estimate.
	EstimatedCount *int64 `json:"estimated_count,omitempty"`
	// Failed session count.
	FailedSessions int64 `json:"failed_sessions"`
	// Start of the range in Unix milliseconds. Must be positive and earlier than to.
	From *int64 `json:"from,omitempty"`
	// Processed session count.
	ProcessedSessions int64 `json:"processed_sessions"`
	// RUM search query. Not blank, at most 4096 bytes for batch creation and count.
	Query *string `json:"query,omitempty"`
	// Query-based batch recovery.
	RequestType *RUMRecoveryBatchRequestType `json:"request_type,omitempty"`
	// Targeted session progress. Omitted when empty or not applicable.
	Sessions []RUMRecoveredSession `json:"sessions,omitempty"`
	// Discovered sessions.
	SessionsDiscovered *int64 `json:"sessions_discovered,omitempty"`
	// Failed sessions.
	SessionsFailed *int64 `json:"sessions_failed,omitempty"`
	// Processed sessions.
	SessionsProcessed *int64 `json:"sessions_processed,omitempty"`
	// Completed slices.
	SlicesCompleted *int64 `json:"slices_completed,omitempty"`
	// Failed slices.
	SlicesFailed *int64 `json:"slices_failed,omitempty"`
	// Recovery request state.
	Status RUMRecoveryRequestStatus `json:"status"`
	// End of the range in Unix milliseconds.
	To *int64 `json:"to,omitempty"`
	// Total targeted sessions. Omitted while a batch total is unknown.
	TotalSessions *int64 `json:"total_sessions,omitempty"`
	// Total discovery slices.
	TotalSlices *int64 `json:"total_slices,omitempty"`
	// Last update time.
	UpdatedAt time.Time `json:"updated_at"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRUMRecoveryRequestAttributes instantiates a new RUMRecoveryRequestAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRUMRecoveryRequestAttributes(createdAt time.Time, failedSessions int64, processedSessions int64, status RUMRecoveryRequestStatus, updatedAt time.Time) *RUMRecoveryRequestAttributes {
	this := RUMRecoveryRequestAttributes{}
	this.CreatedAt = createdAt
	this.FailedSessions = failedSessions
	this.ProcessedSessions = processedSessions
	this.Status = status
	this.UpdatedAt = updatedAt
	return &this
}

// NewRUMRecoveryRequestAttributesWithDefaults instantiates a new RUMRecoveryRequestAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRUMRecoveryRequestAttributesWithDefaults() *RUMRecoveryRequestAttributes {
	this := RUMRecoveryRequestAttributes{}
	return &this
}

// GetCreatedAt returns the CreatedAt field value.
func (o *RUMRecoveryRequestAttributes) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *RUMRecoveryRequestAttributes) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *RUMRecoveryRequestAttributes) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// GetDiscoveryStatus returns the DiscoveryStatus field value if set, zero value otherwise.
func (o *RUMRecoveryRequestAttributes) GetDiscoveryStatus() RUMRecoveryDiscoveryStatus {
	if o == nil || o.DiscoveryStatus == nil {
		var ret RUMRecoveryDiscoveryStatus
		return ret
	}
	return *o.DiscoveryStatus
}

// GetDiscoveryStatusOk returns a tuple with the DiscoveryStatus field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RUMRecoveryRequestAttributes) GetDiscoveryStatusOk() (*RUMRecoveryDiscoveryStatus, bool) {
	if o == nil || o.DiscoveryStatus == nil {
		return nil, false
	}
	return o.DiscoveryStatus, true
}

// HasDiscoveryStatus returns a boolean if a field has been set.
func (o *RUMRecoveryRequestAttributes) HasDiscoveryStatus() bool {
	return o != nil && o.DiscoveryStatus != nil
}

// SetDiscoveryStatus gets a reference to the given RUMRecoveryDiscoveryStatus and assigns it to the DiscoveryStatus field.
func (o *RUMRecoveryRequestAttributes) SetDiscoveryStatus(v RUMRecoveryDiscoveryStatus) {
	o.DiscoveryStatus = &v
}

// GetErrorMessage returns the ErrorMessage field value if set, zero value otherwise.
func (o *RUMRecoveryRequestAttributes) GetErrorMessage() string {
	if o == nil || o.ErrorMessage == nil {
		var ret string
		return ret
	}
	return *o.ErrorMessage
}

// GetErrorMessageOk returns a tuple with the ErrorMessage field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RUMRecoveryRequestAttributes) GetErrorMessageOk() (*string, bool) {
	if o == nil || o.ErrorMessage == nil {
		return nil, false
	}
	return o.ErrorMessage, true
}

// HasErrorMessage returns a boolean if a field has been set.
func (o *RUMRecoveryRequestAttributes) HasErrorMessage() bool {
	return o != nil && o.ErrorMessage != nil
}

// SetErrorMessage gets a reference to the given string and assigns it to the ErrorMessage field.
func (o *RUMRecoveryRequestAttributes) SetErrorMessage(v string) {
	o.ErrorMessage = &v
}

// GetEstimatedCount returns the EstimatedCount field value if set, zero value otherwise.
func (o *RUMRecoveryRequestAttributes) GetEstimatedCount() int64 {
	if o == nil || o.EstimatedCount == nil {
		var ret int64
		return ret
	}
	return *o.EstimatedCount
}

// GetEstimatedCountOk returns a tuple with the EstimatedCount field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RUMRecoveryRequestAttributes) GetEstimatedCountOk() (*int64, bool) {
	if o == nil || o.EstimatedCount == nil {
		return nil, false
	}
	return o.EstimatedCount, true
}

// HasEstimatedCount returns a boolean if a field has been set.
func (o *RUMRecoveryRequestAttributes) HasEstimatedCount() bool {
	return o != nil && o.EstimatedCount != nil
}

// SetEstimatedCount gets a reference to the given int64 and assigns it to the EstimatedCount field.
func (o *RUMRecoveryRequestAttributes) SetEstimatedCount(v int64) {
	o.EstimatedCount = &v
}

// GetFailedSessions returns the FailedSessions field value.
func (o *RUMRecoveryRequestAttributes) GetFailedSessions() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.FailedSessions
}

// GetFailedSessionsOk returns a tuple with the FailedSessions field value
// and a boolean to check if the value has been set.
func (o *RUMRecoveryRequestAttributes) GetFailedSessionsOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.FailedSessions, true
}

// SetFailedSessions sets field value.
func (o *RUMRecoveryRequestAttributes) SetFailedSessions(v int64) {
	o.FailedSessions = v
}

// GetFrom returns the From field value if set, zero value otherwise.
func (o *RUMRecoveryRequestAttributes) GetFrom() int64 {
	if o == nil || o.From == nil {
		var ret int64
		return ret
	}
	return *o.From
}

// GetFromOk returns a tuple with the From field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RUMRecoveryRequestAttributes) GetFromOk() (*int64, bool) {
	if o == nil || o.From == nil {
		return nil, false
	}
	return o.From, true
}

// HasFrom returns a boolean if a field has been set.
func (o *RUMRecoveryRequestAttributes) HasFrom() bool {
	return o != nil && o.From != nil
}

// SetFrom gets a reference to the given int64 and assigns it to the From field.
func (o *RUMRecoveryRequestAttributes) SetFrom(v int64) {
	o.From = &v
}

// GetProcessedSessions returns the ProcessedSessions field value.
func (o *RUMRecoveryRequestAttributes) GetProcessedSessions() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.ProcessedSessions
}

// GetProcessedSessionsOk returns a tuple with the ProcessedSessions field value
// and a boolean to check if the value has been set.
func (o *RUMRecoveryRequestAttributes) GetProcessedSessionsOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ProcessedSessions, true
}

// SetProcessedSessions sets field value.
func (o *RUMRecoveryRequestAttributes) SetProcessedSessions(v int64) {
	o.ProcessedSessions = v
}

// GetQuery returns the Query field value if set, zero value otherwise.
func (o *RUMRecoveryRequestAttributes) GetQuery() string {
	if o == nil || o.Query == nil {
		var ret string
		return ret
	}
	return *o.Query
}

// GetQueryOk returns a tuple with the Query field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RUMRecoveryRequestAttributes) GetQueryOk() (*string, bool) {
	if o == nil || o.Query == nil {
		return nil, false
	}
	return o.Query, true
}

// HasQuery returns a boolean if a field has been set.
func (o *RUMRecoveryRequestAttributes) HasQuery() bool {
	return o != nil && o.Query != nil
}

// SetQuery gets a reference to the given string and assigns it to the Query field.
func (o *RUMRecoveryRequestAttributes) SetQuery(v string) {
	o.Query = &v
}

// GetRequestType returns the RequestType field value if set, zero value otherwise.
func (o *RUMRecoveryRequestAttributes) GetRequestType() RUMRecoveryBatchRequestType {
	if o == nil || o.RequestType == nil {
		var ret RUMRecoveryBatchRequestType
		return ret
	}
	return *o.RequestType
}

// GetRequestTypeOk returns a tuple with the RequestType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RUMRecoveryRequestAttributes) GetRequestTypeOk() (*RUMRecoveryBatchRequestType, bool) {
	if o == nil || o.RequestType == nil {
		return nil, false
	}
	return o.RequestType, true
}

// HasRequestType returns a boolean if a field has been set.
func (o *RUMRecoveryRequestAttributes) HasRequestType() bool {
	return o != nil && o.RequestType != nil
}

// SetRequestType gets a reference to the given RUMRecoveryBatchRequestType and assigns it to the RequestType field.
func (o *RUMRecoveryRequestAttributes) SetRequestType(v RUMRecoveryBatchRequestType) {
	o.RequestType = &v
}

// GetSessions returns the Sessions field value if set, zero value otherwise.
func (o *RUMRecoveryRequestAttributes) GetSessions() []RUMRecoveredSession {
	if o == nil || o.Sessions == nil {
		var ret []RUMRecoveredSession
		return ret
	}
	return o.Sessions
}

// GetSessionsOk returns a tuple with the Sessions field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RUMRecoveryRequestAttributes) GetSessionsOk() (*[]RUMRecoveredSession, bool) {
	if o == nil || o.Sessions == nil {
		return nil, false
	}
	return &o.Sessions, true
}

// HasSessions returns a boolean if a field has been set.
func (o *RUMRecoveryRequestAttributes) HasSessions() bool {
	return o != nil && o.Sessions != nil
}

// SetSessions gets a reference to the given []RUMRecoveredSession and assigns it to the Sessions field.
func (o *RUMRecoveryRequestAttributes) SetSessions(v []RUMRecoveredSession) {
	o.Sessions = v
}

// GetSessionsDiscovered returns the SessionsDiscovered field value if set, zero value otherwise.
func (o *RUMRecoveryRequestAttributes) GetSessionsDiscovered() int64 {
	if o == nil || o.SessionsDiscovered == nil {
		var ret int64
		return ret
	}
	return *o.SessionsDiscovered
}

// GetSessionsDiscoveredOk returns a tuple with the SessionsDiscovered field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RUMRecoveryRequestAttributes) GetSessionsDiscoveredOk() (*int64, bool) {
	if o == nil || o.SessionsDiscovered == nil {
		return nil, false
	}
	return o.SessionsDiscovered, true
}

// HasSessionsDiscovered returns a boolean if a field has been set.
func (o *RUMRecoveryRequestAttributes) HasSessionsDiscovered() bool {
	return o != nil && o.SessionsDiscovered != nil
}

// SetSessionsDiscovered gets a reference to the given int64 and assigns it to the SessionsDiscovered field.
func (o *RUMRecoveryRequestAttributes) SetSessionsDiscovered(v int64) {
	o.SessionsDiscovered = &v
}

// GetSessionsFailed returns the SessionsFailed field value if set, zero value otherwise.
func (o *RUMRecoveryRequestAttributes) GetSessionsFailed() int64 {
	if o == nil || o.SessionsFailed == nil {
		var ret int64
		return ret
	}
	return *o.SessionsFailed
}

// GetSessionsFailedOk returns a tuple with the SessionsFailed field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RUMRecoveryRequestAttributes) GetSessionsFailedOk() (*int64, bool) {
	if o == nil || o.SessionsFailed == nil {
		return nil, false
	}
	return o.SessionsFailed, true
}

// HasSessionsFailed returns a boolean if a field has been set.
func (o *RUMRecoveryRequestAttributes) HasSessionsFailed() bool {
	return o != nil && o.SessionsFailed != nil
}

// SetSessionsFailed gets a reference to the given int64 and assigns it to the SessionsFailed field.
func (o *RUMRecoveryRequestAttributes) SetSessionsFailed(v int64) {
	o.SessionsFailed = &v
}

// GetSessionsProcessed returns the SessionsProcessed field value if set, zero value otherwise.
func (o *RUMRecoveryRequestAttributes) GetSessionsProcessed() int64 {
	if o == nil || o.SessionsProcessed == nil {
		var ret int64
		return ret
	}
	return *o.SessionsProcessed
}

// GetSessionsProcessedOk returns a tuple with the SessionsProcessed field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RUMRecoveryRequestAttributes) GetSessionsProcessedOk() (*int64, bool) {
	if o == nil || o.SessionsProcessed == nil {
		return nil, false
	}
	return o.SessionsProcessed, true
}

// HasSessionsProcessed returns a boolean if a field has been set.
func (o *RUMRecoveryRequestAttributes) HasSessionsProcessed() bool {
	return o != nil && o.SessionsProcessed != nil
}

// SetSessionsProcessed gets a reference to the given int64 and assigns it to the SessionsProcessed field.
func (o *RUMRecoveryRequestAttributes) SetSessionsProcessed(v int64) {
	o.SessionsProcessed = &v
}

// GetSlicesCompleted returns the SlicesCompleted field value if set, zero value otherwise.
func (o *RUMRecoveryRequestAttributes) GetSlicesCompleted() int64 {
	if o == nil || o.SlicesCompleted == nil {
		var ret int64
		return ret
	}
	return *o.SlicesCompleted
}

// GetSlicesCompletedOk returns a tuple with the SlicesCompleted field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RUMRecoveryRequestAttributes) GetSlicesCompletedOk() (*int64, bool) {
	if o == nil || o.SlicesCompleted == nil {
		return nil, false
	}
	return o.SlicesCompleted, true
}

// HasSlicesCompleted returns a boolean if a field has been set.
func (o *RUMRecoveryRequestAttributes) HasSlicesCompleted() bool {
	return o != nil && o.SlicesCompleted != nil
}

// SetSlicesCompleted gets a reference to the given int64 and assigns it to the SlicesCompleted field.
func (o *RUMRecoveryRequestAttributes) SetSlicesCompleted(v int64) {
	o.SlicesCompleted = &v
}

// GetSlicesFailed returns the SlicesFailed field value if set, zero value otherwise.
func (o *RUMRecoveryRequestAttributes) GetSlicesFailed() int64 {
	if o == nil || o.SlicesFailed == nil {
		var ret int64
		return ret
	}
	return *o.SlicesFailed
}

// GetSlicesFailedOk returns a tuple with the SlicesFailed field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RUMRecoveryRequestAttributes) GetSlicesFailedOk() (*int64, bool) {
	if o == nil || o.SlicesFailed == nil {
		return nil, false
	}
	return o.SlicesFailed, true
}

// HasSlicesFailed returns a boolean if a field has been set.
func (o *RUMRecoveryRequestAttributes) HasSlicesFailed() bool {
	return o != nil && o.SlicesFailed != nil
}

// SetSlicesFailed gets a reference to the given int64 and assigns it to the SlicesFailed field.
func (o *RUMRecoveryRequestAttributes) SetSlicesFailed(v int64) {
	o.SlicesFailed = &v
}

// GetStatus returns the Status field value.
func (o *RUMRecoveryRequestAttributes) GetStatus() RUMRecoveryRequestStatus {
	if o == nil {
		var ret RUMRecoveryRequestStatus
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *RUMRecoveryRequestAttributes) GetStatusOk() (*RUMRecoveryRequestStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *RUMRecoveryRequestAttributes) SetStatus(v RUMRecoveryRequestStatus) {
	o.Status = v
}

// GetTo returns the To field value if set, zero value otherwise.
func (o *RUMRecoveryRequestAttributes) GetTo() int64 {
	if o == nil || o.To == nil {
		var ret int64
		return ret
	}
	return *o.To
}

// GetToOk returns a tuple with the To field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RUMRecoveryRequestAttributes) GetToOk() (*int64, bool) {
	if o == nil || o.To == nil {
		return nil, false
	}
	return o.To, true
}

// HasTo returns a boolean if a field has been set.
func (o *RUMRecoveryRequestAttributes) HasTo() bool {
	return o != nil && o.To != nil
}

// SetTo gets a reference to the given int64 and assigns it to the To field.
func (o *RUMRecoveryRequestAttributes) SetTo(v int64) {
	o.To = &v
}

// GetTotalSessions returns the TotalSessions field value if set, zero value otherwise.
func (o *RUMRecoveryRequestAttributes) GetTotalSessions() int64 {
	if o == nil || o.TotalSessions == nil {
		var ret int64
		return ret
	}
	return *o.TotalSessions
}

// GetTotalSessionsOk returns a tuple with the TotalSessions field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RUMRecoveryRequestAttributes) GetTotalSessionsOk() (*int64, bool) {
	if o == nil || o.TotalSessions == nil {
		return nil, false
	}
	return o.TotalSessions, true
}

// HasTotalSessions returns a boolean if a field has been set.
func (o *RUMRecoveryRequestAttributes) HasTotalSessions() bool {
	return o != nil && o.TotalSessions != nil
}

// SetTotalSessions gets a reference to the given int64 and assigns it to the TotalSessions field.
func (o *RUMRecoveryRequestAttributes) SetTotalSessions(v int64) {
	o.TotalSessions = &v
}

// GetTotalSlices returns the TotalSlices field value if set, zero value otherwise.
func (o *RUMRecoveryRequestAttributes) GetTotalSlices() int64 {
	if o == nil || o.TotalSlices == nil {
		var ret int64
		return ret
	}
	return *o.TotalSlices
}

// GetTotalSlicesOk returns a tuple with the TotalSlices field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RUMRecoveryRequestAttributes) GetTotalSlicesOk() (*int64, bool) {
	if o == nil || o.TotalSlices == nil {
		return nil, false
	}
	return o.TotalSlices, true
}

// HasTotalSlices returns a boolean if a field has been set.
func (o *RUMRecoveryRequestAttributes) HasTotalSlices() bool {
	return o != nil && o.TotalSlices != nil
}

// SetTotalSlices gets a reference to the given int64 and assigns it to the TotalSlices field.
func (o *RUMRecoveryRequestAttributes) SetTotalSlices(v int64) {
	o.TotalSlices = &v
}

// GetUpdatedAt returns the UpdatedAt field value.
func (o *RUMRecoveryRequestAttributes) GetUpdatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.UpdatedAt
}

// GetUpdatedAtOk returns a tuple with the UpdatedAt field value
// and a boolean to check if the value has been set.
func (o *RUMRecoveryRequestAttributes) GetUpdatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UpdatedAt, true
}

// SetUpdatedAt sets field value.
func (o *RUMRecoveryRequestAttributes) SetUpdatedAt(v time.Time) {
	o.UpdatedAt = v
}

// MarshalJSON serializes the struct using spec logic.
func (o RUMRecoveryRequestAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.CreatedAt.Nanosecond() == 0 {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	if o.DiscoveryStatus != nil {
		toSerialize["discovery_status"] = o.DiscoveryStatus
	}
	if o.ErrorMessage != nil {
		toSerialize["error_message"] = o.ErrorMessage
	}
	if o.EstimatedCount != nil {
		toSerialize["estimated_count"] = o.EstimatedCount
	}
	toSerialize["failed_sessions"] = o.FailedSessions
	if o.From != nil {
		toSerialize["from"] = o.From
	}
	toSerialize["processed_sessions"] = o.ProcessedSessions
	if o.Query != nil {
		toSerialize["query"] = o.Query
	}
	if o.RequestType != nil {
		toSerialize["request_type"] = o.RequestType
	}
	if o.Sessions != nil {
		toSerialize["sessions"] = o.Sessions
	}
	if o.SessionsDiscovered != nil {
		toSerialize["sessions_discovered"] = o.SessionsDiscovered
	}
	if o.SessionsFailed != nil {
		toSerialize["sessions_failed"] = o.SessionsFailed
	}
	if o.SessionsProcessed != nil {
		toSerialize["sessions_processed"] = o.SessionsProcessed
	}
	if o.SlicesCompleted != nil {
		toSerialize["slices_completed"] = o.SlicesCompleted
	}
	if o.SlicesFailed != nil {
		toSerialize["slices_failed"] = o.SlicesFailed
	}
	toSerialize["status"] = o.Status
	if o.To != nil {
		toSerialize["to"] = o.To
	}
	if o.TotalSessions != nil {
		toSerialize["total_sessions"] = o.TotalSessions
	}
	if o.TotalSlices != nil {
		toSerialize["total_slices"] = o.TotalSlices
	}
	if o.UpdatedAt.Nanosecond() == 0 {
		toSerialize["updated_at"] = o.UpdatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["updated_at"] = o.UpdatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RUMRecoveryRequestAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CreatedAt          *time.Time                   `json:"created_at"`
		DiscoveryStatus    *RUMRecoveryDiscoveryStatus  `json:"discovery_status,omitempty"`
		ErrorMessage       *string                      `json:"error_message,omitempty"`
		EstimatedCount     *int64                       `json:"estimated_count,omitempty"`
		FailedSessions     *int64                       `json:"failed_sessions"`
		From               *int64                       `json:"from,omitempty"`
		ProcessedSessions  *int64                       `json:"processed_sessions"`
		Query              *string                      `json:"query,omitempty"`
		RequestType        *RUMRecoveryBatchRequestType `json:"request_type,omitempty"`
		Sessions           []RUMRecoveredSession        `json:"sessions,omitempty"`
		SessionsDiscovered *int64                       `json:"sessions_discovered,omitempty"`
		SessionsFailed     *int64                       `json:"sessions_failed,omitempty"`
		SessionsProcessed  *int64                       `json:"sessions_processed,omitempty"`
		SlicesCompleted    *int64                       `json:"slices_completed,omitempty"`
		SlicesFailed       *int64                       `json:"slices_failed,omitempty"`
		Status             *RUMRecoveryRequestStatus    `json:"status"`
		To                 *int64                       `json:"to,omitempty"`
		TotalSessions      *int64                       `json:"total_sessions,omitempty"`
		TotalSlices        *int64                       `json:"total_slices,omitempty"`
		UpdatedAt          *time.Time                   `json:"updated_at"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.CreatedAt == nil {
		return fmt.Errorf("required field created_at missing")
	}
	if all.FailedSessions == nil {
		return fmt.Errorf("required field failed_sessions missing")
	}
	if all.ProcessedSessions == nil {
		return fmt.Errorf("required field processed_sessions missing")
	}
	if all.Status == nil {
		return fmt.Errorf("required field status missing")
	}
	if all.UpdatedAt == nil {
		return fmt.Errorf("required field updated_at missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"created_at", "discovery_status", "error_message", "estimated_count", "failed_sessions", "from", "processed_sessions", "query", "request_type", "sessions", "sessions_discovered", "sessions_failed", "sessions_processed", "slices_completed", "slices_failed", "status", "to", "total_sessions", "total_slices", "updated_at"})
	} else {
		return err
	}

	hasInvalidField := false
	o.CreatedAt = *all.CreatedAt
	if all.DiscoveryStatus != nil && !all.DiscoveryStatus.IsValid() {
		hasInvalidField = true
	} else {
		o.DiscoveryStatus = all.DiscoveryStatus
	}
	o.ErrorMessage = all.ErrorMessage
	o.EstimatedCount = all.EstimatedCount
	o.FailedSessions = *all.FailedSessions
	o.From = all.From
	o.ProcessedSessions = *all.ProcessedSessions
	o.Query = all.Query
	if all.RequestType != nil && !all.RequestType.IsValid() {
		hasInvalidField = true
	} else {
		o.RequestType = all.RequestType
	}
	o.Sessions = all.Sessions
	o.SessionsDiscovered = all.SessionsDiscovered
	o.SessionsFailed = all.SessionsFailed
	o.SessionsProcessed = all.SessionsProcessed
	o.SlicesCompleted = all.SlicesCompleted
	o.SlicesFailed = all.SlicesFailed
	if !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = *all.Status
	}
	o.To = all.To
	o.TotalSessions = all.TotalSessions
	o.TotalSlices = all.TotalSlices
	o.UpdatedAt = *all.UpdatedAt

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
