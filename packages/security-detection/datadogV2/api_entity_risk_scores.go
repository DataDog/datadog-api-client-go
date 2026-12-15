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

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// EntityRiskScoresApi service type
type EntityRiskScoresApi datadog.Service

// GetEntityRiskContributorsOptionalParameters holds optional parameters for GetEntityRiskContributors.
type GetEntityRiskContributorsOptionalParameters struct {
	Limit                  *int64
	Sort                   *EntityRiskContributorsSort
	FilterType             *[]EntityRiskContributorType
	FilterSeverity         *[]SecurityEntityRiskScoreAttributesSeverity
	FilterLogSource        *[]string
	FilterContributingOnly *bool
}

// NewGetEntityRiskContributorsOptionalParameters creates an empty struct for parameters.
func NewGetEntityRiskContributorsOptionalParameters() *GetEntityRiskContributorsOptionalParameters {
	this := GetEntityRiskContributorsOptionalParameters{}
	return &this
}

// WithLimit sets the corresponding parameter name and returns the struct.
func (r *GetEntityRiskContributorsOptionalParameters) WithLimit(limit int64) *GetEntityRiskContributorsOptionalParameters {
	r.Limit = &limit
	return r
}

// WithSort sets the corresponding parameter name and returns the struct.
func (r *GetEntityRiskContributorsOptionalParameters) WithSort(sort EntityRiskContributorsSort) *GetEntityRiskContributorsOptionalParameters {
	r.Sort = &sort
	return r
}

// WithFilterType sets the corresponding parameter name and returns the struct.
func (r *GetEntityRiskContributorsOptionalParameters) WithFilterType(filterType []EntityRiskContributorType) *GetEntityRiskContributorsOptionalParameters {
	r.FilterType = &filterType
	return r
}

// WithFilterSeverity sets the corresponding parameter name and returns the struct.
func (r *GetEntityRiskContributorsOptionalParameters) WithFilterSeverity(filterSeverity []SecurityEntityRiskScoreAttributesSeverity) *GetEntityRiskContributorsOptionalParameters {
	r.FilterSeverity = &filterSeverity
	return r
}

// WithFilterLogSource sets the corresponding parameter name and returns the struct.
func (r *GetEntityRiskContributorsOptionalParameters) WithFilterLogSource(filterLogSource []string) *GetEntityRiskContributorsOptionalParameters {
	r.FilterLogSource = &filterLogSource
	return r
}

// WithFilterContributingOnly sets the corresponding parameter name and returns the struct.
func (r *GetEntityRiskContributorsOptionalParameters) WithFilterContributingOnly(filterContributingOnly bool) *GetEntityRiskContributorsOptionalParameters {
	r.FilterContributingOnly = &filterContributingOnly
	return r
}

// GetEntityRiskContributors Get Entity Risk Contributors.
// Get the contributors driving an entity's risk score over a fixed two-week window: the detection rules, misconfigurations, and identity risks behind the score, ranked across types by their score impact. The response also includes the per-type composition of the score and any entity-level score modifiers. Use this endpoint to find what drives an entity's risk score. For deeper investigation of the individual signals or findings, look up the returned `signal_ids` and finding identifiers with the Security Signals and Security Findings APIs.
func (a *EntityRiskScoresApi) GetEntityRiskContributors(ctx _context.Context, entityId string, o ...GetEntityRiskContributorsOptionalParameters) (EntityRiskContributorsResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue EntityRiskContributorsResponse
		optionalParams      GetEntityRiskContributorsOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, datadog.ReportError("only one argument of type GetEntityRiskContributorsOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	operationId := "v2.GetEntityRiskContributors"
	isOperationEnabled := a.Client.Cfg.IsUnstableOperationEnabled(operationId)
	if !isOperationEnabled {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: _fmt.Sprintf("Unstable operation '%s' is disabled", operationId)}
	}
	if isOperationEnabled && a.Client.Cfg.Debug {
		_log.Printf("WARNING: Using unstable operation '%s'", operationId)
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.EntityRiskScoresApi.GetEntityRiskContributors", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/security/siem/entity_risks/{entity_id}/contributors"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{entity_id}", _neturl.PathEscape(datadog.ParameterToString(entityId, "")))

	localVarHeaderParams := make(map[string]string)
	localVarHeaderParams["User-Agent"] = userAgent
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	if optionalParams.Limit != nil {
		localVarQueryParams.Add("limit", datadog.ParameterToString(*optionalParams.Limit, ""))
	}
	if optionalParams.Sort != nil {
		localVarQueryParams.Add("sort", datadog.ParameterToString(*optionalParams.Sort, ""))
	}
	if optionalParams.FilterType != nil {
		t := *optionalParams.FilterType
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[type]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[type]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterSeverity != nil {
		t := *optionalParams.FilterSeverity
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[severity]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[severity]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterLogSource != nil {
		t := *optionalParams.FilterLogSource
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[log_source]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[log_source]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterContributingOnly != nil {
		localVarQueryParams.Add("filter[contributing_only]", datadog.ParameterToString(*optionalParams.FilterContributingOnly, ""))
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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 401 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 429 {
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

// GetEntityRiskScore Get Entity Risk Score.
// Get the risk score for a specific entity by its ID. Returns security risk assessment including risk score, severity, detected signals, misconfigurations, and identity risks.
func (a *EntityRiskScoresApi) GetEntityRiskScore(ctx _context.Context, entityId string) (SecurityEntityRiskScoreResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue SecurityEntityRiskScoreResponse
	)

	operationId := "v2.GetEntityRiskScore"
	isOperationEnabled := a.Client.Cfg.IsUnstableOperationEnabled(operationId)
	if !isOperationEnabled {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: _fmt.Sprintf("Unstable operation '%s' is disabled", operationId)}
	}
	if isOperationEnabled && a.Client.Cfg.Debug {
		_log.Printf("WARNING: Using unstable operation '%s'", operationId)
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.EntityRiskScoresApi.GetEntityRiskScore", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/security-entities/risk-scores/{entity_id}"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{entity_id}", _neturl.PathEscape(datadog.ParameterToString(entityId, "")))

	localVarHeaderParams := make(map[string]string)
	localVarHeaderParams["User-Agent"] = userAgent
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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 401 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 429 {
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

// ListEntityRiskScoresOptionalParameters holds optional parameters for ListEntityRiskScores.
type ListEntityRiskScoresOptionalParameters struct {
	From        *int64
	To          *int64
	PageSize    *int64
	PageNumber  *int64
	PageQueryId *string
	FilterSort  *string
	FilterQuery *string
	EntityType  *[]string
}

// NewListEntityRiskScoresOptionalParameters creates an empty struct for parameters.
func NewListEntityRiskScoresOptionalParameters() *ListEntityRiskScoresOptionalParameters {
	this := ListEntityRiskScoresOptionalParameters{}
	return &this
}

// WithFrom sets the corresponding parameter name and returns the struct.
func (r *ListEntityRiskScoresOptionalParameters) WithFrom(from int64) *ListEntityRiskScoresOptionalParameters {
	r.From = &from
	return r
}

// WithTo sets the corresponding parameter name and returns the struct.
func (r *ListEntityRiskScoresOptionalParameters) WithTo(to int64) *ListEntityRiskScoresOptionalParameters {
	r.To = &to
	return r
}

// WithPageSize sets the corresponding parameter name and returns the struct.
func (r *ListEntityRiskScoresOptionalParameters) WithPageSize(pageSize int64) *ListEntityRiskScoresOptionalParameters {
	r.PageSize = &pageSize
	return r
}

// WithPageNumber sets the corresponding parameter name and returns the struct.
func (r *ListEntityRiskScoresOptionalParameters) WithPageNumber(pageNumber int64) *ListEntityRiskScoresOptionalParameters {
	r.PageNumber = &pageNumber
	return r
}

// WithPageQueryId sets the corresponding parameter name and returns the struct.
func (r *ListEntityRiskScoresOptionalParameters) WithPageQueryId(pageQueryId string) *ListEntityRiskScoresOptionalParameters {
	r.PageQueryId = &pageQueryId
	return r
}

// WithFilterSort sets the corresponding parameter name and returns the struct.
func (r *ListEntityRiskScoresOptionalParameters) WithFilterSort(filterSort string) *ListEntityRiskScoresOptionalParameters {
	r.FilterSort = &filterSort
	return r
}

// WithFilterQuery sets the corresponding parameter name and returns the struct.
func (r *ListEntityRiskScoresOptionalParameters) WithFilterQuery(filterQuery string) *ListEntityRiskScoresOptionalParameters {
	r.FilterQuery = &filterQuery
	return r
}

// WithEntityType sets the corresponding parameter name and returns the struct.
func (r *ListEntityRiskScoresOptionalParameters) WithEntityType(entityType []string) *ListEntityRiskScoresOptionalParameters {
	r.EntityType = &entityType
	return r
}

// ListEntityRiskScores List Entity Risk Scores.
// Get a list of entity risk scores for your organization. Entity risk scores provide security risk assessment for entities like cloud resources, identities, or services based on detected signals, misconfigurations, and identity risks.
func (a *EntityRiskScoresApi) ListEntityRiskScores(ctx _context.Context, o ...ListEntityRiskScoresOptionalParameters) (SecurityEntityRiskScoresResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue SecurityEntityRiskScoresResponse
		optionalParams      ListEntityRiskScoresOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, datadog.ReportError("only one argument of type ListEntityRiskScoresOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	operationId := "v2.ListEntityRiskScores"
	isOperationEnabled := a.Client.Cfg.IsUnstableOperationEnabled(operationId)
	if !isOperationEnabled {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: _fmt.Sprintf("Unstable operation '%s' is disabled", operationId)}
	}
	if isOperationEnabled && a.Client.Cfg.Debug {
		_log.Printf("WARNING: Using unstable operation '%s'", operationId)
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.EntityRiskScoresApi.ListEntityRiskScores", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/security-entities/risk-scores"

	localVarHeaderParams := make(map[string]string)
	localVarHeaderParams["User-Agent"] = userAgent
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	if optionalParams.From != nil {
		localVarQueryParams.Add("from", datadog.ParameterToString(*optionalParams.From, ""))
	}
	if optionalParams.To != nil {
		localVarQueryParams.Add("to", datadog.ParameterToString(*optionalParams.To, ""))
	}
	if optionalParams.PageSize != nil {
		localVarQueryParams.Add("page[size]", datadog.ParameterToString(*optionalParams.PageSize, ""))
	}
	if optionalParams.PageNumber != nil {
		localVarQueryParams.Add("page[number]", datadog.ParameterToString(*optionalParams.PageNumber, ""))
	}
	if optionalParams.PageQueryId != nil {
		localVarQueryParams.Add("page[queryId]", datadog.ParameterToString(*optionalParams.PageQueryId, ""))
	}
	if optionalParams.FilterSort != nil {
		localVarQueryParams.Add("filter[sort]", datadog.ParameterToString(*optionalParams.FilterSort, ""))
	}
	if optionalParams.FilterQuery != nil {
		localVarQueryParams.Add("filter[query]", datadog.ParameterToString(*optionalParams.FilterQuery, ""))
	}
	if optionalParams.EntityType != nil {
		t := *optionalParams.EntityType
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("entityType", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("entityType", datadog.ParameterToString(t, "multi"))
		}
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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 401 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 429 {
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

// NewEntityRiskScoresApi Returns NewEntityRiskScoresApi.
func NewEntityRiskScoresApi(client *datadog.APIClient) *EntityRiskScoresApi {
	return &EntityRiskScoresApi{
		Client: client,
	}
}
