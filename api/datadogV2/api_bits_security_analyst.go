// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	_context "context"
	_fmt "fmt"
	_log "log"
	_nethttp "net/http"
	_neturl "net/url"
	"reflect"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// BitsSecurityAnalystApi service type
type BitsSecurityAnalystApi datadog.Service

// AddSecurityAgentOutreachPolicyDomain Add an allowed outreach domain.
// Add one allowed email domain. User outreach is only sent to users whose email domain is allowed. The
// domain must be a fully qualified domain name, like `example.com`; it is lowercased before being stored.
// An organization can allow at most 20 domains.
func (a *BitsSecurityAnalystApi) AddSecurityAgentOutreachPolicyDomain(ctx _context.Context, body SecurityAgentOutreachDomainAddRequest) (SecurityAgentOutreachPolicyResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPost
		localVarPostBody    interface{}
		localVarReturnValue SecurityAgentOutreachPolicyResponse
	)

	operationId := "v2.AddSecurityAgentOutreachPolicyDomain"
	isOperationEnabled := a.Client.Cfg.IsUnstableOperationEnabled(operationId)
	if !isOperationEnabled {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: _fmt.Sprintf("Unstable operation '%s' is disabled", operationId)}
	}
	if isOperationEnabled && a.Client.Cfg.Debug {
		_log.Printf("WARNING: Using unstable operation '%s'", operationId)
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, "v2.BitsSecurityAnalystApi.AddSecurityAgentOutreachPolicyDomain")
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/security_monitoring/security_agent/outreach_policy/allowed_domains"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarHeaderParams["Content-Type"] = "application/json"
	localVarHeaderParams["Accept"] = "application/json"

	// body params
	localVarPostBody = &body
	if a.Client.Cfg.DelegatedTokenConfig != nil {
		err = datadog.UseDelegatedTokenAuth(ctx, &localVarHeaderParams, a.Client.Cfg.DelegatedTokenConfig)
		if err != nil {
			return localVarReturnValue, nil, err
		}
	} else {
		datadog.SetAuthKeys(
			ctx,
			&localVarHeaderParams,
			[2]string{"apiKeyAuth", "DD-API-KEY"},
			[2]string{"appKeyAuth", "DD-APPLICATION-KEY"},
		)
	}
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := datadog.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := datadog.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 409 || localVarHTTPResponse.StatusCode == 429 {
			var v JSONAPIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := datadog.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// CountSecurityAgentInvestigationsOptionalParameters holds optional parameters for CountSecurityAgentInvestigations.
type CountSecurityAgentInvestigationsOptionalParameters struct {
	FilterTitle          *string
	FilterFrom           *string
	FilterTo             *string
	FilterVerdict        *string
	FilterRuleId         *string
	FilterRuleType       *string
	FilterSignalSeverity *string
	FilterSignalSource   *string
	FilterTags           *string
	FilterEntity         *string
}

// NewCountSecurityAgentInvestigationsOptionalParameters creates an empty struct for parameters.
func NewCountSecurityAgentInvestigationsOptionalParameters() *CountSecurityAgentInvestigationsOptionalParameters {
	this := CountSecurityAgentInvestigationsOptionalParameters{}
	return &this
}

// WithFilterTitle sets the corresponding parameter name and returns the struct.
func (r *CountSecurityAgentInvestigationsOptionalParameters) WithFilterTitle(filterTitle string) *CountSecurityAgentInvestigationsOptionalParameters {
	r.FilterTitle = &filterTitle
	return r
}

// WithFilterFrom sets the corresponding parameter name and returns the struct.
func (r *CountSecurityAgentInvestigationsOptionalParameters) WithFilterFrom(filterFrom string) *CountSecurityAgentInvestigationsOptionalParameters {
	r.FilterFrom = &filterFrom
	return r
}

// WithFilterTo sets the corresponding parameter name and returns the struct.
func (r *CountSecurityAgentInvestigationsOptionalParameters) WithFilterTo(filterTo string) *CountSecurityAgentInvestigationsOptionalParameters {
	r.FilterTo = &filterTo
	return r
}

// WithFilterVerdict sets the corresponding parameter name and returns the struct.
func (r *CountSecurityAgentInvestigationsOptionalParameters) WithFilterVerdict(filterVerdict string) *CountSecurityAgentInvestigationsOptionalParameters {
	r.FilterVerdict = &filterVerdict
	return r
}

// WithFilterRuleId sets the corresponding parameter name and returns the struct.
func (r *CountSecurityAgentInvestigationsOptionalParameters) WithFilterRuleId(filterRuleId string) *CountSecurityAgentInvestigationsOptionalParameters {
	r.FilterRuleId = &filterRuleId
	return r
}

// WithFilterRuleType sets the corresponding parameter name and returns the struct.
func (r *CountSecurityAgentInvestigationsOptionalParameters) WithFilterRuleType(filterRuleType string) *CountSecurityAgentInvestigationsOptionalParameters {
	r.FilterRuleType = &filterRuleType
	return r
}

// WithFilterSignalSeverity sets the corresponding parameter name and returns the struct.
func (r *CountSecurityAgentInvestigationsOptionalParameters) WithFilterSignalSeverity(filterSignalSeverity string) *CountSecurityAgentInvestigationsOptionalParameters {
	r.FilterSignalSeverity = &filterSignalSeverity
	return r
}

// WithFilterSignalSource sets the corresponding parameter name and returns the struct.
func (r *CountSecurityAgentInvestigationsOptionalParameters) WithFilterSignalSource(filterSignalSource string) *CountSecurityAgentInvestigationsOptionalParameters {
	r.FilterSignalSource = &filterSignalSource
	return r
}

// WithFilterTags sets the corresponding parameter name and returns the struct.
func (r *CountSecurityAgentInvestigationsOptionalParameters) WithFilterTags(filterTags string) *CountSecurityAgentInvestigationsOptionalParameters {
	r.FilterTags = &filterTags
	return r
}

// WithFilterEntity sets the corresponding parameter name and returns the struct.
func (r *CountSecurityAgentInvestigationsOptionalParameters) WithFilterEntity(filterEntity string) *CountSecurityAgentInvestigationsOptionalParameters {
	r.FilterEntity = &filterEntity
	return r
}

// CountSecurityAgentInvestigations Count Bits Security Analyst investigations.
// Count completed Bits Security Analyst investigations by the values of one field. Buckets are sorted by
// ascending count. With `field=entity` or `field=signal_source`, an investigation counts in the bucket of
// each of its entities or sources.
func (a *BitsSecurityAnalystApi) CountSecurityAgentInvestigations(ctx _context.Context, field SecurityAgentInvestigationCountField, o ...CountSecurityAgentInvestigationsOptionalParameters) (SecurityAgentInvestigationCountsResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue SecurityAgentInvestigationCountsResponse
		optionalParams      CountSecurityAgentInvestigationsOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, datadog.ReportError("only one argument of type CountSecurityAgentInvestigationsOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	operationId := "v2.CountSecurityAgentInvestigations"
	isOperationEnabled := a.Client.Cfg.IsUnstableOperationEnabled(operationId)
	if !isOperationEnabled {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: _fmt.Sprintf("Unstable operation '%s' is disabled", operationId)}
	}
	if isOperationEnabled && a.Client.Cfg.Debug {
		_log.Printf("WARNING: Using unstable operation '%s'", operationId)
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, "v2.BitsSecurityAnalystApi.CountSecurityAgentInvestigations")
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/security_monitoring/security_agent/investigations/count"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarQueryParams.Add("field", datadog.ParameterToString(field, ""))
	if optionalParams.FilterTitle != nil {
		localVarQueryParams.Add("filter[title]", datadog.ParameterToString(*optionalParams.FilterTitle, ""))
	}
	if optionalParams.FilterFrom != nil {
		localVarQueryParams.Add("filter[from]", datadog.ParameterToString(*optionalParams.FilterFrom, ""))
	}
	if optionalParams.FilterTo != nil {
		localVarQueryParams.Add("filter[to]", datadog.ParameterToString(*optionalParams.FilterTo, ""))
	}
	if optionalParams.FilterVerdict != nil {
		localVarQueryParams.Add("filter[verdict]", datadog.ParameterToString(*optionalParams.FilterVerdict, ""))
	}
	if optionalParams.FilterRuleId != nil {
		localVarQueryParams.Add("filter[rule_id]", datadog.ParameterToString(*optionalParams.FilterRuleId, ""))
	}
	if optionalParams.FilterRuleType != nil {
		localVarQueryParams.Add("filter[rule_type]", datadog.ParameterToString(*optionalParams.FilterRuleType, ""))
	}
	if optionalParams.FilterSignalSeverity != nil {
		localVarQueryParams.Add("filter[signal_severity]", datadog.ParameterToString(*optionalParams.FilterSignalSeverity, ""))
	}
	if optionalParams.FilterSignalSource != nil {
		localVarQueryParams.Add("filter[signal_source]", datadog.ParameterToString(*optionalParams.FilterSignalSource, ""))
	}
	if optionalParams.FilterTags != nil {
		localVarQueryParams.Add("filter[tags]", datadog.ParameterToString(*optionalParams.FilterTags, ""))
	}
	if optionalParams.FilterEntity != nil {
		localVarQueryParams.Add("filter[entity]", datadog.ParameterToString(*optionalParams.FilterEntity, ""))
	}
	localVarHeaderParams["Accept"] = "application/json"

	if a.Client.Cfg.DelegatedTokenConfig != nil {
		err = datadog.UseDelegatedTokenAuth(ctx, &localVarHeaderParams, a.Client.Cfg.DelegatedTokenConfig)
		if err != nil {
			return localVarReturnValue, nil, err
		}
	} else {
		datadog.SetAuthKeys(
			ctx,
			&localVarHeaderParams,
			[2]string{"apiKeyAuth", "DD-API-KEY"},
			[2]string{"appKeyAuth", "DD-APPLICATION-KEY"},
		)
	}
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := datadog.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := datadog.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 429 {
			var v JSONAPIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := datadog.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// CreateSecurityAgentInvestigation Create a Bits Security Analyst investigation.
// Start a Bits Security Analyst investigation of a signal, or get its investigation if it already has one.
//
// If the signal already has an investigation, in any state, the response has its latest investigation.
// Otherwise, an investigation starts, and the response has the new investigation in the `investigating` state.
// Set `rerun` to `true` to start a new investigation of a signal that already has one. If the signal's
// investigation is still running, the response has that investigation, and no new one starts.
// While the investigation is `investigating`, the response has a `Retry-After` header.
// The investigation is available right away from `GET /api/v2/security_monitoring/security_agent/investigations/{investigation_id}`.
//
// The response doesn't have the investigation's content: `conclusion`, `signal`, `key_entities`, `key_evidence`,
// `steps`, and `response_suggestions`. To get these attributes, get the investigation by its ID.
//
// This endpoint is rate limited to 30 requests per minute per organization. Every investigation it starts,
// including a rerun, counts toward the organization's monthly investigation limit. Starting an investigation
// returns `429` with the code `monthly_limit_reached` after the organization reaches that limit.
func (a *BitsSecurityAnalystApi) CreateSecurityAgentInvestigation(ctx _context.Context, body SecurityAgentInvestigationCreateRequest) (SecurityAgentInvestigationResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPost
		localVarPostBody    interface{}
		localVarReturnValue SecurityAgentInvestigationResponse
	)

	operationId := "v2.CreateSecurityAgentInvestigation"
	isOperationEnabled := a.Client.Cfg.IsUnstableOperationEnabled(operationId)
	if !isOperationEnabled {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: _fmt.Sprintf("Unstable operation '%s' is disabled", operationId)}
	}
	if isOperationEnabled && a.Client.Cfg.Debug {
		_log.Printf("WARNING: Using unstable operation '%s'", operationId)
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, "v2.BitsSecurityAnalystApi.CreateSecurityAgentInvestigation")
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/security_monitoring/security_agent/investigations"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarHeaderParams["Content-Type"] = "application/json"
	localVarHeaderParams["Accept"] = "application/json"

	// body params
	localVarPostBody = &body
	if a.Client.Cfg.DelegatedTokenConfig != nil {
		err = datadog.UseDelegatedTokenAuth(ctx, &localVarHeaderParams, a.Client.Cfg.DelegatedTokenConfig)
		if err != nil {
			return localVarReturnValue, nil, err
		}
	} else {
		datadog.SetAuthKeys(
			ctx,
			&localVarHeaderParams,
			[2]string{"apiKeyAuth", "DD-API-KEY"},
			[2]string{"appKeyAuth", "DD-APPLICATION-KEY"},
		)
	}
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := datadog.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := datadog.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 409 || localVarHTTPResponse.StatusCode == 422 || localVarHTTPResponse.StatusCode == 429 {
			var v JSONAPIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := datadog.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// CreateSecurityAgentSituationalKnowledge Create a situational knowledge entry.
// Create a situational knowledge entry. The server assigns its `knowledge_id`. A new entry's `status` must be
// `enabled` or `disabled`.
func (a *BitsSecurityAnalystApi) CreateSecurityAgentSituationalKnowledge(ctx _context.Context, body SecurityAgentSituationalKnowledgeRequest) (SecurityAgentSituationalKnowledgeResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPost
		localVarPostBody    interface{}
		localVarReturnValue SecurityAgentSituationalKnowledgeResponse
	)

	operationId := "v2.CreateSecurityAgentSituationalKnowledge"
	isOperationEnabled := a.Client.Cfg.IsUnstableOperationEnabled(operationId)
	if !isOperationEnabled {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: _fmt.Sprintf("Unstable operation '%s' is disabled", operationId)}
	}
	if isOperationEnabled && a.Client.Cfg.Debug {
		_log.Printf("WARNING: Using unstable operation '%s'", operationId)
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, "v2.BitsSecurityAnalystApi.CreateSecurityAgentSituationalKnowledge")
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/security_monitoring/analyst_situational_knowledge"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarHeaderParams["Content-Type"] = "application/json"
	localVarHeaderParams["Accept"] = "application/json"

	// body params
	localVarPostBody = &body
	if a.Client.Cfg.DelegatedTokenConfig != nil {
		err = datadog.UseDelegatedTokenAuth(ctx, &localVarHeaderParams, a.Client.Cfg.DelegatedTokenConfig)
		if err != nil {
			return localVarReturnValue, nil, err
		}
	} else {
		datadog.SetAuthKeys(
			ctx,
			&localVarHeaderParams,
			[2]string{"apiKeyAuth", "DD-API-KEY"},
			[2]string{"appKeyAuth", "DD-APPLICATION-KEY"},
		)
	}
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := datadog.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := datadog.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 409 || localVarHTTPResponse.StatusCode == 429 {
			var v JSONAPIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := datadog.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// DeleteSecurityAgentSituationalKnowledgeOptionalParameters holds optional parameters for DeleteSecurityAgentSituationalKnowledge.
type DeleteSecurityAgentSituationalKnowledgeOptionalParameters struct {
	ExpectedVersion *int64
}

// NewDeleteSecurityAgentSituationalKnowledgeOptionalParameters creates an empty struct for parameters.
func NewDeleteSecurityAgentSituationalKnowledgeOptionalParameters() *DeleteSecurityAgentSituationalKnowledgeOptionalParameters {
	this := DeleteSecurityAgentSituationalKnowledgeOptionalParameters{}
	return &this
}

// WithExpectedVersion sets the corresponding parameter name and returns the struct.
func (r *DeleteSecurityAgentSituationalKnowledgeOptionalParameters) WithExpectedVersion(expectedVersion int64) *DeleteSecurityAgentSituationalKnowledgeOptionalParameters {
	r.ExpectedVersion = &expectedVersion
	return r
}

// DeleteSecurityAgentSituationalKnowledge Delete a situational knowledge entry.
// Delete a situational knowledge entry and return it with status `deleted`. Deleting a deleted entry changes
// nothing.
func (a *BitsSecurityAnalystApi) DeleteSecurityAgentSituationalKnowledge(ctx _context.Context, knowledgeId string, o ...DeleteSecurityAgentSituationalKnowledgeOptionalParameters) (SecurityAgentSituationalKnowledgeResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodDelete
		localVarPostBody    interface{}
		localVarReturnValue SecurityAgentSituationalKnowledgeResponse
		optionalParams      DeleteSecurityAgentSituationalKnowledgeOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, datadog.ReportError("only one argument of type DeleteSecurityAgentSituationalKnowledgeOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	operationId := "v2.DeleteSecurityAgentSituationalKnowledge"
	isOperationEnabled := a.Client.Cfg.IsUnstableOperationEnabled(operationId)
	if !isOperationEnabled {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: _fmt.Sprintf("Unstable operation '%s' is disabled", operationId)}
	}
	if isOperationEnabled && a.Client.Cfg.Debug {
		_log.Printf("WARNING: Using unstable operation '%s'", operationId)
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, "v2.BitsSecurityAnalystApi.DeleteSecurityAgentSituationalKnowledge")
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/security_monitoring/analyst_situational_knowledge/{knowledge_id}"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{knowledge_id}", _neturl.PathEscape(datadog.ParameterToString(knowledgeId, "")))

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	if optionalParams.ExpectedVersion != nil {
		localVarQueryParams.Add("expected_version", datadog.ParameterToString(*optionalParams.ExpectedVersion, ""))
	}
	localVarHeaderParams["Accept"] = "application/json"

	if a.Client.Cfg.DelegatedTokenConfig != nil {
		err = datadog.UseDelegatedTokenAuth(ctx, &localVarHeaderParams, a.Client.Cfg.DelegatedTokenConfig)
		if err != nil {
			return localVarReturnValue, nil, err
		}
	} else {
		datadog.SetAuthKeys(
			ctx,
			&localVarHeaderParams,
			[2]string{"apiKeyAuth", "DD-API-KEY"},
			[2]string{"appKeyAuth", "DD-APPLICATION-KEY"},
		)
	}
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := datadog.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := datadog.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 409 || localVarHTTPResponse.StatusCode == 429 {
			var v JSONAPIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := datadog.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// GetSecurityAgentInvestigationOptionalParameters holds optional parameters for GetSecurityAgentInvestigation.
type GetSecurityAgentInvestigationOptionalParameters struct {
	FieldsInvestigations *[]SecurityAgentInvestigationField
}

// NewGetSecurityAgentInvestigationOptionalParameters creates an empty struct for parameters.
func NewGetSecurityAgentInvestigationOptionalParameters() *GetSecurityAgentInvestigationOptionalParameters {
	this := GetSecurityAgentInvestigationOptionalParameters{}
	return &this
}

// WithFieldsInvestigations sets the corresponding parameter name and returns the struct.
func (r *GetSecurityAgentInvestigationOptionalParameters) WithFieldsInvestigations(fieldsInvestigations []SecurityAgentInvestigationField) *GetSecurityAgentInvestigationOptionalParameters {
	r.FieldsInvestigations = &fieldsInvestigations
	return r
}

// GetSecurityAgentInvestigation Get a Bits Security Analyst investigation.
// Get a Bits Security Analyst investigation by its ID, with its verdict, conclusion, evidence, steps, and
// response suggestions. To also get the full reasoning behind the verdict, the analysis of each step, the
// process trees, or the context knowledge the verdict used, request `verdict_reasoning`, `step_details`,
// `process_lineage`, or `context_knowledge` in `fields[investigations]`. While the investigation is running,
// the response has a `Retry-After` header.
func (a *BitsSecurityAnalystApi) GetSecurityAgentInvestigation(ctx _context.Context, investigationId string, o ...GetSecurityAgentInvestigationOptionalParameters) (SecurityAgentInvestigationResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue SecurityAgentInvestigationResponse
		optionalParams      GetSecurityAgentInvestigationOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, datadog.ReportError("only one argument of type GetSecurityAgentInvestigationOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	operationId := "v2.GetSecurityAgentInvestigation"
	isOperationEnabled := a.Client.Cfg.IsUnstableOperationEnabled(operationId)
	if !isOperationEnabled {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: _fmt.Sprintf("Unstable operation '%s' is disabled", operationId)}
	}
	if isOperationEnabled && a.Client.Cfg.Debug {
		_log.Printf("WARNING: Using unstable operation '%s'", operationId)
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, "v2.BitsSecurityAnalystApi.GetSecurityAgentInvestigation")
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/security_monitoring/security_agent/investigations/{investigation_id}"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{investigation_id}", _neturl.PathEscape(datadog.ParameterToString(investigationId, "")))

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	if optionalParams.FieldsInvestigations != nil {
		localVarQueryParams.Add("fields[investigations]", datadog.ParameterToString(*optionalParams.FieldsInvestigations, "csv"))
	}
	localVarHeaderParams["Accept"] = "application/json"

	if a.Client.Cfg.DelegatedTokenConfig != nil {
		err = datadog.UseDelegatedTokenAuth(ctx, &localVarHeaderParams, a.Client.Cfg.DelegatedTokenConfig)
		if err != nil {
			return localVarReturnValue, nil, err
		}
	} else {
		datadog.SetAuthKeys(
			ctx,
			&localVarHeaderParams,
			[2]string{"apiKeyAuth", "DD-API-KEY"},
			[2]string{"appKeyAuth", "DD-APPLICATION-KEY"},
		)
	}
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := datadog.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := datadog.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 429 {
			var v JSONAPIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := datadog.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// GetSecurityAgentOutreachPolicy Get the user outreach policy.
// Get the organization's user outreach policy for Bits Security Analyst: the outreach mode, the per-rule
// automation state, the allowed email domains that user outreach can be sent to, and, for the caller, domains
// that could be allowed next.
func (a *BitsSecurityAnalystApi) GetSecurityAgentOutreachPolicy(ctx _context.Context) (SecurityAgentOutreachPolicyResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue SecurityAgentOutreachPolicyResponse
	)

	operationId := "v2.GetSecurityAgentOutreachPolicy"
	isOperationEnabled := a.Client.Cfg.IsUnstableOperationEnabled(operationId)
	if !isOperationEnabled {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: _fmt.Sprintf("Unstable operation '%s' is disabled", operationId)}
	}
	if isOperationEnabled && a.Client.Cfg.Debug {
		_log.Printf("WARNING: Using unstable operation '%s'", operationId)
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, "v2.BitsSecurityAnalystApi.GetSecurityAgentOutreachPolicy")
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/security_monitoring/security_agent/outreach_policy"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarHeaderParams["Accept"] = "application/json"

	if a.Client.Cfg.DelegatedTokenConfig != nil {
		err = datadog.UseDelegatedTokenAuth(ctx, &localVarHeaderParams, a.Client.Cfg.DelegatedTokenConfig)
		if err != nil {
			return localVarReturnValue, nil, err
		}
	} else {
		datadog.SetAuthKeys(
			ctx,
			&localVarHeaderParams,
			[2]string{"apiKeyAuth", "DD-API-KEY"},
			[2]string{"appKeyAuth", "DD-APPLICATION-KEY"},
		)
	}
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := datadog.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := datadog.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 429 {
			var v JSONAPIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := datadog.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// GetSecurityAgentSituationalKnowledge Get a situational knowledge entry.
// Get one situational knowledge entry. Returns `404` for an entry the list does not return, such as a deleted
// entry.
func (a *BitsSecurityAnalystApi) GetSecurityAgentSituationalKnowledge(ctx _context.Context, knowledgeId string) (SecurityAgentSituationalKnowledgeResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue SecurityAgentSituationalKnowledgeResponse
	)

	operationId := "v2.GetSecurityAgentSituationalKnowledge"
	isOperationEnabled := a.Client.Cfg.IsUnstableOperationEnabled(operationId)
	if !isOperationEnabled {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: _fmt.Sprintf("Unstable operation '%s' is disabled", operationId)}
	}
	if isOperationEnabled && a.Client.Cfg.Debug {
		_log.Printf("WARNING: Using unstable operation '%s'", operationId)
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, "v2.BitsSecurityAnalystApi.GetSecurityAgentSituationalKnowledge")
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/security_monitoring/analyst_situational_knowledge/{knowledge_id}"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{knowledge_id}", _neturl.PathEscape(datadog.ParameterToString(knowledgeId, "")))

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarHeaderParams["Accept"] = "application/json"

	if a.Client.Cfg.DelegatedTokenConfig != nil {
		err = datadog.UseDelegatedTokenAuth(ctx, &localVarHeaderParams, a.Client.Cfg.DelegatedTokenConfig)
		if err != nil {
			return localVarReturnValue, nil, err
		}
	} else {
		datadog.SetAuthKeys(
			ctx,
			&localVarHeaderParams,
			[2]string{"apiKeyAuth", "DD-API-KEY"},
			[2]string{"appKeyAuth", "DD-APPLICATION-KEY"},
		)
	}
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := datadog.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := datadog.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 429 {
			var v JSONAPIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := datadog.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// GetSecurityAgentSituationalKnowledgeCountsOptionalParameters holds optional parameters for GetSecurityAgentSituationalKnowledgeCounts.
type GetSecurityAgentSituationalKnowledgeCountsOptionalParameters struct {
	Q             *string
	Status        *SecurityAgentSituationalKnowledgeNonDeletedStatus
	AuthorUuid    *[]string
	KnowledgeId   *[]string
	ExpiresBefore *time.Time
	ExpiresAfter  *time.Time
}

// NewGetSecurityAgentSituationalKnowledgeCountsOptionalParameters creates an empty struct for parameters.
func NewGetSecurityAgentSituationalKnowledgeCountsOptionalParameters() *GetSecurityAgentSituationalKnowledgeCountsOptionalParameters {
	this := GetSecurityAgentSituationalKnowledgeCountsOptionalParameters{}
	return &this
}

// WithQ sets the corresponding parameter name and returns the struct.
func (r *GetSecurityAgentSituationalKnowledgeCountsOptionalParameters) WithQ(q string) *GetSecurityAgentSituationalKnowledgeCountsOptionalParameters {
	r.Q = &q
	return r
}

// WithStatus sets the corresponding parameter name and returns the struct.
func (r *GetSecurityAgentSituationalKnowledgeCountsOptionalParameters) WithStatus(status SecurityAgentSituationalKnowledgeNonDeletedStatus) *GetSecurityAgentSituationalKnowledgeCountsOptionalParameters {
	r.Status = &status
	return r
}

// WithAuthorUuid sets the corresponding parameter name and returns the struct.
func (r *GetSecurityAgentSituationalKnowledgeCountsOptionalParameters) WithAuthorUuid(authorUuid []string) *GetSecurityAgentSituationalKnowledgeCountsOptionalParameters {
	r.AuthorUuid = &authorUuid
	return r
}

// WithKnowledgeId sets the corresponding parameter name and returns the struct.
func (r *GetSecurityAgentSituationalKnowledgeCountsOptionalParameters) WithKnowledgeId(knowledgeId []string) *GetSecurityAgentSituationalKnowledgeCountsOptionalParameters {
	r.KnowledgeId = &knowledgeId
	return r
}

// WithExpiresBefore sets the corresponding parameter name and returns the struct.
func (r *GetSecurityAgentSituationalKnowledgeCountsOptionalParameters) WithExpiresBefore(expiresBefore time.Time) *GetSecurityAgentSituationalKnowledgeCountsOptionalParameters {
	r.ExpiresBefore = &expiresBefore
	return r
}

// WithExpiresAfter sets the corresponding parameter name and returns the struct.
func (r *GetSecurityAgentSituationalKnowledgeCountsOptionalParameters) WithExpiresAfter(expiresAfter time.Time) *GetSecurityAgentSituationalKnowledgeCountsOptionalParameters {
	r.ExpiresAfter = &expiresAfter
	return r
}

// GetSecurityAgentSituationalKnowledgeCounts Count situational knowledge entries.
// Count the organization's situational knowledge entries that match the filters, grouped by the `group_by`
// fields. Returns one bucket per combination of the grouped values, at most 50 buckets, largest first.
func (a *BitsSecurityAnalystApi) GetSecurityAgentSituationalKnowledgeCounts(ctx _context.Context, groupBy []SecurityAgentSituationalKnowledgeGroupBy, o ...GetSecurityAgentSituationalKnowledgeCountsOptionalParameters) (SecurityAgentSituationalKnowledgeCountsResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue SecurityAgentSituationalKnowledgeCountsResponse
		optionalParams      GetSecurityAgentSituationalKnowledgeCountsOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, datadog.ReportError("only one argument of type GetSecurityAgentSituationalKnowledgeCountsOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	operationId := "v2.GetSecurityAgentSituationalKnowledgeCounts"
	isOperationEnabled := a.Client.Cfg.IsUnstableOperationEnabled(operationId)
	if !isOperationEnabled {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: _fmt.Sprintf("Unstable operation '%s' is disabled", operationId)}
	}
	if isOperationEnabled && a.Client.Cfg.Debug {
		_log.Printf("WARNING: Using unstable operation '%s'", operationId)
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, "v2.BitsSecurityAnalystApi.GetSecurityAgentSituationalKnowledgeCounts")
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/security_monitoring/analyst_situational_knowledge/counts"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	if len(groupBy) < 1 {
		return localVarReturnValue, nil, datadog.ReportError("groupBy must have at least 1 elements")
	}
	t := groupBy
	if reflect.TypeOf(t).Kind() == reflect.Slice {
		s := reflect.ValueOf(t)
		for i := 0; i < s.Len(); i++ {
			localVarQueryParams.Add("group_by", datadog.ParameterToString(s.Index(i), "multi"))
		}
	} else {
		localVarQueryParams.Add("group_by", datadog.ParameterToString(t, "multi"))
	}
	if optionalParams.Q != nil {
		localVarQueryParams.Add("q", datadog.ParameterToString(*optionalParams.Q, ""))
	}
	if optionalParams.Status != nil {
		localVarQueryParams.Add("status", datadog.ParameterToString(*optionalParams.Status, ""))
	}
	if optionalParams.AuthorUuid != nil {
		t := *optionalParams.AuthorUuid
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("author_uuid", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("author_uuid", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.KnowledgeId != nil {
		t := *optionalParams.KnowledgeId
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("knowledge_id", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("knowledge_id", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.ExpiresBefore != nil {
		localVarQueryParams.Add("expires_before", datadog.ParameterToString(*optionalParams.ExpiresBefore, ""))
	}
	if optionalParams.ExpiresAfter != nil {
		localVarQueryParams.Add("expires_after", datadog.ParameterToString(*optionalParams.ExpiresAfter, ""))
	}
	localVarHeaderParams["Accept"] = "application/json"

	if a.Client.Cfg.DelegatedTokenConfig != nil {
		err = datadog.UseDelegatedTokenAuth(ctx, &localVarHeaderParams, a.Client.Cfg.DelegatedTokenConfig)
		if err != nil {
			return localVarReturnValue, nil, err
		}
	} else {
		datadog.SetAuthKeys(
			ctx,
			&localVarHeaderParams,
			[2]string{"apiKeyAuth", "DD-API-KEY"},
			[2]string{"appKeyAuth", "DD-APPLICATION-KEY"},
		)
	}
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := datadog.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := datadog.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 429 {
			var v JSONAPIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := datadog.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// ListSecurityAgentInvestigationsOptionalParameters holds optional parameters for ListSecurityAgentInvestigations.
type ListSecurityAgentInvestigationsOptionalParameters struct {
	FilterSignalId       *string
	FilterTitle          *string
	FilterFrom           *string
	FilterTo             *string
	FilterVerdict        *string
	FilterState          *string
	FilterRuleId         *string
	FilterRuleType       *string
	FilterSignalSeverity *string
	FilterSignalSource   *string
	FilterTags           *string
	FilterEntity         *string
	Sort                 *string
	PageNumber           *int64
	PageSize             *int64
}

// NewListSecurityAgentInvestigationsOptionalParameters creates an empty struct for parameters.
func NewListSecurityAgentInvestigationsOptionalParameters() *ListSecurityAgentInvestigationsOptionalParameters {
	this := ListSecurityAgentInvestigationsOptionalParameters{}
	return &this
}

// WithFilterSignalId sets the corresponding parameter name and returns the struct.
func (r *ListSecurityAgentInvestigationsOptionalParameters) WithFilterSignalId(filterSignalId string) *ListSecurityAgentInvestigationsOptionalParameters {
	r.FilterSignalId = &filterSignalId
	return r
}

// WithFilterTitle sets the corresponding parameter name and returns the struct.
func (r *ListSecurityAgentInvestigationsOptionalParameters) WithFilterTitle(filterTitle string) *ListSecurityAgentInvestigationsOptionalParameters {
	r.FilterTitle = &filterTitle
	return r
}

// WithFilterFrom sets the corresponding parameter name and returns the struct.
func (r *ListSecurityAgentInvestigationsOptionalParameters) WithFilterFrom(filterFrom string) *ListSecurityAgentInvestigationsOptionalParameters {
	r.FilterFrom = &filterFrom
	return r
}

// WithFilterTo sets the corresponding parameter name and returns the struct.
func (r *ListSecurityAgentInvestigationsOptionalParameters) WithFilterTo(filterTo string) *ListSecurityAgentInvestigationsOptionalParameters {
	r.FilterTo = &filterTo
	return r
}

// WithFilterVerdict sets the corresponding parameter name and returns the struct.
func (r *ListSecurityAgentInvestigationsOptionalParameters) WithFilterVerdict(filterVerdict string) *ListSecurityAgentInvestigationsOptionalParameters {
	r.FilterVerdict = &filterVerdict
	return r
}

// WithFilterState sets the corresponding parameter name and returns the struct.
func (r *ListSecurityAgentInvestigationsOptionalParameters) WithFilterState(filterState string) *ListSecurityAgentInvestigationsOptionalParameters {
	r.FilterState = &filterState
	return r
}

// WithFilterRuleId sets the corresponding parameter name and returns the struct.
func (r *ListSecurityAgentInvestigationsOptionalParameters) WithFilterRuleId(filterRuleId string) *ListSecurityAgentInvestigationsOptionalParameters {
	r.FilterRuleId = &filterRuleId
	return r
}

// WithFilterRuleType sets the corresponding parameter name and returns the struct.
func (r *ListSecurityAgentInvestigationsOptionalParameters) WithFilterRuleType(filterRuleType string) *ListSecurityAgentInvestigationsOptionalParameters {
	r.FilterRuleType = &filterRuleType
	return r
}

// WithFilterSignalSeverity sets the corresponding parameter name and returns the struct.
func (r *ListSecurityAgentInvestigationsOptionalParameters) WithFilterSignalSeverity(filterSignalSeverity string) *ListSecurityAgentInvestigationsOptionalParameters {
	r.FilterSignalSeverity = &filterSignalSeverity
	return r
}

// WithFilterSignalSource sets the corresponding parameter name and returns the struct.
func (r *ListSecurityAgentInvestigationsOptionalParameters) WithFilterSignalSource(filterSignalSource string) *ListSecurityAgentInvestigationsOptionalParameters {
	r.FilterSignalSource = &filterSignalSource
	return r
}

// WithFilterTags sets the corresponding parameter name and returns the struct.
func (r *ListSecurityAgentInvestigationsOptionalParameters) WithFilterTags(filterTags string) *ListSecurityAgentInvestigationsOptionalParameters {
	r.FilterTags = &filterTags
	return r
}

// WithFilterEntity sets the corresponding parameter name and returns the struct.
func (r *ListSecurityAgentInvestigationsOptionalParameters) WithFilterEntity(filterEntity string) *ListSecurityAgentInvestigationsOptionalParameters {
	r.FilterEntity = &filterEntity
	return r
}

// WithSort sets the corresponding parameter name and returns the struct.
func (r *ListSecurityAgentInvestigationsOptionalParameters) WithSort(sort string) *ListSecurityAgentInvestigationsOptionalParameters {
	r.Sort = &sort
	return r
}

// WithPageNumber sets the corresponding parameter name and returns the struct.
func (r *ListSecurityAgentInvestigationsOptionalParameters) WithPageNumber(pageNumber int64) *ListSecurityAgentInvestigationsOptionalParameters {
	r.PageNumber = &pageNumber
	return r
}

// WithPageSize sets the corresponding parameter name and returns the struct.
func (r *ListSecurityAgentInvestigationsOptionalParameters) WithPageSize(pageSize int64) *ListSecurityAgentInvestigationsOptionalParameters {
	r.PageSize = &pageSize
	return r
}

// ListSecurityAgentInvestigations List Bits Security Analyst investigations.
// List Bits Security Analyst investigations.
//
// Without `filter[signal_id]`, returns the latest investigation of each signal, filtered, sorted, and paginated.
// With `filter[signal_id]`, returns every investigation of that signal, newest first. When the signal has no
// investigation, the first page carries `meta.reason`, which says why.
func (a *BitsSecurityAnalystApi) ListSecurityAgentInvestigations(ctx _context.Context, o ...ListSecurityAgentInvestigationsOptionalParameters) (SecurityAgentInvestigationsListResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue SecurityAgentInvestigationsListResponse
		optionalParams      ListSecurityAgentInvestigationsOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, datadog.ReportError("only one argument of type ListSecurityAgentInvestigationsOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	operationId := "v2.ListSecurityAgentInvestigations"
	isOperationEnabled := a.Client.Cfg.IsUnstableOperationEnabled(operationId)
	if !isOperationEnabled {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: _fmt.Sprintf("Unstable operation '%s' is disabled", operationId)}
	}
	if isOperationEnabled && a.Client.Cfg.Debug {
		_log.Printf("WARNING: Using unstable operation '%s'", operationId)
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, "v2.BitsSecurityAnalystApi.ListSecurityAgentInvestigations")
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/security_monitoring/security_agent/investigations"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	if optionalParams.FilterSignalId != nil {
		localVarQueryParams.Add("filter[signal_id]", datadog.ParameterToString(*optionalParams.FilterSignalId, ""))
	}
	if optionalParams.FilterTitle != nil {
		localVarQueryParams.Add("filter[title]", datadog.ParameterToString(*optionalParams.FilterTitle, ""))
	}
	if optionalParams.FilterFrom != nil {
		localVarQueryParams.Add("filter[from]", datadog.ParameterToString(*optionalParams.FilterFrom, ""))
	}
	if optionalParams.FilterTo != nil {
		localVarQueryParams.Add("filter[to]", datadog.ParameterToString(*optionalParams.FilterTo, ""))
	}
	if optionalParams.FilterVerdict != nil {
		localVarQueryParams.Add("filter[verdict]", datadog.ParameterToString(*optionalParams.FilterVerdict, ""))
	}
	if optionalParams.FilterState != nil {
		localVarQueryParams.Add("filter[state]", datadog.ParameterToString(*optionalParams.FilterState, ""))
	}
	if optionalParams.FilterRuleId != nil {
		localVarQueryParams.Add("filter[rule_id]", datadog.ParameterToString(*optionalParams.FilterRuleId, ""))
	}
	if optionalParams.FilterRuleType != nil {
		localVarQueryParams.Add("filter[rule_type]", datadog.ParameterToString(*optionalParams.FilterRuleType, ""))
	}
	if optionalParams.FilterSignalSeverity != nil {
		localVarQueryParams.Add("filter[signal_severity]", datadog.ParameterToString(*optionalParams.FilterSignalSeverity, ""))
	}
	if optionalParams.FilterSignalSource != nil {
		localVarQueryParams.Add("filter[signal_source]", datadog.ParameterToString(*optionalParams.FilterSignalSource, ""))
	}
	if optionalParams.FilterTags != nil {
		localVarQueryParams.Add("filter[tags]", datadog.ParameterToString(*optionalParams.FilterTags, ""))
	}
	if optionalParams.FilterEntity != nil {
		localVarQueryParams.Add("filter[entity]", datadog.ParameterToString(*optionalParams.FilterEntity, ""))
	}
	if optionalParams.Sort != nil {
		localVarQueryParams.Add("sort", datadog.ParameterToString(*optionalParams.Sort, ""))
	}
	if optionalParams.PageNumber != nil {
		localVarQueryParams.Add("page[number]", datadog.ParameterToString(*optionalParams.PageNumber, ""))
	}
	if optionalParams.PageSize != nil {
		localVarQueryParams.Add("page[size]", datadog.ParameterToString(*optionalParams.PageSize, ""))
	}
	localVarHeaderParams["Accept"] = "application/json"

	if a.Client.Cfg.DelegatedTokenConfig != nil {
		err = datadog.UseDelegatedTokenAuth(ctx, &localVarHeaderParams, a.Client.Cfg.DelegatedTokenConfig)
		if err != nil {
			return localVarReturnValue, nil, err
		}
	} else {
		datadog.SetAuthKeys(
			ctx,
			&localVarHeaderParams,
			[2]string{"apiKeyAuth", "DD-API-KEY"},
			[2]string{"appKeyAuth", "DD-APPLICATION-KEY"},
		)
	}
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := datadog.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := datadog.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 429 {
			var v JSONAPIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := datadog.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// ListSecurityAgentSituationalKnowledgeOptionalParameters holds optional parameters for ListSecurityAgentSituationalKnowledge.
type ListSecurityAgentSituationalKnowledgeOptionalParameters struct {
	Q             *string
	Status        *SecurityAgentSituationalKnowledgeNonDeletedStatus
	AuthorUuid    *[]string
	KnowledgeId   *[]string
	ExpiresBefore *time.Time
	ExpiresAfter  *time.Time
	Sort          *string
	PageNumber    *int64
	PageSize      *int64
}

// NewListSecurityAgentSituationalKnowledgeOptionalParameters creates an empty struct for parameters.
func NewListSecurityAgentSituationalKnowledgeOptionalParameters() *ListSecurityAgentSituationalKnowledgeOptionalParameters {
	this := ListSecurityAgentSituationalKnowledgeOptionalParameters{}
	return &this
}

// WithQ sets the corresponding parameter name and returns the struct.
func (r *ListSecurityAgentSituationalKnowledgeOptionalParameters) WithQ(q string) *ListSecurityAgentSituationalKnowledgeOptionalParameters {
	r.Q = &q
	return r
}

// WithStatus sets the corresponding parameter name and returns the struct.
func (r *ListSecurityAgentSituationalKnowledgeOptionalParameters) WithStatus(status SecurityAgentSituationalKnowledgeNonDeletedStatus) *ListSecurityAgentSituationalKnowledgeOptionalParameters {
	r.Status = &status
	return r
}

// WithAuthorUuid sets the corresponding parameter name and returns the struct.
func (r *ListSecurityAgentSituationalKnowledgeOptionalParameters) WithAuthorUuid(authorUuid []string) *ListSecurityAgentSituationalKnowledgeOptionalParameters {
	r.AuthorUuid = &authorUuid
	return r
}

// WithKnowledgeId sets the corresponding parameter name and returns the struct.
func (r *ListSecurityAgentSituationalKnowledgeOptionalParameters) WithKnowledgeId(knowledgeId []string) *ListSecurityAgentSituationalKnowledgeOptionalParameters {
	r.KnowledgeId = &knowledgeId
	return r
}

// WithExpiresBefore sets the corresponding parameter name and returns the struct.
func (r *ListSecurityAgentSituationalKnowledgeOptionalParameters) WithExpiresBefore(expiresBefore time.Time) *ListSecurityAgentSituationalKnowledgeOptionalParameters {
	r.ExpiresBefore = &expiresBefore
	return r
}

// WithExpiresAfter sets the corresponding parameter name and returns the struct.
func (r *ListSecurityAgentSituationalKnowledgeOptionalParameters) WithExpiresAfter(expiresAfter time.Time) *ListSecurityAgentSituationalKnowledgeOptionalParameters {
	r.ExpiresAfter = &expiresAfter
	return r
}

// WithSort sets the corresponding parameter name and returns the struct.
func (r *ListSecurityAgentSituationalKnowledgeOptionalParameters) WithSort(sort string) *ListSecurityAgentSituationalKnowledgeOptionalParameters {
	r.Sort = &sort
	return r
}

// WithPageNumber sets the corresponding parameter name and returns the struct.
func (r *ListSecurityAgentSituationalKnowledgeOptionalParameters) WithPageNumber(pageNumber int64) *ListSecurityAgentSituationalKnowledgeOptionalParameters {
	r.PageNumber = &pageNumber
	return r
}

// WithPageSize sets the corresponding parameter name and returns the struct.
func (r *ListSecurityAgentSituationalKnowledgeOptionalParameters) WithPageSize(pageSize int64) *ListSecurityAgentSituationalKnowledgeOptionalParameters {
	r.PageSize = &pageSize
	return r
}

// ListSecurityAgentSituationalKnowledge List situational knowledge entries.
// List the organization's situational knowledge: short notes that Bits Security Analyst reads in the
// investigations they apply to. Entries are filtered, sorted, and paginated; `meta.total_count` is the size of
// the filtered set. Deleted entries are never returned.
func (a *BitsSecurityAnalystApi) ListSecurityAgentSituationalKnowledge(ctx _context.Context, o ...ListSecurityAgentSituationalKnowledgeOptionalParameters) (SecurityAgentSituationalKnowledgeListResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue SecurityAgentSituationalKnowledgeListResponse
		optionalParams      ListSecurityAgentSituationalKnowledgeOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, datadog.ReportError("only one argument of type ListSecurityAgentSituationalKnowledgeOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	operationId := "v2.ListSecurityAgentSituationalKnowledge"
	isOperationEnabled := a.Client.Cfg.IsUnstableOperationEnabled(operationId)
	if !isOperationEnabled {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: _fmt.Sprintf("Unstable operation '%s' is disabled", operationId)}
	}
	if isOperationEnabled && a.Client.Cfg.Debug {
		_log.Printf("WARNING: Using unstable operation '%s'", operationId)
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, "v2.BitsSecurityAnalystApi.ListSecurityAgentSituationalKnowledge")
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/security_monitoring/analyst_situational_knowledge"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	if optionalParams.Q != nil {
		localVarQueryParams.Add("q", datadog.ParameterToString(*optionalParams.Q, ""))
	}
	if optionalParams.Status != nil {
		localVarQueryParams.Add("status", datadog.ParameterToString(*optionalParams.Status, ""))
	}
	if optionalParams.AuthorUuid != nil {
		t := *optionalParams.AuthorUuid
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("author_uuid", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("author_uuid", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.KnowledgeId != nil {
		t := *optionalParams.KnowledgeId
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("knowledge_id", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("knowledge_id", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.ExpiresBefore != nil {
		localVarQueryParams.Add("expires_before", datadog.ParameterToString(*optionalParams.ExpiresBefore, ""))
	}
	if optionalParams.ExpiresAfter != nil {
		localVarQueryParams.Add("expires_after", datadog.ParameterToString(*optionalParams.ExpiresAfter, ""))
	}
	if optionalParams.Sort != nil {
		localVarQueryParams.Add("sort", datadog.ParameterToString(*optionalParams.Sort, ""))
	}
	if optionalParams.PageNumber != nil {
		localVarQueryParams.Add("page[number]", datadog.ParameterToString(*optionalParams.PageNumber, ""))
	}
	if optionalParams.PageSize != nil {
		localVarQueryParams.Add("page[size]", datadog.ParameterToString(*optionalParams.PageSize, ""))
	}
	localVarHeaderParams["Accept"] = "application/json"

	if a.Client.Cfg.DelegatedTokenConfig != nil {
		err = datadog.UseDelegatedTokenAuth(ctx, &localVarHeaderParams, a.Client.Cfg.DelegatedTokenConfig)
		if err != nil {
			return localVarReturnValue, nil, err
		}
	} else {
		datadog.SetAuthKeys(
			ctx,
			&localVarHeaderParams,
			[2]string{"apiKeyAuth", "DD-API-KEY"},
			[2]string{"appKeyAuth", "DD-APPLICATION-KEY"},
		)
	}
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := datadog.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := datadog.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 429 {
			var v JSONAPIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := datadog.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// RemoveSecurityAgentOutreachPolicyDomain Remove an allowed outreach domain.
// Remove one allowed email domain, by its name.
func (a *BitsSecurityAnalystApi) RemoveSecurityAgentOutreachPolicyDomain(ctx _context.Context, domain string) (SecurityAgentOutreachPolicyResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodDelete
		localVarPostBody    interface{}
		localVarReturnValue SecurityAgentOutreachPolicyResponse
	)

	operationId := "v2.RemoveSecurityAgentOutreachPolicyDomain"
	isOperationEnabled := a.Client.Cfg.IsUnstableOperationEnabled(operationId)
	if !isOperationEnabled {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: _fmt.Sprintf("Unstable operation '%s' is disabled", operationId)}
	}
	if isOperationEnabled && a.Client.Cfg.Debug {
		_log.Printf("WARNING: Using unstable operation '%s'", operationId)
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, "v2.BitsSecurityAnalystApi.RemoveSecurityAgentOutreachPolicyDomain")
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/security_monitoring/security_agent/outreach_policy/allowed_domains/{domain}"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{domain}", _neturl.PathEscape(datadog.ParameterToString(domain, "")))

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarHeaderParams["Accept"] = "application/json"

	if a.Client.Cfg.DelegatedTokenConfig != nil {
		err = datadog.UseDelegatedTokenAuth(ctx, &localVarHeaderParams, a.Client.Cfg.DelegatedTokenConfig)
		if err != nil {
			return localVarReturnValue, nil, err
		}
	} else {
		datadog.SetAuthKeys(
			ctx,
			&localVarHeaderParams,
			[2]string{"apiKeyAuth", "DD-API-KEY"},
			[2]string{"appKeyAuth", "DD-APPLICATION-KEY"},
		)
	}
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := datadog.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := datadog.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 409 || localVarHTTPResponse.StatusCode == 429 {
			var v JSONAPIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := datadog.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// UpdateSecurityAgentOutreachMode Update the outreach mode.
// Set the organization's outreach mode: `off` (no user outreach), `manual` (outreach is only sent when an
// analyst triggers it), or `automated` (rules with outreach enabled auto-send automated interviews to users
// whose email domain is allowed).
func (a *BitsSecurityAnalystApi) UpdateSecurityAgentOutreachMode(ctx _context.Context, body SecurityAgentOutreachModeUpdateRequest) (SecurityAgentOutreachModeResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPut
		localVarPostBody    interface{}
		localVarReturnValue SecurityAgentOutreachModeResponse
	)

	operationId := "v2.UpdateSecurityAgentOutreachMode"
	isOperationEnabled := a.Client.Cfg.IsUnstableOperationEnabled(operationId)
	if !isOperationEnabled {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: _fmt.Sprintf("Unstable operation '%s' is disabled", operationId)}
	}
	if isOperationEnabled && a.Client.Cfg.Debug {
		_log.Printf("WARNING: Using unstable operation '%s'", operationId)
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, "v2.BitsSecurityAnalystApi.UpdateSecurityAgentOutreachMode")
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/security_monitoring/security_agent/outreach_policy"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarHeaderParams["Content-Type"] = "application/json"
	localVarHeaderParams["Accept"] = "application/json"

	// body params
	localVarPostBody = &body
	if a.Client.Cfg.DelegatedTokenConfig != nil {
		err = datadog.UseDelegatedTokenAuth(ctx, &localVarHeaderParams, a.Client.Cfg.DelegatedTokenConfig)
		if err != nil {
			return localVarReturnValue, nil, err
		}
	} else {
		datadog.SetAuthKeys(
			ctx,
			&localVarHeaderParams,
			[2]string{"apiKeyAuth", "DD-API-KEY"},
			[2]string{"appKeyAuth", "DD-APPLICATION-KEY"},
		)
	}
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := datadog.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := datadog.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 429 {
			var v JSONAPIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := datadog.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// UpdateSecurityAgentOutreachPolicyRules Update outreach policy rules.
// Upsert the outreach automation state of detection rules. Each rule in the request gets the given state;
// rules not in the request keep their state. A rule with `is_enabled: true` auto-sends automated interviews
// in `automated` mode.
func (a *BitsSecurityAnalystApi) UpdateSecurityAgentOutreachPolicyRules(ctx _context.Context, body SecurityAgentOutreachRulesUpdateRequest) (SecurityAgentOutreachPolicyResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPost
		localVarPostBody    interface{}
		localVarReturnValue SecurityAgentOutreachPolicyResponse
	)

	operationId := "v2.UpdateSecurityAgentOutreachPolicyRules"
	isOperationEnabled := a.Client.Cfg.IsUnstableOperationEnabled(operationId)
	if !isOperationEnabled {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: _fmt.Sprintf("Unstable operation '%s' is disabled", operationId)}
	}
	if isOperationEnabled && a.Client.Cfg.Debug {
		_log.Printf("WARNING: Using unstable operation '%s'", operationId)
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, "v2.BitsSecurityAnalystApi.UpdateSecurityAgentOutreachPolicyRules")
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/security_monitoring/security_agent/outreach_policy/rules"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarHeaderParams["Content-Type"] = "application/json"
	localVarHeaderParams["Accept"] = "application/json"

	// body params
	localVarPostBody = &body
	if a.Client.Cfg.DelegatedTokenConfig != nil {
		err = datadog.UseDelegatedTokenAuth(ctx, &localVarHeaderParams, a.Client.Cfg.DelegatedTokenConfig)
		if err != nil {
			return localVarReturnValue, nil, err
		}
	} else {
		datadog.SetAuthKeys(
			ctx,
			&localVarHeaderParams,
			[2]string{"apiKeyAuth", "DD-API-KEY"},
			[2]string{"appKeyAuth", "DD-APPLICATION-KEY"},
		)
	}
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := datadog.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := datadog.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 409 || localVarHTTPResponse.StatusCode == 429 {
			var v JSONAPIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := datadog.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// UpdateSecurityAgentSituationalKnowledge Update a situational knowledge entry.
// Replace a situational knowledge entry with the given fields. Each change increments `version`; sending the
// current fields again changes nothing.
//
// To approve an entry Bits Security Analyst suggested (status `pending_approval`), send the reviewed fields
// with `approve: true`, `status: enabled`, and the reviewed `expected_version`. Editing a pending entry also
// requires `expected_version`.
func (a *BitsSecurityAnalystApi) UpdateSecurityAgentSituationalKnowledge(ctx _context.Context, knowledgeId string, body SecurityAgentSituationalKnowledgeRequest) (SecurityAgentSituationalKnowledgeResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPut
		localVarPostBody    interface{}
		localVarReturnValue SecurityAgentSituationalKnowledgeResponse
	)

	operationId := "v2.UpdateSecurityAgentSituationalKnowledge"
	isOperationEnabled := a.Client.Cfg.IsUnstableOperationEnabled(operationId)
	if !isOperationEnabled {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: _fmt.Sprintf("Unstable operation '%s' is disabled", operationId)}
	}
	if isOperationEnabled && a.Client.Cfg.Debug {
		_log.Printf("WARNING: Using unstable operation '%s'", operationId)
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, "v2.BitsSecurityAnalystApi.UpdateSecurityAgentSituationalKnowledge")
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/security_monitoring/analyst_situational_knowledge/{knowledge_id}"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{knowledge_id}", _neturl.PathEscape(datadog.ParameterToString(knowledgeId, "")))

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarHeaderParams["Content-Type"] = "application/json"
	localVarHeaderParams["Accept"] = "application/json"

	// body params
	localVarPostBody = &body
	if a.Client.Cfg.DelegatedTokenConfig != nil {
		err = datadog.UseDelegatedTokenAuth(ctx, &localVarHeaderParams, a.Client.Cfg.DelegatedTokenConfig)
		if err != nil {
			return localVarReturnValue, nil, err
		}
	} else {
		datadog.SetAuthKeys(
			ctx,
			&localVarHeaderParams,
			[2]string{"apiKeyAuth", "DD-API-KEY"},
			[2]string{"appKeyAuth", "DD-APPLICATION-KEY"},
		)
	}
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := datadog.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := datadog.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 409 || localVarHTTPResponse.StatusCode == 429 {
			var v JSONAPIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := datadog.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// NewBitsSecurityAnalystApi Returns NewBitsSecurityAnalystApi.
func NewBitsSecurityAnalystApi(client *datadog.APIClient) *BitsSecurityAnalystApi {
	return &BitsSecurityAnalystApi{
		Client: client,
	}
}
