// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	_context "context"
	_nethttp "net/http"
	_neturl "net/url"
	"reflect"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ActionPlatformApi service type
type ActionPlatformApi datadog.Service

// CreateActionPlatformSavedAction Create a saved action.
// Create a saved action. This API requires a registered application key with Actions API access
// enabled.
func (a *ActionPlatformApi) CreateActionPlatformSavedAction(ctx _context.Context, body ActionPlatformCreateSavedActionRequest) (ActionPlatformSavedActionResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPost
		localVarPostBody    interface{}
		localVarReturnValue ActionPlatformSavedActionResponse
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, "v2.ActionPlatformApi.CreateActionPlatformSavedAction")
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/saved_action"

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

// DeleteActionPlatformSavedAction Delete a saved action.
// Delete a saved action. This API requires a registered application key with Actions API access
// enabled.
func (a *ActionPlatformApi) DeleteActionPlatformSavedAction(ctx _context.Context, savedActionId string) (*_nethttp.Response, error) {
	var (
		localVarHTTPMethod = _nethttp.MethodDelete
		localVarPostBody   interface{}
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, "v2.ActionPlatformApi.DeleteActionPlatformSavedAction")
	if err != nil {
		return nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/saved_action/{saved_action_id}"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{saved_action_id}", _neturl.PathEscape(datadog.ParameterToString(savedActionId, "")))

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarHeaderParams["Accept"] = "*/*"

	if a.Client.Cfg.DelegatedTokenConfig != nil {
		err = datadog.UseDelegatedTokenAuth(ctx, &localVarHeaderParams, a.Client.Cfg.DelegatedTokenConfig)
		if err != nil {
			return nil, err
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
		return nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarHTTPResponse, err
	}

	localVarBody, err := datadog.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarHTTPResponse, err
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
				return localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarHTTPResponse, newErr
	}

	return localVarHTTPResponse, nil
}

// GetActionPlatformBundleOptionalParameters holds optional parameters for GetActionPlatformBundle.
type GetActionPlatformBundleOptionalParameters struct {
	Client *string
}

// NewGetActionPlatformBundleOptionalParameters creates an empty struct for parameters.
func NewGetActionPlatformBundleOptionalParameters() *GetActionPlatformBundleOptionalParameters {
	this := GetActionPlatformBundleOptionalParameters{}
	return &this
}

// WithClient sets the corresponding parameter name and returns the struct.
func (r *GetActionPlatformBundleOptionalParameters) WithClient(client string) *GetActionPlatformBundleOptionalParameters {
	r.Client = &client
	return r
}

// GetActionPlatformBundle Get an action bundle manifest.
// Get an action bundle manifest. This API requires a registered application key with Actions API
// access enabled. OAuth bearer tokens are not supported by this endpoint.
func (a *ActionPlatformApi) GetActionPlatformBundle(ctx _context.Context, bundleName string, o ...GetActionPlatformBundleOptionalParameters) (ActionPlatformCatalogBundleResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue ActionPlatformCatalogBundleResponse
		optionalParams      GetActionPlatformBundleOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, datadog.ReportError("only one argument of type GetActionPlatformBundleOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, "v2.ActionPlatformApi.GetActionPlatformBundle")
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/workflow_actions/{bundle_name}"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{bundle_name}", _neturl.PathEscape(datadog.ParameterToString(bundleName, "")))

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	if optionalParams.Client != nil {
		localVarQueryParams.Add("client", datadog.ParameterToString(*optionalParams.Client, ""))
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

// ListActionConnectionsOptionalParameters holds optional parameters for ListActionConnections.
type ListActionConnectionsOptionalParameters struct {
	PageSize            *int64
	PageNumber          *int64
	FilterIntegration   *[]string
	FilterSearch        *string
	FilterTags          *[]string
	FilterEnvironment   *string
	FilterConnectionIds *[]string
	FilterCreatorIds    *[]string
	Sort                *[]string
	Include             *string
}

// NewListActionConnectionsOptionalParameters creates an empty struct for parameters.
func NewListActionConnectionsOptionalParameters() *ListActionConnectionsOptionalParameters {
	this := ListActionConnectionsOptionalParameters{}
	return &this
}

// WithPageSize sets the corresponding parameter name and returns the struct.
func (r *ListActionConnectionsOptionalParameters) WithPageSize(pageSize int64) *ListActionConnectionsOptionalParameters {
	r.PageSize = &pageSize
	return r
}

// WithPageNumber sets the corresponding parameter name and returns the struct.
func (r *ListActionConnectionsOptionalParameters) WithPageNumber(pageNumber int64) *ListActionConnectionsOptionalParameters {
	r.PageNumber = &pageNumber
	return r
}

// WithFilterIntegration sets the corresponding parameter name and returns the struct.
func (r *ListActionConnectionsOptionalParameters) WithFilterIntegration(filterIntegration []string) *ListActionConnectionsOptionalParameters {
	r.FilterIntegration = &filterIntegration
	return r
}

// WithFilterSearch sets the corresponding parameter name and returns the struct.
func (r *ListActionConnectionsOptionalParameters) WithFilterSearch(filterSearch string) *ListActionConnectionsOptionalParameters {
	r.FilterSearch = &filterSearch
	return r
}

// WithFilterTags sets the corresponding parameter name and returns the struct.
func (r *ListActionConnectionsOptionalParameters) WithFilterTags(filterTags []string) *ListActionConnectionsOptionalParameters {
	r.FilterTags = &filterTags
	return r
}

// WithFilterEnvironment sets the corresponding parameter name and returns the struct.
func (r *ListActionConnectionsOptionalParameters) WithFilterEnvironment(filterEnvironment string) *ListActionConnectionsOptionalParameters {
	r.FilterEnvironment = &filterEnvironment
	return r
}

// WithFilterConnectionIds sets the corresponding parameter name and returns the struct.
func (r *ListActionConnectionsOptionalParameters) WithFilterConnectionIds(filterConnectionIds []string) *ListActionConnectionsOptionalParameters {
	r.FilterConnectionIds = &filterConnectionIds
	return r
}

// WithFilterCreatorIds sets the corresponding parameter name and returns the struct.
func (r *ListActionConnectionsOptionalParameters) WithFilterCreatorIds(filterCreatorIds []string) *ListActionConnectionsOptionalParameters {
	r.FilterCreatorIds = &filterCreatorIds
	return r
}

// WithSort sets the corresponding parameter name and returns the struct.
func (r *ListActionConnectionsOptionalParameters) WithSort(sort []string) *ListActionConnectionsOptionalParameters {
	r.Sort = &sort
	return r
}

// WithInclude sets the corresponding parameter name and returns the struct.
func (r *ListActionConnectionsOptionalParameters) WithInclude(include string) *ListActionConnectionsOptionalParameters {
	r.Include = &include
	return r
}

// ListActionConnections List action connections.
// List action connections. This API requires a registered application key with Actions API access
// enabled.
func (a *ActionPlatformApi) ListActionConnections(ctx _context.Context, o ...ListActionConnectionsOptionalParameters) (ActionPlatformConnectionsResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue ActionPlatformConnectionsResponse
		optionalParams      ListActionConnectionsOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, datadog.ReportError("only one argument of type ListActionConnectionsOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, "v2.ActionPlatformApi.ListActionConnections")
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/actions/connections"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	if optionalParams.PageSize != nil {
		localVarQueryParams.Add("page[size]", datadog.ParameterToString(*optionalParams.PageSize, ""))
	}
	if optionalParams.PageNumber != nil {
		localVarQueryParams.Add("page[number]", datadog.ParameterToString(*optionalParams.PageNumber, ""))
	}
	if optionalParams.FilterIntegration != nil {
		t := *optionalParams.FilterIntegration
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[integration]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[integration]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterSearch != nil {
		localVarQueryParams.Add("filter[search]", datadog.ParameterToString(*optionalParams.FilterSearch, ""))
	}
	if optionalParams.FilterTags != nil {
		t := *optionalParams.FilterTags
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[tags]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[tags]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterEnvironment != nil {
		localVarQueryParams.Add("filter[environment]", datadog.ParameterToString(*optionalParams.FilterEnvironment, ""))
	}
	if optionalParams.FilterConnectionIds != nil {
		t := *optionalParams.FilterConnectionIds
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[connection_ids]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[connection_ids]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterCreatorIds != nil {
		t := *optionalParams.FilterCreatorIds
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[creator_ids]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[creator_ids]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.Sort != nil {
		t := *optionalParams.Sort
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("sort", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("sort", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.Include != nil {
		localVarQueryParams.Add("include", datadog.ParameterToString(*optionalParams.Include, ""))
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

// ListActionConnectionsWithPagination provides a paginated version of ListActionConnections returning a channel with all items.
func (a *ActionPlatformApi) ListActionConnectionsWithPagination(ctx _context.Context, o ...ListActionConnectionsOptionalParameters) (<-chan datadog.PaginationResult[ActionPlatformConnection], func()) {
	ctx, cancel := _context.WithCancel(ctx)
	pageSize_ := int64(None)
	if len(o) == 0 {
		o = append(o, ListActionConnectionsOptionalParameters{})
	}
	if o[0].PageSize != nil {
		pageSize_ = *o[0].PageSize
	}
	o[0].PageSize = &pageSize_
	page_ := int64(0)
	o[0].PageNumber = &page_

	items := make(chan datadog.PaginationResult[ActionPlatformConnection], pageSize_)
	go func() {
		for {
			resp, _, err := a.ListActionConnections(ctx, o...)
			if err != nil {
				var returnItem ActionPlatformConnection
				items <- datadog.PaginationResult[ActionPlatformConnection]{Item: returnItem, Error: err}
				break
			}
			respData, ok := resp.GetDataOk()
			if !ok {
				break
			}
			results := *respData

			for _, item := range results {
				select {
				case items <- datadog.PaginationResult[ActionPlatformConnection]{Item: item, Error: nil}:
				case <-ctx.Done():
					close(items)
					return
				}
			}
			if len(results) < int(pageSize_) {
				break
			}
			pageOffset_ := *o[0].PageNumber + 1
			o[0].PageNumber = &pageOffset_
		}
		close(items)
	}()
	return items, cancel
}

// ListActionPlatformBundlesOptionalParameters holds optional parameters for ListActionPlatformBundles.
type ListActionPlatformBundlesOptionalParameters struct {
	Client             *string
	FilterIntegrations *string
	FilterEnvironments *string
}

// NewListActionPlatformBundlesOptionalParameters creates an empty struct for parameters.
func NewListActionPlatformBundlesOptionalParameters() *ListActionPlatformBundlesOptionalParameters {
	this := ListActionPlatformBundlesOptionalParameters{}
	return &this
}

// WithClient sets the corresponding parameter name and returns the struct.
func (r *ListActionPlatformBundlesOptionalParameters) WithClient(client string) *ListActionPlatformBundlesOptionalParameters {
	r.Client = &client
	return r
}

// WithFilterIntegrations sets the corresponding parameter name and returns the struct.
func (r *ListActionPlatformBundlesOptionalParameters) WithFilterIntegrations(filterIntegrations string) *ListActionPlatformBundlesOptionalParameters {
	r.FilterIntegrations = &filterIntegrations
	return r
}

// WithFilterEnvironments sets the corresponding parameter name and returns the struct.
func (r *ListActionPlatformBundlesOptionalParameters) WithFilterEnvironments(filterEnvironments string) *ListActionPlatformBundlesOptionalParameters {
	r.FilterEnvironments = &filterEnvironments
	return r
}

// ListActionPlatformBundles List action bundles.
// List action bundles. This API requires a registered application key with Actions API access
// enabled. OAuth bearer tokens are not supported by this endpoint.
func (a *ActionPlatformApi) ListActionPlatformBundles(ctx _context.Context, o ...ListActionPlatformBundlesOptionalParameters) (ActionPlatformCatalogResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue ActionPlatformCatalogResponse
		optionalParams      ListActionPlatformBundlesOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, datadog.ReportError("only one argument of type ListActionPlatformBundlesOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, "v2.ActionPlatformApi.ListActionPlatformBundles")
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/workflow_actions"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	if optionalParams.Client != nil {
		localVarQueryParams.Add("client", datadog.ParameterToString(*optionalParams.Client, ""))
	}
	if optionalParams.FilterIntegrations != nil {
		localVarQueryParams.Add("filter[integrations]", datadog.ParameterToString(*optionalParams.FilterIntegrations, ""))
	}
	if optionalParams.FilterEnvironments != nil {
		localVarQueryParams.Add("filter[environments]", datadog.ParameterToString(*optionalParams.FilterEnvironments, ""))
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

// ListActionPlatformSavedActionsOptionalParameters holds optional parameters for ListActionPlatformSavedActions.
type ListActionPlatformSavedActionsOptionalParameters struct {
	PageSize             *int64
	PageNumber           *int64
	FilterSearchTextLike *string
	Client               *string
}

// NewListActionPlatformSavedActionsOptionalParameters creates an empty struct for parameters.
func NewListActionPlatformSavedActionsOptionalParameters() *ListActionPlatformSavedActionsOptionalParameters {
	this := ListActionPlatformSavedActionsOptionalParameters{}
	return &this
}

// WithPageSize sets the corresponding parameter name and returns the struct.
func (r *ListActionPlatformSavedActionsOptionalParameters) WithPageSize(pageSize int64) *ListActionPlatformSavedActionsOptionalParameters {
	r.PageSize = &pageSize
	return r
}

// WithPageNumber sets the corresponding parameter name and returns the struct.
func (r *ListActionPlatformSavedActionsOptionalParameters) WithPageNumber(pageNumber int64) *ListActionPlatformSavedActionsOptionalParameters {
	r.PageNumber = &pageNumber
	return r
}

// WithFilterSearchTextLike sets the corresponding parameter name and returns the struct.
func (r *ListActionPlatformSavedActionsOptionalParameters) WithFilterSearchTextLike(filterSearchTextLike string) *ListActionPlatformSavedActionsOptionalParameters {
	r.FilterSearchTextLike = &filterSearchTextLike
	return r
}

// WithClient sets the corresponding parameter name and returns the struct.
func (r *ListActionPlatformSavedActionsOptionalParameters) WithClient(client string) *ListActionPlatformSavedActionsOptionalParameters {
	r.Client = &client
	return r
}

// ListActionPlatformSavedActions List saved actions.
// List saved actions. This API requires a registered application key with Actions API access enabled.
func (a *ActionPlatformApi) ListActionPlatformSavedActions(ctx _context.Context, o ...ListActionPlatformSavedActionsOptionalParameters) (ActionPlatformSavedActionsResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue ActionPlatformSavedActionsResponse
		optionalParams      ListActionPlatformSavedActionsOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, datadog.ReportError("only one argument of type ListActionPlatformSavedActionsOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, "v2.ActionPlatformApi.ListActionPlatformSavedActions")
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/saved_action"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	if optionalParams.PageSize != nil {
		localVarQueryParams.Add("page[size]", datadog.ParameterToString(*optionalParams.PageSize, ""))
	}
	if optionalParams.PageNumber != nil {
		localVarQueryParams.Add("page[number]", datadog.ParameterToString(*optionalParams.PageNumber, ""))
	}
	if optionalParams.FilterSearchTextLike != nil {
		localVarQueryParams.Add("filter[search_text_like]", datadog.ParameterToString(*optionalParams.FilterSearchTextLike, ""))
	}
	if optionalParams.Client != nil {
		localVarQueryParams.Add("client", datadog.ParameterToString(*optionalParams.Client, ""))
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

// ListActionPlatformSavedActionsWithPagination provides a paginated version of ListActionPlatformSavedActions returning a channel with all items.
func (a *ActionPlatformApi) ListActionPlatformSavedActionsWithPagination(ctx _context.Context, o ...ListActionPlatformSavedActionsOptionalParameters) (<-chan datadog.PaginationResult[ActionPlatformSavedAction], func()) {
	ctx, cancel := _context.WithCancel(ctx)
	pageSize_ := int64(None)
	if len(o) == 0 {
		o = append(o, ListActionPlatformSavedActionsOptionalParameters{})
	}
	if o[0].PageSize != nil {
		pageSize_ = *o[0].PageSize
	}
	o[0].PageSize = &pageSize_
	page_ := int64(0)
	o[0].PageNumber = &page_

	items := make(chan datadog.PaginationResult[ActionPlatformSavedAction], pageSize_)
	go func() {
		for {
			resp, _, err := a.ListActionPlatformSavedActions(ctx, o...)
			if err != nil {
				var returnItem ActionPlatformSavedAction
				items <- datadog.PaginationResult[ActionPlatformSavedAction]{Item: returnItem, Error: err}
				break
			}
			respData, ok := resp.GetDataOk()
			if !ok {
				break
			}
			results := *respData

			for _, item := range results {
				select {
				case items <- datadog.PaginationResult[ActionPlatformSavedAction]{Item: item, Error: nil}:
				case <-ctx.Done():
					close(items)
					return
				}
			}
			if len(results) < int(pageSize_) {
				break
			}
			pageOffset_ := *o[0].PageNumber + 1
			o[0].PageNumber = &pageOffset_
		}
		close(items)
	}()
	return items, cancel
}

// UpdateActionPlatformSavedAction Update a saved action.
// Update a saved action. This API requires a registered application key with Actions API access
// enabled.
func (a *ActionPlatformApi) UpdateActionPlatformSavedAction(ctx _context.Context, savedActionId string, body ActionPlatformUpdateSavedActionRequest) (ActionPlatformSavedActionResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPatch
		localVarPostBody    interface{}
		localVarReturnValue ActionPlatformSavedActionResponse
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, "v2.ActionPlatformApi.UpdateActionPlatformSavedAction")
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/saved_action/{saved_action_id}"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{saved_action_id}", _neturl.PathEscape(datadog.ParameterToString(savedActionId, "")))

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

// NewActionPlatformApi Returns NewActionPlatformApi.
func NewActionPlatformApi(client *datadog.APIClient) *ActionPlatformApi {
	return &ActionPlatformApi{
		Client: client,
	}
}
