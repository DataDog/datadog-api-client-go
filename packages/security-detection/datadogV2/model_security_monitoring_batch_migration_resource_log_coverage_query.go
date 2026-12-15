// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// SecurityMonitoringBatchMigrationResourceLogCoverageQuery The log counts for one query. A successful count has `from`, `to`, `total_count`, and
// `siem_count`. A failed count has `error` instead.
type SecurityMonitoringBatchMigrationResourceLogCoverageQuery struct {
	// Why the count is missing. `query_failed` means the count query failed.
	Error *SecurityMonitoringBatchMigrationResourceLogCoverageError `json:"error,omitempty"`
	// The start of the counted time window, in RFC 3339 format.
	From *time.Time `json:"from,omitempty"`
	// The log search query that was counted.
	Query string `json:"query"`
	// The index of the query in the rule's `queries`.
	RuleQueryIndex int64 `json:"rule_query_index"`
	// The name of the query in the rule, or an empty string if it has none.
	RuleQueryName string `json:"rule_query_name"`
	// What was counted: `rule_query` for the rule's own query, or `log_source` for one source
	// it names, counted because the rule query matched nothing.
	Scope SecurityMonitoringBatchMigrationResourceLogCoverageScope `json:"scope"`
	// The number of those logs that Cloud SIEM analyzed.
	SiemCount *int64 `json:"siem_count,omitempty"`
	// The end of the counted time window, in RFC 3339 format.
	To *time.Time `json:"to,omitempty"`
	// The number of logs the query matched in the window, across all indexes and Flex storage.
	TotalCount *int64 `json:"total_count,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityMonitoringBatchMigrationResourceLogCoverageQuery instantiates a new SecurityMonitoringBatchMigrationResourceLogCoverageQuery object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityMonitoringBatchMigrationResourceLogCoverageQuery(query string, ruleQueryIndex int64, ruleQueryName string, scope SecurityMonitoringBatchMigrationResourceLogCoverageScope) *SecurityMonitoringBatchMigrationResourceLogCoverageQuery {
	this := SecurityMonitoringBatchMigrationResourceLogCoverageQuery{}
	this.Query = query
	this.RuleQueryIndex = ruleQueryIndex
	this.RuleQueryName = ruleQueryName
	this.Scope = scope
	return &this
}

// NewSecurityMonitoringBatchMigrationResourceLogCoverageQueryWithDefaults instantiates a new SecurityMonitoringBatchMigrationResourceLogCoverageQuery object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityMonitoringBatchMigrationResourceLogCoverageQueryWithDefaults() *SecurityMonitoringBatchMigrationResourceLogCoverageQuery {
	this := SecurityMonitoringBatchMigrationResourceLogCoverageQuery{}
	return &this
}

// GetError returns the Error field value if set, zero value otherwise.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) GetError() SecurityMonitoringBatchMigrationResourceLogCoverageError {
	if o == nil || o.Error == nil {
		var ret SecurityMonitoringBatchMigrationResourceLogCoverageError
		return ret
	}
	return *o.Error
}

// GetErrorOk returns a tuple with the Error field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) GetErrorOk() (*SecurityMonitoringBatchMigrationResourceLogCoverageError, bool) {
	if o == nil || o.Error == nil {
		return nil, false
	}
	return o.Error, true
}

// HasError returns a boolean if a field has been set.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) HasError() bool {
	return o != nil && o.Error != nil
}

// SetError gets a reference to the given SecurityMonitoringBatchMigrationResourceLogCoverageError and assigns it to the Error field.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) SetError(v SecurityMonitoringBatchMigrationResourceLogCoverageError) {
	o.Error = &v
}

// GetFrom returns the From field value if set, zero value otherwise.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) GetFrom() time.Time {
	if o == nil || o.From == nil {
		var ret time.Time
		return ret
	}
	return *o.From
}

// GetFromOk returns a tuple with the From field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) GetFromOk() (*time.Time, bool) {
	if o == nil || o.From == nil {
		return nil, false
	}
	return o.From, true
}

// HasFrom returns a boolean if a field has been set.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) HasFrom() bool {
	return o != nil && o.From != nil
}

// SetFrom gets a reference to the given time.Time and assigns it to the From field.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) SetFrom(v time.Time) {
	o.From = &v
}

// GetQuery returns the Query field value.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) GetQuery() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Query
}

// GetQueryOk returns a tuple with the Query field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) GetQueryOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Query, true
}

// SetQuery sets field value.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) SetQuery(v string) {
	o.Query = v
}

// GetRuleQueryIndex returns the RuleQueryIndex field value.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) GetRuleQueryIndex() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.RuleQueryIndex
}

// GetRuleQueryIndexOk returns a tuple with the RuleQueryIndex field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) GetRuleQueryIndexOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RuleQueryIndex, true
}

// SetRuleQueryIndex sets field value.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) SetRuleQueryIndex(v int64) {
	o.RuleQueryIndex = v
}

// GetRuleQueryName returns the RuleQueryName field value.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) GetRuleQueryName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.RuleQueryName
}

// GetRuleQueryNameOk returns a tuple with the RuleQueryName field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) GetRuleQueryNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RuleQueryName, true
}

// SetRuleQueryName sets field value.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) SetRuleQueryName(v string) {
	o.RuleQueryName = v
}

// GetScope returns the Scope field value.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) GetScope() SecurityMonitoringBatchMigrationResourceLogCoverageScope {
	if o == nil {
		var ret SecurityMonitoringBatchMigrationResourceLogCoverageScope
		return ret
	}
	return o.Scope
}

// GetScopeOk returns a tuple with the Scope field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) GetScopeOk() (*SecurityMonitoringBatchMigrationResourceLogCoverageScope, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Scope, true
}

// SetScope sets field value.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) SetScope(v SecurityMonitoringBatchMigrationResourceLogCoverageScope) {
	o.Scope = v
}

// GetSiemCount returns the SiemCount field value if set, zero value otherwise.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) GetSiemCount() int64 {
	if o == nil || o.SiemCount == nil {
		var ret int64
		return ret
	}
	return *o.SiemCount
}

// GetSiemCountOk returns a tuple with the SiemCount field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) GetSiemCountOk() (*int64, bool) {
	if o == nil || o.SiemCount == nil {
		return nil, false
	}
	return o.SiemCount, true
}

// HasSiemCount returns a boolean if a field has been set.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) HasSiemCount() bool {
	return o != nil && o.SiemCount != nil
}

// SetSiemCount gets a reference to the given int64 and assigns it to the SiemCount field.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) SetSiemCount(v int64) {
	o.SiemCount = &v
}

// GetTo returns the To field value if set, zero value otherwise.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) GetTo() time.Time {
	if o == nil || o.To == nil {
		var ret time.Time
		return ret
	}
	return *o.To
}

// GetToOk returns a tuple with the To field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) GetToOk() (*time.Time, bool) {
	if o == nil || o.To == nil {
		return nil, false
	}
	return o.To, true
}

// HasTo returns a boolean if a field has been set.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) HasTo() bool {
	return o != nil && o.To != nil
}

// SetTo gets a reference to the given time.Time and assigns it to the To field.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) SetTo(v time.Time) {
	o.To = &v
}

// GetTotalCount returns the TotalCount field value if set, zero value otherwise.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) GetTotalCount() int64 {
	if o == nil || o.TotalCount == nil {
		var ret int64
		return ret
	}
	return *o.TotalCount
}

// GetTotalCountOk returns a tuple with the TotalCount field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) GetTotalCountOk() (*int64, bool) {
	if o == nil || o.TotalCount == nil {
		return nil, false
	}
	return o.TotalCount, true
}

// HasTotalCount returns a boolean if a field has been set.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) HasTotalCount() bool {
	return o != nil && o.TotalCount != nil
}

// SetTotalCount gets a reference to the given int64 and assigns it to the TotalCount field.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) SetTotalCount(v int64) {
	o.TotalCount = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityMonitoringBatchMigrationResourceLogCoverageQuery) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Error != nil {
		toSerialize["error"] = o.Error
	}
	if o.From != nil {
		if o.From.Nanosecond() == 0 {
			toSerialize["from"] = o.From.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["from"] = o.From.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	toSerialize["query"] = o.Query
	toSerialize["rule_query_index"] = o.RuleQueryIndex
	toSerialize["rule_query_name"] = o.RuleQueryName
	toSerialize["scope"] = o.Scope
	if o.SiemCount != nil {
		toSerialize["siem_count"] = o.SiemCount
	}
	if o.To != nil {
		if o.To.Nanosecond() == 0 {
			toSerialize["to"] = o.To.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["to"] = o.To.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.TotalCount != nil {
		toSerialize["total_count"] = o.TotalCount
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityMonitoringBatchMigrationResourceLogCoverageQuery) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Error          *SecurityMonitoringBatchMigrationResourceLogCoverageError `json:"error,omitempty"`
		From           *time.Time                                                `json:"from,omitempty"`
		Query          *string                                                   `json:"query"`
		RuleQueryIndex *int64                                                    `json:"rule_query_index"`
		RuleQueryName  *string                                                   `json:"rule_query_name"`
		Scope          *SecurityMonitoringBatchMigrationResourceLogCoverageScope `json:"scope"`
		SiemCount      *int64                                                    `json:"siem_count,omitempty"`
		To             *time.Time                                                `json:"to,omitempty"`
		TotalCount     *int64                                                    `json:"total_count,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Query == nil {
		return fmt.Errorf("required field query missing")
	}
	if all.RuleQueryIndex == nil {
		return fmt.Errorf("required field rule_query_index missing")
	}
	if all.RuleQueryName == nil {
		return fmt.Errorf("required field rule_query_name missing")
	}
	if all.Scope == nil {
		return fmt.Errorf("required field scope missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"error", "from", "query", "rule_query_index", "rule_query_name", "scope", "siem_count", "to", "total_count"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Error != nil && !all.Error.IsValid() {
		hasInvalidField = true
	} else {
		o.Error = all.Error
	}
	o.From = all.From
	o.Query = *all.Query
	o.RuleQueryIndex = *all.RuleQueryIndex
	o.RuleQueryName = *all.RuleQueryName
	if !all.Scope.IsValid() {
		hasInvalidField = true
	} else {
		o.Scope = *all.Scope
	}
	o.SiemCount = all.SiemCount
	o.To = all.To
	o.TotalCount = all.TotalCount

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
