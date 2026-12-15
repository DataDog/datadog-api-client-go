// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	_context "context"
	_nethttp "net/http"
	_neturl "net/url"
	"reflect"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
	"github.com/google/uuid"
)

// RUMApi service type
type RUMApi datadog.Service

// AggregateRUMEvents Aggregate RUM events.
// Aggregate RUM events into buckets of computed metrics and timeseries. Use this endpoint for counts, percentiles, top-N breakdowns, and timeseries. To read individual events, use `SearchRUMEvents` or `ListRUMEvents`.
//
// `filter` selects the events with the [RUM search syntax][1] and a time range (`from` and `to` accept date math such as `now-15m`, ISO 8601 dates, and timestamps in milliseconds). Each `compute` rule produces one value (`type: total`) or one list of time points (`type: timeseries`) per bucket, keyed `c0`, `c1`, and so on, in the response. Each `group_by` rule splits the events into buckets by a facet, returned in `by`. Use `histogram` on a numeric facet to bucket it by ranges.
//
// [1]: https://docs.datadoghq.com/real_user_monitoring/explorer/search_syntax/
func (a *RUMApi) AggregateRUMEvents(ctx _context.Context, body RUMAggregateRequest) (RUMAnalyticsAggregateResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPost
		localVarPostBody    interface{}
		localVarReturnValue RUMAnalyticsAggregateResponse
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.RUMApi.AggregateRUMEvents", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/rum/analytics/aggregate"

	localVarHeaderParams := make(map[string]string)
	localVarHeaderParams["User-Agent"] = userAgent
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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
			return localVarReturnValue, localVarHTTPResponse, newErr
		}
		if localVarHTTPResponse.StatusCode == 429 {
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

// AggregateRUMTimeseries Aggregate RUM session timeseries.
// Compute min, max, avg, and sum over samples for the requested RUM Performance Timeseries signal from one
// RUM application and session within an inclusive time window.
//
// The count is the number of included timestamps. Empty columns have null aggregation values. Invalid stored
// events and batches with incompatible value columns are skipped. If no valid events match, the result is
// empty. Duplicate timestamps are retained. Permission checks may return legacy string errors in the `errors`
// array.
func (a *RUMApi) AggregateRUMTimeseries(ctx _context.Context, sessionId uuid.UUID, applicationId uuid.UUID, timeseriesName RUMTimeseriesName, from int64, to int64, aggregations []RUMTimeseriesAggregation) (RUMTimeseriesAggregateResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue RUMTimeseriesAggregateResponse
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.RUMApi.AggregateRUMTimeseries", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/rum/query/timeseries/aggregate"

	localVarHeaderParams := make(map[string]string)
	localVarHeaderParams["User-Agent"] = userAgent
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	if len(aggregations) < 1 {
		return localVarReturnValue, nil, datadog.ReportError("aggregations must have at least 1 elements")
	}
	localVarQueryParams.Add("session_id", datadog.ParameterToString(sessionId, ""))
	localVarQueryParams.Add("application_id", datadog.ParameterToString(applicationId, ""))
	localVarQueryParams.Add("timeseries_name", datadog.ParameterToString(timeseriesName, ""))
	localVarQueryParams.Add("from", datadog.ParameterToString(from, ""))
	localVarQueryParams.Add("to", datadog.ParameterToString(to, ""))
	localVarQueryParams.Add("aggregations", datadog.ParameterToString(aggregations, "csv"))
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

// CreateRUMApplication Create a new RUM application.
// Create a RUM application in your organization.
// The application ID is generated by Datadog and returned in `data.attributes.application_id`. A client token is created with the application and returned in `data.attributes.client_token`. Use both to initialize the RUM SDK.
// The application is created with the default retention filters unless `create_default_retention_filters` is `false`.
func (a *RUMApi) CreateRUMApplication(ctx _context.Context, body RUMApplicationCreateRequest) (RUMApplicationResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPost
		localVarPostBody    interface{}
		localVarReturnValue RUMApplicationResponse
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.RUMApi.CreateRUMApplication", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/rum/applications"

	localVarHeaderParams := make(map[string]string)
	localVarHeaderParams["User-Agent"] = userAgent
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

// DeleteRUMApplication Delete a RUM application.
// Delete an existing RUM application in your organization.
// The application is disabled and its client token is revoked, so the RUM SDK stops sending events for it. The application cannot be re-enabled through the API, and its application ID cannot be reused.
// Deleting an application with Product Analytics enabled requires the `product_analytics_apps_write` permission.
func (a *RUMApi) DeleteRUMApplication(ctx _context.Context, id uuid.UUID) (*_nethttp.Response, error) {
	var (
		localVarHTTPMethod = _nethttp.MethodDelete
		localVarPostBody   interface{}
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.RUMApi.DeleteRUMApplication", operationServers)
	if err != nil {
		return nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/rum/applications/{id}"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{id}", _neturl.PathEscape(datadog.ParameterToString(id, "")))

	localVarHeaderParams := make(map[string]string)
	localVarHeaderParams["User-Agent"] = userAgent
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

// DeleteSourcemapsOptionalParameters holds optional parameters for DeleteSourcemaps.
type DeleteSourcemapsOptionalParameters struct {
	SymbolType          *SourcemapSymbolType
	FilterService       *[]string
	FilterVersion       *[]string
	FilterVariant       *[]string
	FilterId            *[]string
	FilterBuildId       *[]string
	FilterUuid          *[]string
	FilterPlatform      *[]string
	FilterBuildNumber   *[]string
	FilterBundleName    *[]string
	FilterArch          *[]string
	FilterSymbolSource  *[]string
	FilterOrigin        *[]string
	FilterOriginVersion *[]string
	FilterFilename      *string
	FilterDebugId       *string
	FilterGnuBuildId    *string
	FilterGoBuildId     *string
	FilterFileHash      *string
}

// NewDeleteSourcemapsOptionalParameters creates an empty struct for parameters.
func NewDeleteSourcemapsOptionalParameters() *DeleteSourcemapsOptionalParameters {
	this := DeleteSourcemapsOptionalParameters{}
	return &this
}

// WithSymbolType sets the corresponding parameter name and returns the struct.
func (r *DeleteSourcemapsOptionalParameters) WithSymbolType(symbolType SourcemapSymbolType) *DeleteSourcemapsOptionalParameters {
	r.SymbolType = &symbolType
	return r
}

// WithFilterService sets the corresponding parameter name and returns the struct.
func (r *DeleteSourcemapsOptionalParameters) WithFilterService(filterService []string) *DeleteSourcemapsOptionalParameters {
	r.FilterService = &filterService
	return r
}

// WithFilterVersion sets the corresponding parameter name and returns the struct.
func (r *DeleteSourcemapsOptionalParameters) WithFilterVersion(filterVersion []string) *DeleteSourcemapsOptionalParameters {
	r.FilterVersion = &filterVersion
	return r
}

// WithFilterVariant sets the corresponding parameter name and returns the struct.
func (r *DeleteSourcemapsOptionalParameters) WithFilterVariant(filterVariant []string) *DeleteSourcemapsOptionalParameters {
	r.FilterVariant = &filterVariant
	return r
}

// WithFilterId sets the corresponding parameter name and returns the struct.
func (r *DeleteSourcemapsOptionalParameters) WithFilterId(filterId []string) *DeleteSourcemapsOptionalParameters {
	r.FilterId = &filterId
	return r
}

// WithFilterBuildId sets the corresponding parameter name and returns the struct.
func (r *DeleteSourcemapsOptionalParameters) WithFilterBuildId(filterBuildId []string) *DeleteSourcemapsOptionalParameters {
	r.FilterBuildId = &filterBuildId
	return r
}

// WithFilterUuid sets the corresponding parameter name and returns the struct.
func (r *DeleteSourcemapsOptionalParameters) WithFilterUuid(filterUuid []string) *DeleteSourcemapsOptionalParameters {
	r.FilterUuid = &filterUuid
	return r
}

// WithFilterPlatform sets the corresponding parameter name and returns the struct.
func (r *DeleteSourcemapsOptionalParameters) WithFilterPlatform(filterPlatform []string) *DeleteSourcemapsOptionalParameters {
	r.FilterPlatform = &filterPlatform
	return r
}

// WithFilterBuildNumber sets the corresponding parameter name and returns the struct.
func (r *DeleteSourcemapsOptionalParameters) WithFilterBuildNumber(filterBuildNumber []string) *DeleteSourcemapsOptionalParameters {
	r.FilterBuildNumber = &filterBuildNumber
	return r
}

// WithFilterBundleName sets the corresponding parameter name and returns the struct.
func (r *DeleteSourcemapsOptionalParameters) WithFilterBundleName(filterBundleName []string) *DeleteSourcemapsOptionalParameters {
	r.FilterBundleName = &filterBundleName
	return r
}

// WithFilterArch sets the corresponding parameter name and returns the struct.
func (r *DeleteSourcemapsOptionalParameters) WithFilterArch(filterArch []string) *DeleteSourcemapsOptionalParameters {
	r.FilterArch = &filterArch
	return r
}

// WithFilterSymbolSource sets the corresponding parameter name and returns the struct.
func (r *DeleteSourcemapsOptionalParameters) WithFilterSymbolSource(filterSymbolSource []string) *DeleteSourcemapsOptionalParameters {
	r.FilterSymbolSource = &filterSymbolSource
	return r
}

// WithFilterOrigin sets the corresponding parameter name and returns the struct.
func (r *DeleteSourcemapsOptionalParameters) WithFilterOrigin(filterOrigin []string) *DeleteSourcemapsOptionalParameters {
	r.FilterOrigin = &filterOrigin
	return r
}

// WithFilterOriginVersion sets the corresponding parameter name and returns the struct.
func (r *DeleteSourcemapsOptionalParameters) WithFilterOriginVersion(filterOriginVersion []string) *DeleteSourcemapsOptionalParameters {
	r.FilterOriginVersion = &filterOriginVersion
	return r
}

// WithFilterFilename sets the corresponding parameter name and returns the struct.
func (r *DeleteSourcemapsOptionalParameters) WithFilterFilename(filterFilename string) *DeleteSourcemapsOptionalParameters {
	r.FilterFilename = &filterFilename
	return r
}

// WithFilterDebugId sets the corresponding parameter name and returns the struct.
func (r *DeleteSourcemapsOptionalParameters) WithFilterDebugId(filterDebugId string) *DeleteSourcemapsOptionalParameters {
	r.FilterDebugId = &filterDebugId
	return r
}

// WithFilterGnuBuildId sets the corresponding parameter name and returns the struct.
func (r *DeleteSourcemapsOptionalParameters) WithFilterGnuBuildId(filterGnuBuildId string) *DeleteSourcemapsOptionalParameters {
	r.FilterGnuBuildId = &filterGnuBuildId
	return r
}

// WithFilterGoBuildId sets the corresponding parameter name and returns the struct.
func (r *DeleteSourcemapsOptionalParameters) WithFilterGoBuildId(filterGoBuildId string) *DeleteSourcemapsOptionalParameters {
	r.FilterGoBuildId = &filterGoBuildId
	return r
}

// WithFilterFileHash sets the corresponding parameter name and returns the struct.
func (r *DeleteSourcemapsOptionalParameters) WithFilterFileHash(filterFileHash string) *DeleteSourcemapsOptionalParameters {
	r.FilterFileHash = &filterFileHash
	return r
}

// DeleteSourcemaps Delete source maps.
// Deletes source maps matching the specified filter criteria. Supports
// dry-run mode to preview which source maps would be deleted without
// performing the actual deletion.
func (a *RUMApi) DeleteSourcemaps(ctx _context.Context, mapkind SourcemapMapKind, dryRun bool, o ...DeleteSourcemapsOptionalParameters) (SourcemapsResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodDelete
		localVarPostBody    interface{}
		localVarReturnValue SourcemapsResponse
		optionalParams      DeleteSourcemapsOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, datadog.ReportError("only one argument of type DeleteSourcemapsOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.RUMApi.DeleteSourcemaps", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/sourcemaps"

	localVarHeaderParams := make(map[string]string)
	localVarHeaderParams["User-Agent"] = userAgent
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarQueryParams.Add("mapkind", datadog.ParameterToString(mapkind, ""))
	localVarQueryParams.Add("dry_run", datadog.ParameterToString(dryRun, ""))
	if optionalParams.SymbolType != nil {
		localVarQueryParams.Add("symbol_type", datadog.ParameterToString(*optionalParams.SymbolType, ""))
	}
	if optionalParams.FilterService != nil {
		t := *optionalParams.FilterService
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[service]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[service]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterVersion != nil {
		t := *optionalParams.FilterVersion
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[version]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[version]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterVariant != nil {
		t := *optionalParams.FilterVariant
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[variant]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[variant]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterId != nil {
		t := *optionalParams.FilterId
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[id]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[id]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterBuildId != nil {
		t := *optionalParams.FilterBuildId
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[build_id]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[build_id]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterUuid != nil {
		t := *optionalParams.FilterUuid
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[uuid]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[uuid]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterPlatform != nil {
		t := *optionalParams.FilterPlatform
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[platform]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[platform]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterBuildNumber != nil {
		t := *optionalParams.FilterBuildNumber
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[build_number]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[build_number]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterBundleName != nil {
		t := *optionalParams.FilterBundleName
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[bundle_name]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[bundle_name]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterArch != nil {
		t := *optionalParams.FilterArch
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[arch]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[arch]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterSymbolSource != nil {
		t := *optionalParams.FilterSymbolSource
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[symbol_source]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[symbol_source]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterOrigin != nil {
		t := *optionalParams.FilterOrigin
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[origin]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[origin]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterOriginVersion != nil {
		t := *optionalParams.FilterOriginVersion
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[origin_version]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[origin_version]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterFilename != nil {
		localVarQueryParams.Add("filter[filename]", datadog.ParameterToString(*optionalParams.FilterFilename, ""))
	}
	if optionalParams.FilterDebugId != nil {
		localVarQueryParams.Add("filter[debug_id]", datadog.ParameterToString(*optionalParams.FilterDebugId, ""))
	}
	if optionalParams.FilterGnuBuildId != nil {
		localVarQueryParams.Add("filter[gnu_build_id]", datadog.ParameterToString(*optionalParams.FilterGnuBuildId, ""))
	}
	if optionalParams.FilterGoBuildId != nil {
		localVarQueryParams.Add("filter[go_build_id]", datadog.ParameterToString(*optionalParams.FilterGoBuildId, ""))
	}
	if optionalParams.FilterFileHash != nil {
		localVarQueryParams.Add("filter[file_hash]", datadog.ParameterToString(*optionalParams.FilterFileHash, ""))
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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 429 || localVarHTTPResponse.StatusCode == 500 {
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

// GetRUMApplication Get a RUM application.
// Get the RUM application with the given ID in your organization.
// Unlike `GetRUMApplications`, the response includes the `client_token` used to initialize the RUM SDK.
func (a *RUMApi) GetRUMApplication(ctx _context.Context, id uuid.UUID) (RUMApplicationResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue RUMApplicationResponse
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.RUMApi.GetRUMApplication", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/rum/applications/{id}"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{id}", _neturl.PathEscape(datadog.ParameterToString(id, "")))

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

// GetRUMApplicationsOptionalParameters holds optional parameters for GetRUMApplications.
type GetRUMApplicationsOptionalParameters struct {
	FilterRumEnabled                     *bool
	FilterProductAnalyticsEnabled        *bool
	FilterErrorFocusedModeEnabled        *bool
	FilterRemoteConfigEnabled            *bool
	FilterRumEventProcessingState        *RUMEventProcessingState
	FilterProductAnalyticsRetentionState *RUMProductAnalyticsRetentionState
}

// NewGetRUMApplicationsOptionalParameters creates an empty struct for parameters.
func NewGetRUMApplicationsOptionalParameters() *GetRUMApplicationsOptionalParameters {
	this := GetRUMApplicationsOptionalParameters{}
	return &this
}

// WithFilterRumEnabled sets the corresponding parameter name and returns the struct.
func (r *GetRUMApplicationsOptionalParameters) WithFilterRumEnabled(filterRumEnabled bool) *GetRUMApplicationsOptionalParameters {
	r.FilterRumEnabled = &filterRumEnabled
	return r
}

// WithFilterProductAnalyticsEnabled sets the corresponding parameter name and returns the struct.
func (r *GetRUMApplicationsOptionalParameters) WithFilterProductAnalyticsEnabled(filterProductAnalyticsEnabled bool) *GetRUMApplicationsOptionalParameters {
	r.FilterProductAnalyticsEnabled = &filterProductAnalyticsEnabled
	return r
}

// WithFilterErrorFocusedModeEnabled sets the corresponding parameter name and returns the struct.
func (r *GetRUMApplicationsOptionalParameters) WithFilterErrorFocusedModeEnabled(filterErrorFocusedModeEnabled bool) *GetRUMApplicationsOptionalParameters {
	r.FilterErrorFocusedModeEnabled = &filterErrorFocusedModeEnabled
	return r
}

// WithFilterRemoteConfigEnabled sets the corresponding parameter name and returns the struct.
func (r *GetRUMApplicationsOptionalParameters) WithFilterRemoteConfigEnabled(filterRemoteConfigEnabled bool) *GetRUMApplicationsOptionalParameters {
	r.FilterRemoteConfigEnabled = &filterRemoteConfigEnabled
	return r
}

// WithFilterRumEventProcessingState sets the corresponding parameter name and returns the struct.
func (r *GetRUMApplicationsOptionalParameters) WithFilterRumEventProcessingState(filterRumEventProcessingState RUMEventProcessingState) *GetRUMApplicationsOptionalParameters {
	r.FilterRumEventProcessingState = &filterRumEventProcessingState
	return r
}

// WithFilterProductAnalyticsRetentionState sets the corresponding parameter name and returns the struct.
func (r *GetRUMApplicationsOptionalParameters) WithFilterProductAnalyticsRetentionState(filterProductAnalyticsRetentionState RUMProductAnalyticsRetentionState) *GetRUMApplicationsOptionalParameters {
	r.FilterProductAnalyticsRetentionState = &filterProductAnalyticsRetentionState
	return r
}

// GetRUMApplications List all the RUM applications.
// List the enabled RUM applications of your organization. Applications deleted with `DeleteRUMApplication` are not returned.
// The response is not paginated and does not include the `client_token`. Use `GetRUMApplication` to retrieve it.
// Use the `application_id` of an item as the `id` path parameter of the other application operations, and as `@application.id` in RUM event queries.
func (a *RUMApi) GetRUMApplications(ctx _context.Context, o ...GetRUMApplicationsOptionalParameters) (RUMApplicationsResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue RUMApplicationsResponse
		optionalParams      GetRUMApplicationsOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, datadog.ReportError("only one argument of type GetRUMApplicationsOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.RUMApi.GetRUMApplications", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/rum/applications"

	localVarHeaderParams := make(map[string]string)
	localVarHeaderParams["User-Agent"] = userAgent
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	if optionalParams.FilterRumEnabled != nil {
		localVarQueryParams.Add("filter[rum_enabled]", datadog.ParameterToString(*optionalParams.FilterRumEnabled, ""))
	}
	if optionalParams.FilterProductAnalyticsEnabled != nil {
		localVarQueryParams.Add("filter[product_analytics_enabled]", datadog.ParameterToString(*optionalParams.FilterProductAnalyticsEnabled, ""))
	}
	if optionalParams.FilterErrorFocusedModeEnabled != nil {
		localVarQueryParams.Add("filter[error_focused_mode_enabled]", datadog.ParameterToString(*optionalParams.FilterErrorFocusedModeEnabled, ""))
	}
	if optionalParams.FilterRemoteConfigEnabled != nil {
		localVarQueryParams.Add("filter[remote_config_enabled]", datadog.ParameterToString(*optionalParams.FilterRemoteConfigEnabled, ""))
	}
	if optionalParams.FilterRumEventProcessingState != nil {
		localVarQueryParams.Add("filter[rum_event_processing_state]", datadog.ParameterToString(*optionalParams.FilterRumEventProcessingState, ""))
	}
	if optionalParams.FilterProductAnalyticsRetentionState != nil {
		localVarQueryParams.Add("filter[product_analytics_retention_state]", datadog.ParameterToString(*optionalParams.FilterProductAnalyticsRetentionState, ""))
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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 429 {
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

// GetRUMGeoIPProcessing Get GeoIP processing configuration.
// Get the GeoIP processing configuration of a RUM application, which controls whether the client IP and the geolocation attributes derived from it are removed from collected events.
func (a *RUMApi) GetRUMGeoIPProcessing(ctx _context.Context, appId uuid.UUID) (RUMGeoIPProcessingResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue RUMGeoIPProcessingResponse
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.RUMApi.GetRUMGeoIPProcessing", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/rum/applications/{app_id}/geoip_processing"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{app_id}", _neturl.PathEscape(datadog.ParameterToString(appId, "")))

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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 429 {
			var v JSONAPIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
			return localVarReturnValue, localVarHTTPResponse, newErr
		}
		if localVarHTTPResponse.StatusCode == 403 {
			var v APIErrorResponse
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

// GetServiceRepositoryInfo Get service repository information.
// Returns the repository URL and commit SHA associated with a debug ID or a given service and version.
// Provide either `debug_id`, or both `service` and `version`. When `debug_id` is set, it takes precedence.
func (a *RUMApi) GetServiceRepositoryInfo(ctx _context.Context, body ServiceRepositoryInfoRequest) (ServiceRepositoryInfoResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPost
		localVarPostBody    interface{}
		localVarReturnValue ServiceRepositoryInfoResponse
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.RUMApi.GetServiceRepositoryInfo", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/sourcemaps/service_repository_info"

	localVarHeaderParams := make(map[string]string)
	localVarHeaderParams["User-Agent"] = userAgent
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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 401 || localVarHTTPResponse.StatusCode == 429 || localVarHTTPResponse.StatusCode == 500 {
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

// GetSourcemapsOptionalParameters holds optional parameters for GetSourcemaps.
type GetSourcemapsOptionalParameters struct {
	DebugId  *uuid.UUID
	Filename *string
	Service  *string
	Version  *string
}

// NewGetSourcemapsOptionalParameters creates an empty struct for parameters.
func NewGetSourcemapsOptionalParameters() *GetSourcemapsOptionalParameters {
	this := GetSourcemapsOptionalParameters{}
	return &this
}

// WithDebugId sets the corresponding parameter name and returns the struct.
func (r *GetSourcemapsOptionalParameters) WithDebugId(debugId uuid.UUID) *GetSourcemapsOptionalParameters {
	r.DebugId = &debugId
	return r
}

// WithFilename sets the corresponding parameter name and returns the struct.
func (r *GetSourcemapsOptionalParameters) WithFilename(filename string) *GetSourcemapsOptionalParameters {
	r.Filename = &filename
	return r
}

// WithService sets the corresponding parameter name and returns the struct.
func (r *GetSourcemapsOptionalParameters) WithService(service string) *GetSourcemapsOptionalParameters {
	r.Service = &service
	return r
}

// WithVersion sets the corresponding parameter name and returns the struct.
func (r *GetSourcemapsOptionalParameters) WithVersion(version string) *GetSourcemapsOptionalParameters {
	r.Version = &version
	return r
}

// GetSourcemaps Get a JavaScript source map.
// Retrieves the content of a specific JavaScript source map file. Provide either
// `debug_id` with a UUID, or all three of `filename`, `service`, and `version`.
// When `debug_id` is provided, filename, service, and version are not required
// and are ignored.
//
// **Examples:** the following commands use the US1 API host. Replace the host
// with the API host for your site, and the filename, service, version, and
// debug ID with values from your organization. Use `--get` so curl sends the
// parameters in the query string.
//
// **1. Retrieve a source map by debug ID**
//
// Provide `debug_id` with a UUID. No filename, service, or version is required.
//
// ```bash
//
//	curl -sS --get "https://api.datadoghq.com/api/v2/sourcemaps" \
//	  -H "Accept: application/json" \
//	  -H "Authorization: Bearer ${DD_BEARER_TOKEN}" \
//	  --data-urlencode "debug_id=00000000-0000-4000-8000-000000000001"
//
// ```
//
// **2. Retrieve a source map by service and version**
//
// Provide `filename` together with `service` and `version`.
//
// ```bash
//
//	curl -sS --get "https://api.datadoghq.com/api/v2/sourcemaps" \
//	  -H "Accept: application/json" \
//	  -H "Authorization: Bearer ${DD_BEARER_TOKEN}" \
//	  --data-urlencode "filename=js/bundle.min.js.map" \
//	  --data-urlencode "service=my-web-service" \
//	  --data-urlencode "version=1.0.0"
//
// ```
func (a *RUMApi) GetSourcemaps(ctx _context.Context, o ...GetSourcemapsOptionalParameters) (SourcemapFileResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue SourcemapFileResponse
		optionalParams      GetSourcemapsOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, datadog.ReportError("only one argument of type GetSourcemapsOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.RUMApi.GetSourcemaps", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/sourcemaps"

	localVarHeaderParams := make(map[string]string)
	localVarHeaderParams["User-Agent"] = userAgent
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	if optionalParams.DebugId != nil {
		localVarQueryParams.Add("debug_id", datadog.ParameterToString(*optionalParams.DebugId, ""))
	}
	if optionalParams.Filename != nil {
		localVarQueryParams.Add("filename", datadog.ParameterToString(*optionalParams.Filename, ""))
	}
	if optionalParams.Service != nil {
		localVarQueryParams.Add("service", datadog.ParameterToString(*optionalParams.Service, ""))
	}
	if optionalParams.Version != nil {
		localVarQueryParams.Add("version", datadog.ParameterToString(*optionalParams.Version, ""))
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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 429 || localVarHTTPResponse.StatusCode == 500 {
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

// ListRUMEventsOptionalParameters holds optional parameters for ListRUMEvents.
type ListRUMEventsOptionalParameters struct {
	FilterQuery *string
	FilterFrom  *string
	FilterTo    *string
	Sort        *RUMSort
	PageCursor  *string
	PageLimit   *int32
}

// NewListRUMEventsOptionalParameters creates an empty struct for parameters.
func NewListRUMEventsOptionalParameters() *ListRUMEventsOptionalParameters {
	this := ListRUMEventsOptionalParameters{}
	return &this
}

// WithFilterQuery sets the corresponding parameter name and returns the struct.
func (r *ListRUMEventsOptionalParameters) WithFilterQuery(filterQuery string) *ListRUMEventsOptionalParameters {
	r.FilterQuery = &filterQuery
	return r
}

// WithFilterFrom sets the corresponding parameter name and returns the struct.
func (r *ListRUMEventsOptionalParameters) WithFilterFrom(filterFrom string) *ListRUMEventsOptionalParameters {
	r.FilterFrom = &filterFrom
	return r
}

// WithFilterTo sets the corresponding parameter name and returns the struct.
func (r *ListRUMEventsOptionalParameters) WithFilterTo(filterTo string) *ListRUMEventsOptionalParameters {
	r.FilterTo = &filterTo
	return r
}

// WithSort sets the corresponding parameter name and returns the struct.
func (r *ListRUMEventsOptionalParameters) WithSort(sort RUMSort) *ListRUMEventsOptionalParameters {
	r.Sort = &sort
	return r
}

// WithPageCursor sets the corresponding parameter name and returns the struct.
func (r *ListRUMEventsOptionalParameters) WithPageCursor(pageCursor string) *ListRUMEventsOptionalParameters {
	r.PageCursor = &pageCursor
	return r
}

// WithPageLimit sets the corresponding parameter name and returns the struct.
func (r *ListRUMEventsOptionalParameters) WithPageLimit(pageLimit int32) *ListRUMEventsOptionalParameters {
	r.PageLimit = &pageLimit
	return r
}

// ListRUMEvents Get a list of RUM events.
// Returns the RUM events that match a RUM search query within a time range. Use this endpoint to see your latest RUM events with a simple query. For long filters, use `SearchRUMEvents`. To compute counts, percentiles, or timeseries, use `AggregateRUMEvents`.
//
// The query follows the [RUM search syntax][2]. Without `filter[from]` and `filter[to]`, the endpoint searches the last 15 minutes.
//
// [Results are paginated][1]: `page[limit]` is at most 1000 (default 10). When more results are available, the response contains `meta.page.after` and `links.next`. Request `links.next`, or send `meta.page.after` as `page[cursor]` with the same other parameters, and repeat until they are absent.
//
// [1]: https://docs.datadoghq.com/logs/guide/collect-multiple-logs-with-pagination
// [2]: https://docs.datadoghq.com/real_user_monitoring/explorer/search_syntax/
func (a *RUMApi) ListRUMEvents(ctx _context.Context, o ...ListRUMEventsOptionalParameters) (RUMEventsResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue RUMEventsResponse
		optionalParams      ListRUMEventsOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, datadog.ReportError("only one argument of type ListRUMEventsOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.RUMApi.ListRUMEvents", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/rum/events"

	localVarHeaderParams := make(map[string]string)
	localVarHeaderParams["User-Agent"] = userAgent
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	if optionalParams.FilterQuery != nil {
		localVarQueryParams.Add("filter[query]", datadog.ParameterToString(*optionalParams.FilterQuery, ""))
	}
	if optionalParams.FilterFrom != nil {
		localVarQueryParams.Add("filter[from]", datadog.ParameterToString(*optionalParams.FilterFrom, ""))
	}
	if optionalParams.FilterTo != nil {
		localVarQueryParams.Add("filter[to]", datadog.ParameterToString(*optionalParams.FilterTo, ""))
	}
	if optionalParams.Sort != nil {
		localVarQueryParams.Add("sort", datadog.ParameterToString(*optionalParams.Sort, ""))
	}
	if optionalParams.PageCursor != nil {
		localVarQueryParams.Add("page[cursor]", datadog.ParameterToString(*optionalParams.PageCursor, ""))
	}
	if optionalParams.PageLimit != nil {
		localVarQueryParams.Add("page[limit]", datadog.ParameterToString(*optionalParams.PageLimit, ""))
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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
			return localVarReturnValue, localVarHTTPResponse, newErr
		}
		if localVarHTTPResponse.StatusCode == 429 {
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

// ListRUMEventsWithPagination provides a paginated version of ListRUMEvents returning a channel with all items.
func (a *RUMApi) ListRUMEventsWithPagination(ctx _context.Context, o ...ListRUMEventsOptionalParameters) (<-chan datadog.PaginationResult[RUMEvent], func()) {
	ctx, cancel := _context.WithCancel(ctx)
	pageSize_ := int32(10)
	if len(o) == 0 {
		o = append(o, ListRUMEventsOptionalParameters{})
	}
	if o[0].PageLimit != nil {
		pageSize_ = *o[0].PageLimit
	}
	o[0].PageLimit = &pageSize_

	items := make(chan datadog.PaginationResult[RUMEvent], pageSize_)
	go func() {
		for {
			resp, _, err := a.ListRUMEvents(ctx, o...)
			if err != nil {
				var returnItem RUMEvent
				items <- datadog.PaginationResult[RUMEvent]{Item: returnItem, Error: err}
				break
			}
			respData, ok := resp.GetDataOk()
			if !ok {
				break
			}
			results := *respData

			for _, item := range results {
				select {
				case items <- datadog.PaginationResult[RUMEvent]{Item: item, Error: nil}:
				case <-ctx.Done():
					close(items)
					return
				}
			}
			if len(results) == 0 {
				break
			}
			cursorMeta, ok := resp.GetMetaOk()
			if !ok {
				break
			}
			cursorMetaPage, ok := cursorMeta.GetPageOk()
			if !ok {
				break
			}
			cursorMetaPageAfter, ok := cursorMetaPage.GetAfterOk()
			if !ok {
				break
			}

			o[0].PageCursor = cursorMetaPageAfter
		}
		close(items)
	}()
	return items, cancel
}

// ListSourcemapsOptionalParameters holds optional parameters for ListSourcemaps.
type ListSourcemapsOptionalParameters struct {
	SearchBy            *SourcemapSearchBy
	Mapkind             *SourcemapMapKind
	SymbolType          *SourcemapSymbolType
	PageAfter           *string
	PageSize            *int64
	PageNumber          *int64
	FilterService       *[]string
	FilterVersion       *[]string
	FilterVariant       *[]string
	FilterId            *[]string
	FilterBuildId       *[]string
	FilterUuid          *[]string
	FilterPlatform      *[]string
	FilterBuildNumber   *[]string
	FilterBundleName    *[]string
	FilterArch          *[]string
	FilterSymbolSource  *[]string
	FilterOrigin        *[]string
	FilterOriginVersion *[]string
	FilterFilename      *string
	FilterDebugId       *uuid.UUID
	FilterGnuBuildId    *string
	FilterGoBuildId     *string
	FilterFileHash      *string
}

// NewListSourcemapsOptionalParameters creates an empty struct for parameters.
func NewListSourcemapsOptionalParameters() *ListSourcemapsOptionalParameters {
	this := ListSourcemapsOptionalParameters{}
	return &this
}

// WithSearchBy sets the corresponding parameter name and returns the struct.
func (r *ListSourcemapsOptionalParameters) WithSearchBy(searchBy SourcemapSearchBy) *ListSourcemapsOptionalParameters {
	r.SearchBy = &searchBy
	return r
}

// WithMapkind sets the corresponding parameter name and returns the struct.
func (r *ListSourcemapsOptionalParameters) WithMapkind(mapkind SourcemapMapKind) *ListSourcemapsOptionalParameters {
	r.Mapkind = &mapkind
	return r
}

// WithSymbolType sets the corresponding parameter name and returns the struct.
func (r *ListSourcemapsOptionalParameters) WithSymbolType(symbolType SourcemapSymbolType) *ListSourcemapsOptionalParameters {
	r.SymbolType = &symbolType
	return r
}

// WithPageAfter sets the corresponding parameter name and returns the struct.
func (r *ListSourcemapsOptionalParameters) WithPageAfter(pageAfter string) *ListSourcemapsOptionalParameters {
	r.PageAfter = &pageAfter
	return r
}

// WithPageSize sets the corresponding parameter name and returns the struct.
func (r *ListSourcemapsOptionalParameters) WithPageSize(pageSize int64) *ListSourcemapsOptionalParameters {
	r.PageSize = &pageSize
	return r
}

// WithPageNumber sets the corresponding parameter name and returns the struct.
func (r *ListSourcemapsOptionalParameters) WithPageNumber(pageNumber int64) *ListSourcemapsOptionalParameters {
	r.PageNumber = &pageNumber
	return r
}

// WithFilterService sets the corresponding parameter name and returns the struct.
func (r *ListSourcemapsOptionalParameters) WithFilterService(filterService []string) *ListSourcemapsOptionalParameters {
	r.FilterService = &filterService
	return r
}

// WithFilterVersion sets the corresponding parameter name and returns the struct.
func (r *ListSourcemapsOptionalParameters) WithFilterVersion(filterVersion []string) *ListSourcemapsOptionalParameters {
	r.FilterVersion = &filterVersion
	return r
}

// WithFilterVariant sets the corresponding parameter name and returns the struct.
func (r *ListSourcemapsOptionalParameters) WithFilterVariant(filterVariant []string) *ListSourcemapsOptionalParameters {
	r.FilterVariant = &filterVariant
	return r
}

// WithFilterId sets the corresponding parameter name and returns the struct.
func (r *ListSourcemapsOptionalParameters) WithFilterId(filterId []string) *ListSourcemapsOptionalParameters {
	r.FilterId = &filterId
	return r
}

// WithFilterBuildId sets the corresponding parameter name and returns the struct.
func (r *ListSourcemapsOptionalParameters) WithFilterBuildId(filterBuildId []string) *ListSourcemapsOptionalParameters {
	r.FilterBuildId = &filterBuildId
	return r
}

// WithFilterUuid sets the corresponding parameter name and returns the struct.
func (r *ListSourcemapsOptionalParameters) WithFilterUuid(filterUuid []string) *ListSourcemapsOptionalParameters {
	r.FilterUuid = &filterUuid
	return r
}

// WithFilterPlatform sets the corresponding parameter name and returns the struct.
func (r *ListSourcemapsOptionalParameters) WithFilterPlatform(filterPlatform []string) *ListSourcemapsOptionalParameters {
	r.FilterPlatform = &filterPlatform
	return r
}

// WithFilterBuildNumber sets the corresponding parameter name and returns the struct.
func (r *ListSourcemapsOptionalParameters) WithFilterBuildNumber(filterBuildNumber []string) *ListSourcemapsOptionalParameters {
	r.FilterBuildNumber = &filterBuildNumber
	return r
}

// WithFilterBundleName sets the corresponding parameter name and returns the struct.
func (r *ListSourcemapsOptionalParameters) WithFilterBundleName(filterBundleName []string) *ListSourcemapsOptionalParameters {
	r.FilterBundleName = &filterBundleName
	return r
}

// WithFilterArch sets the corresponding parameter name and returns the struct.
func (r *ListSourcemapsOptionalParameters) WithFilterArch(filterArch []string) *ListSourcemapsOptionalParameters {
	r.FilterArch = &filterArch
	return r
}

// WithFilterSymbolSource sets the corresponding parameter name and returns the struct.
func (r *ListSourcemapsOptionalParameters) WithFilterSymbolSource(filterSymbolSource []string) *ListSourcemapsOptionalParameters {
	r.FilterSymbolSource = &filterSymbolSource
	return r
}

// WithFilterOrigin sets the corresponding parameter name and returns the struct.
func (r *ListSourcemapsOptionalParameters) WithFilterOrigin(filterOrigin []string) *ListSourcemapsOptionalParameters {
	r.FilterOrigin = &filterOrigin
	return r
}

// WithFilterOriginVersion sets the corresponding parameter name and returns the struct.
func (r *ListSourcemapsOptionalParameters) WithFilterOriginVersion(filterOriginVersion []string) *ListSourcemapsOptionalParameters {
	r.FilterOriginVersion = &filterOriginVersion
	return r
}

// WithFilterFilename sets the corresponding parameter name and returns the struct.
func (r *ListSourcemapsOptionalParameters) WithFilterFilename(filterFilename string) *ListSourcemapsOptionalParameters {
	r.FilterFilename = &filterFilename
	return r
}

// WithFilterDebugId sets the corresponding parameter name and returns the struct.
func (r *ListSourcemapsOptionalParameters) WithFilterDebugId(filterDebugId uuid.UUID) *ListSourcemapsOptionalParameters {
	r.FilterDebugId = &filterDebugId
	return r
}

// WithFilterGnuBuildId sets the corresponding parameter name and returns the struct.
func (r *ListSourcemapsOptionalParameters) WithFilterGnuBuildId(filterGnuBuildId string) *ListSourcemapsOptionalParameters {
	r.FilterGnuBuildId = &filterGnuBuildId
	return r
}

// WithFilterGoBuildId sets the corresponding parameter name and returns the struct.
func (r *ListSourcemapsOptionalParameters) WithFilterGoBuildId(filterGoBuildId string) *ListSourcemapsOptionalParameters {
	r.FilterGoBuildId = &filterGoBuildId
	return r
}

// WithFilterFileHash sets the corresponding parameter name and returns the struct.
func (r *ListSourcemapsOptionalParameters) WithFilterFileHash(filterFileHash string) *ListSourcemapsOptionalParameters {
	r.FilterFileHash = &filterFileHash
	return r
}

// ListSourcemaps List source maps.
// Retrieves a paginated list of source maps. Send filters as query parameters,
// not in a JSON request body. `mapkind` defaults to `js`.
//
// For JavaScript source maps, choose one of the three request shapes below.
//
// **Examples:** the following commands use the US1 API host. Replace the host with
// the API host for your site, and the service, version, debug ID, and cursor with
// values from your organization. Use `--get` so curl sends the filters in the query
// string; `-X GET` with `--data-urlencode` sends them in the request body instead.
//
// **1. List by service and version**
//
// Provide both `filter[service]` and `filter[version]` to search source maps
// indexed by service and version. Omit `search_by`.
//
// **Pagination:** prefer cursor pagination. Omit `page[after]` and `page[number]`
// on the first request. To get the next page, pass `meta.page.next_cursor` as
// `page[after]`, keeping the same filters. Continue until
// `meta.page.has_more_results` is `false`. Do not decode or modify the cursor.
// Legacy page-number pagination is also supported, starting at `page[number]=1`.
//
// ```bash
//
//	curl -sS --get "https://api.datadoghq.com/api/v2/sourcemaps/list" \
//	  -H "Accept: application/json" \
//	  -H "Authorization: Bearer ${DD_BEARER_TOKEN}" \
//	  --data-urlencode "mapkind=js" \
//	  --data-urlencode "filter[service]=my-web-service" \
//	  --data-urlencode "filter[version]=1.0.0" \
//	  --data-urlencode "page[size]=10"
//
// ```
//
// **2. Find a specific JavaScript debug ID**
//
// Provide `filter[debug_id]` with a UUID. Service and version filters are not
// required. Omit `search_by`.
//
// **Pagination:** the lookup returns at most one result, so no pagination is
// needed. `page[after]` is not supported.
//
// ```bash
//
//	curl -sS --get "https://api.datadoghq.com/api/v2/sourcemaps/list" \
//	  -H "Accept: application/json" \
//	  -H "Authorization: Bearer ${DD_BEARER_TOKEN}" \
//	  --data-urlencode "mapkind=js" \
//	  --data-urlencode "filter[debug_id]=00000000-0000-4000-8000-000000000001"
//
// ```
//
// **3. Browse source maps indexed by debug ID**
//
// Set `search_by=debug_id` without specifying a debug ID. Do not send service,
// version, or filename filters in this mode.
//
// **Pagination:** this mode requires cursor pagination; `page[number]` is not
// supported. Omit `page[after]` on the first request. To get the next page, pass
// `meta.page.next_cursor` as `page[after]`, keeping the same search mode and
// filters. Continue until `meta.page.has_more_results` is `false`. Do not decode
// or modify the cursor.
//
// First page:
//
// ```bash
//
//	curl -sS --get "https://api.datadoghq.com/api/v2/sourcemaps/list" \
//	  -H "Accept: application/json" \
//	  -H "Authorization: Bearer ${DD_BEARER_TOKEN}" \
//	  --data-urlencode "mapkind=js" \
//	  --data-urlencode "search_by=debug_id" \
//	  --data-urlencode "page[size]=10"
//
// ```
//
// Next page:
//
// ```bash
//
//	curl -sS --get "https://api.datadoghq.com/api/v2/sourcemaps/list" \
//	  -H "Accept: application/json" \
//	  -H "Authorization: Bearer ${DD_BEARER_TOKEN}" \
//	  --data-urlencode "mapkind=js" \
//	  --data-urlencode "search_by=debug_id" \
//	  --data-urlencode "page[size]=10" \
//	  --data-urlencode "page[after]=<meta.page.next_cursor>"
//
// ```
//
// For other map kinds, use `page[number]`, starting at 1.
func (a *RUMApi) ListSourcemaps(ctx _context.Context, o ...ListSourcemapsOptionalParameters) (ListSourcemapsResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue ListSourcemapsResponse
		optionalParams      ListSourcemapsOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, datadog.ReportError("only one argument of type ListSourcemapsOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.RUMApi.ListSourcemaps", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/sourcemaps/list"

	localVarHeaderParams := make(map[string]string)
	localVarHeaderParams["User-Agent"] = userAgent
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	if optionalParams.SearchBy != nil {
		localVarQueryParams.Add("search_by", datadog.ParameterToString(*optionalParams.SearchBy, ""))
	}
	if optionalParams.Mapkind != nil {
		localVarQueryParams.Add("mapkind", datadog.ParameterToString(*optionalParams.Mapkind, ""))
	}
	if optionalParams.SymbolType != nil {
		localVarQueryParams.Add("symbol_type", datadog.ParameterToString(*optionalParams.SymbolType, ""))
	}
	if optionalParams.PageAfter != nil {
		localVarQueryParams.Add("page[after]", datadog.ParameterToString(*optionalParams.PageAfter, ""))
	}
	if optionalParams.PageSize != nil {
		localVarQueryParams.Add("page[size]", datadog.ParameterToString(*optionalParams.PageSize, ""))
	}
	if optionalParams.PageNumber != nil {
		localVarQueryParams.Add("page[number]", datadog.ParameterToString(*optionalParams.PageNumber, ""))
	}
	if optionalParams.FilterService != nil {
		t := *optionalParams.FilterService
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[service]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[service]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterVersion != nil {
		t := *optionalParams.FilterVersion
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[version]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[version]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterVariant != nil {
		t := *optionalParams.FilterVariant
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[variant]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[variant]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterId != nil {
		t := *optionalParams.FilterId
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[id]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[id]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterBuildId != nil {
		t := *optionalParams.FilterBuildId
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[build_id]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[build_id]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterUuid != nil {
		t := *optionalParams.FilterUuid
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[uuid]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[uuid]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterPlatform != nil {
		t := *optionalParams.FilterPlatform
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[platform]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[platform]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterBuildNumber != nil {
		t := *optionalParams.FilterBuildNumber
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[build_number]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[build_number]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterBundleName != nil {
		t := *optionalParams.FilterBundleName
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[bundle_name]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[bundle_name]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterArch != nil {
		t := *optionalParams.FilterArch
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[arch]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[arch]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterSymbolSource != nil {
		t := *optionalParams.FilterSymbolSource
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[symbol_source]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[symbol_source]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterOrigin != nil {
		t := *optionalParams.FilterOrigin
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[origin]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[origin]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterOriginVersion != nil {
		t := *optionalParams.FilterOriginVersion
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[origin_version]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[origin_version]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterFilename != nil {
		localVarQueryParams.Add("filter[filename]", datadog.ParameterToString(*optionalParams.FilterFilename, ""))
	}
	if optionalParams.FilterDebugId != nil {
		localVarQueryParams.Add("filter[debug_id]", datadog.ParameterToString(*optionalParams.FilterDebugId, ""))
	}
	if optionalParams.FilterGnuBuildId != nil {
		localVarQueryParams.Add("filter[gnu_build_id]", datadog.ParameterToString(*optionalParams.FilterGnuBuildId, ""))
	}
	if optionalParams.FilterGoBuildId != nil {
		localVarQueryParams.Add("filter[go_build_id]", datadog.ParameterToString(*optionalParams.FilterGoBuildId, ""))
	}
	if optionalParams.FilterFileHash != nil {
		localVarQueryParams.Add("filter[file_hash]", datadog.ParameterToString(*optionalParams.FilterFileHash, ""))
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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 413 || localVarHTTPResponse.StatusCode == 429 || localVarHTTPResponse.StatusCode == 500 {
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

// QueryRUMTimeseries Query RUM session timeseries.
// Return samples for the requested RUM Performance Timeseries signal from one RUM application and session
// within an inclusive time window.
//
// The value columns are aligned with timestamps returned as decimal strings in Unix nanoseconds to preserve
// browser precision. Invalid stored events and batches with incompatible value columns are skipped. If no valid
// events match, the result is empty. Duplicate timestamps are retained. Permission checks may return legacy
// string errors in the `errors` array.
func (a *RUMApi) QueryRUMTimeseries(ctx _context.Context, sessionId uuid.UUID, applicationId uuid.UUID, timeseriesName RUMTimeseriesName, from int64, to int64) (RUMTimeseriesResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue RUMTimeseriesResponse
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.RUMApi.QueryRUMTimeseries", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/rum/query/timeseries"

	localVarHeaderParams := make(map[string]string)
	localVarHeaderParams["User-Agent"] = userAgent
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarQueryParams.Add("session_id", datadog.ParameterToString(sessionId, ""))
	localVarQueryParams.Add("application_id", datadog.ParameterToString(applicationId, ""))
	localVarQueryParams.Add("timeseries_name", datadog.ParameterToString(timeseriesName, ""))
	localVarQueryParams.Add("from", datadog.ParameterToString(from, ""))
	localVarQueryParams.Add("to", datadog.ParameterToString(to, ""))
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

// RestoreSourcemapsOptionalParameters holds optional parameters for RestoreSourcemaps.
type RestoreSourcemapsOptionalParameters struct {
	SymbolType          *SourcemapSymbolType
	FilterService       *[]string
	FilterVersion       *[]string
	FilterVariant       *[]string
	FilterId            *[]string
	FilterBuildId       *[]string
	FilterUuid          *[]string
	FilterPlatform      *[]string
	FilterBuildNumber   *[]string
	FilterBundleName    *[]string
	FilterArch          *[]string
	FilterSymbolSource  *[]string
	FilterOrigin        *[]string
	FilterOriginVersion *[]string
	FilterFilename      *string
	FilterDebugId       *string
	FilterGnuBuildId    *string
	FilterGoBuildId     *string
	FilterFileHash      *string
}

// NewRestoreSourcemapsOptionalParameters creates an empty struct for parameters.
func NewRestoreSourcemapsOptionalParameters() *RestoreSourcemapsOptionalParameters {
	this := RestoreSourcemapsOptionalParameters{}
	return &this
}

// WithSymbolType sets the corresponding parameter name and returns the struct.
func (r *RestoreSourcemapsOptionalParameters) WithSymbolType(symbolType SourcemapSymbolType) *RestoreSourcemapsOptionalParameters {
	r.SymbolType = &symbolType
	return r
}

// WithFilterService sets the corresponding parameter name and returns the struct.
func (r *RestoreSourcemapsOptionalParameters) WithFilterService(filterService []string) *RestoreSourcemapsOptionalParameters {
	r.FilterService = &filterService
	return r
}

// WithFilterVersion sets the corresponding parameter name and returns the struct.
func (r *RestoreSourcemapsOptionalParameters) WithFilterVersion(filterVersion []string) *RestoreSourcemapsOptionalParameters {
	r.FilterVersion = &filterVersion
	return r
}

// WithFilterVariant sets the corresponding parameter name and returns the struct.
func (r *RestoreSourcemapsOptionalParameters) WithFilterVariant(filterVariant []string) *RestoreSourcemapsOptionalParameters {
	r.FilterVariant = &filterVariant
	return r
}

// WithFilterId sets the corresponding parameter name and returns the struct.
func (r *RestoreSourcemapsOptionalParameters) WithFilterId(filterId []string) *RestoreSourcemapsOptionalParameters {
	r.FilterId = &filterId
	return r
}

// WithFilterBuildId sets the corresponding parameter name and returns the struct.
func (r *RestoreSourcemapsOptionalParameters) WithFilterBuildId(filterBuildId []string) *RestoreSourcemapsOptionalParameters {
	r.FilterBuildId = &filterBuildId
	return r
}

// WithFilterUuid sets the corresponding parameter name and returns the struct.
func (r *RestoreSourcemapsOptionalParameters) WithFilterUuid(filterUuid []string) *RestoreSourcemapsOptionalParameters {
	r.FilterUuid = &filterUuid
	return r
}

// WithFilterPlatform sets the corresponding parameter name and returns the struct.
func (r *RestoreSourcemapsOptionalParameters) WithFilterPlatform(filterPlatform []string) *RestoreSourcemapsOptionalParameters {
	r.FilterPlatform = &filterPlatform
	return r
}

// WithFilterBuildNumber sets the corresponding parameter name and returns the struct.
func (r *RestoreSourcemapsOptionalParameters) WithFilterBuildNumber(filterBuildNumber []string) *RestoreSourcemapsOptionalParameters {
	r.FilterBuildNumber = &filterBuildNumber
	return r
}

// WithFilterBundleName sets the corresponding parameter name and returns the struct.
func (r *RestoreSourcemapsOptionalParameters) WithFilterBundleName(filterBundleName []string) *RestoreSourcemapsOptionalParameters {
	r.FilterBundleName = &filterBundleName
	return r
}

// WithFilterArch sets the corresponding parameter name and returns the struct.
func (r *RestoreSourcemapsOptionalParameters) WithFilterArch(filterArch []string) *RestoreSourcemapsOptionalParameters {
	r.FilterArch = &filterArch
	return r
}

// WithFilterSymbolSource sets the corresponding parameter name and returns the struct.
func (r *RestoreSourcemapsOptionalParameters) WithFilterSymbolSource(filterSymbolSource []string) *RestoreSourcemapsOptionalParameters {
	r.FilterSymbolSource = &filterSymbolSource
	return r
}

// WithFilterOrigin sets the corresponding parameter name and returns the struct.
func (r *RestoreSourcemapsOptionalParameters) WithFilterOrigin(filterOrigin []string) *RestoreSourcemapsOptionalParameters {
	r.FilterOrigin = &filterOrigin
	return r
}

// WithFilterOriginVersion sets the corresponding parameter name and returns the struct.
func (r *RestoreSourcemapsOptionalParameters) WithFilterOriginVersion(filterOriginVersion []string) *RestoreSourcemapsOptionalParameters {
	r.FilterOriginVersion = &filterOriginVersion
	return r
}

// WithFilterFilename sets the corresponding parameter name and returns the struct.
func (r *RestoreSourcemapsOptionalParameters) WithFilterFilename(filterFilename string) *RestoreSourcemapsOptionalParameters {
	r.FilterFilename = &filterFilename
	return r
}

// WithFilterDebugId sets the corresponding parameter name and returns the struct.
func (r *RestoreSourcemapsOptionalParameters) WithFilterDebugId(filterDebugId string) *RestoreSourcemapsOptionalParameters {
	r.FilterDebugId = &filterDebugId
	return r
}

// WithFilterGnuBuildId sets the corresponding parameter name and returns the struct.
func (r *RestoreSourcemapsOptionalParameters) WithFilterGnuBuildId(filterGnuBuildId string) *RestoreSourcemapsOptionalParameters {
	r.FilterGnuBuildId = &filterGnuBuildId
	return r
}

// WithFilterGoBuildId sets the corresponding parameter name and returns the struct.
func (r *RestoreSourcemapsOptionalParameters) WithFilterGoBuildId(filterGoBuildId string) *RestoreSourcemapsOptionalParameters {
	r.FilterGoBuildId = &filterGoBuildId
	return r
}

// WithFilterFileHash sets the corresponding parameter name and returns the struct.
func (r *RestoreSourcemapsOptionalParameters) WithFilterFileHash(filterFileHash string) *RestoreSourcemapsOptionalParameters {
	r.FilterFileHash = &filterFileHash
	return r
}

// RestoreSourcemaps Restore source maps.
// Restores previously deleted source maps matching the specified filter
// criteria. Supports dry-run mode to preview which source maps would be
// restored without performing the actual restoration.
func (a *RUMApi) RestoreSourcemaps(ctx _context.Context, mapkind SourcemapMapKind, dryRun bool, o ...RestoreSourcemapsOptionalParameters) (SourcemapsResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPatch
		localVarPostBody    interface{}
		localVarReturnValue SourcemapsResponse
		optionalParams      RestoreSourcemapsOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, datadog.ReportError("only one argument of type RestoreSourcemapsOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.RUMApi.RestoreSourcemaps", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/sourcemaps/restore"

	localVarHeaderParams := make(map[string]string)
	localVarHeaderParams["User-Agent"] = userAgent
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarQueryParams.Add("mapkind", datadog.ParameterToString(mapkind, ""))
	localVarQueryParams.Add("dry_run", datadog.ParameterToString(dryRun, ""))
	if optionalParams.SymbolType != nil {
		localVarQueryParams.Add("symbol_type", datadog.ParameterToString(*optionalParams.SymbolType, ""))
	}
	if optionalParams.FilterService != nil {
		t := *optionalParams.FilterService
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[service]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[service]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterVersion != nil {
		t := *optionalParams.FilterVersion
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[version]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[version]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterVariant != nil {
		t := *optionalParams.FilterVariant
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[variant]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[variant]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterId != nil {
		t := *optionalParams.FilterId
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[id]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[id]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterBuildId != nil {
		t := *optionalParams.FilterBuildId
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[build_id]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[build_id]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterUuid != nil {
		t := *optionalParams.FilterUuid
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[uuid]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[uuid]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterPlatform != nil {
		t := *optionalParams.FilterPlatform
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[platform]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[platform]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterBuildNumber != nil {
		t := *optionalParams.FilterBuildNumber
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[build_number]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[build_number]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterBundleName != nil {
		t := *optionalParams.FilterBundleName
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[bundle_name]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[bundle_name]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterArch != nil {
		t := *optionalParams.FilterArch
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[arch]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[arch]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterSymbolSource != nil {
		t := *optionalParams.FilterSymbolSource
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[symbol_source]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[symbol_source]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterOrigin != nil {
		t := *optionalParams.FilterOrigin
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[origin]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[origin]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterOriginVersion != nil {
		t := *optionalParams.FilterOriginVersion
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("filter[origin_version]", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("filter[origin_version]", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FilterFilename != nil {
		localVarQueryParams.Add("filter[filename]", datadog.ParameterToString(*optionalParams.FilterFilename, ""))
	}
	if optionalParams.FilterDebugId != nil {
		localVarQueryParams.Add("filter[debug_id]", datadog.ParameterToString(*optionalParams.FilterDebugId, ""))
	}
	if optionalParams.FilterGnuBuildId != nil {
		localVarQueryParams.Add("filter[gnu_build_id]", datadog.ParameterToString(*optionalParams.FilterGnuBuildId, ""))
	}
	if optionalParams.FilterGoBuildId != nil {
		localVarQueryParams.Add("filter[go_build_id]", datadog.ParameterToString(*optionalParams.FilterGoBuildId, ""))
	}
	if optionalParams.FilterFileHash != nil {
		localVarQueryParams.Add("filter[file_hash]", datadog.ParameterToString(*optionalParams.FilterFileHash, ""))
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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 429 || localVarHTTPResponse.StatusCode == 500 {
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

// SearchRUMEvents Search RUM events.
// Returns the RUM events that match a RUM search query within a time range, as a list of individual events. Use this endpoint when the filter is too long for a query string, or to set `options`. To compute counts, percentiles, or timeseries instead of reading events, use `AggregateRUMEvents`.
//
// The query follows the [RUM search syntax][2]. `filter.from` and `filter.to` accept date math (`now-15m`), ISO 8601 dates, and timestamps in milliseconds.
//
// [Results are paginated][1]: `page.limit` is at most 1000 (default 10). When more results are available, the response contains `meta.page.after`. Send it as `page.cursor`, with the same `filter` and `sort`, to get the next page, and repeat until `meta.page.after` is absent.
//
// [1]: https://docs.datadoghq.com/logs/guide/collect-multiple-logs-with-pagination
// [2]: https://docs.datadoghq.com/real_user_monitoring/explorer/search_syntax/
func (a *RUMApi) SearchRUMEvents(ctx _context.Context, body RUMSearchEventsRequest) (RUMEventsResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPost
		localVarPostBody    interface{}
		localVarReturnValue RUMEventsResponse
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.RUMApi.SearchRUMEvents", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/rum/events/search"

	localVarHeaderParams := make(map[string]string)
	localVarHeaderParams["User-Agent"] = userAgent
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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
			return localVarReturnValue, localVarHTTPResponse, newErr
		}
		if localVarHTTPResponse.StatusCode == 429 {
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

// SearchRUMEventsWithPagination provides a paginated version of SearchRUMEvents returning a channel with all items.
func (a *RUMApi) SearchRUMEventsWithPagination(ctx _context.Context, body RUMSearchEventsRequest) (<-chan datadog.PaginationResult[RUMEvent], func()) {
	ctx, cancel := _context.WithCancel(ctx)
	pageSize_ := int32(10)
	if body.Page == nil {
		body.Page = NewRUMQueryPageOptions()
	}
	if body.Page.Limit == nil {
		// int32
		body.Page.Limit = &pageSize_
	} else {
		pageSize_ = *body.Page.Limit
	}

	items := make(chan datadog.PaginationResult[RUMEvent], pageSize_)
	go func() {
		for {
			resp, _, err := a.SearchRUMEvents(ctx, body)
			if err != nil {
				var returnItem RUMEvent
				items <- datadog.PaginationResult[RUMEvent]{Item: returnItem, Error: err}
				break
			}
			respData, ok := resp.GetDataOk()
			if !ok {
				break
			}
			results := *respData

			for _, item := range results {
				select {
				case items <- datadog.PaginationResult[RUMEvent]{Item: item, Error: nil}:
				case <-ctx.Done():
					close(items)
					return
				}
			}
			if len(results) == 0 {
				break
			}
			cursorMeta, ok := resp.GetMetaOk()
			if !ok {
				break
			}
			cursorMetaPage, ok := cursorMeta.GetPageOk()
			if !ok {
				break
			}
			cursorMetaPageAfter, ok := cursorMetaPage.GetAfterOk()
			if !ok {
				break
			}

			body.Page.Cursor = cursorMetaPageAfter
		}
		close(items)
	}()
	return items, cancel
}

// UpdateRUMApplication Update a RUM application.
// Update the RUM application with the given ID in your organization.
// This is a partial update: only the attributes present in the request are changed. `data.id` must match the `id` path parameter.
func (a *RUMApi) UpdateRUMApplication(ctx _context.Context, id uuid.UUID, body RUMApplicationUpdateRequest) (RUMApplicationResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPatch
		localVarPostBody    interface{}
		localVarReturnValue RUMApplicationResponse
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.RUMApi.UpdateRUMApplication", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/rum/applications/{id}"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{id}", _neturl.PathEscape(datadog.ParameterToString(id, "")))

	localVarHeaderParams := make(map[string]string)
	localVarHeaderParams["User-Agent"] = userAgent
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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 422 || localVarHTTPResponse.StatusCode == 429 {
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

// UpdateRUMGeoIPProcessing Update GeoIP processing configuration.
// Update the GeoIP processing configuration of a RUM application.
// This is a partial update: only the attributes present in the request are changed. `data.type` must be `rum_geoip_processing` and `data.id` must match the `app_id` path parameter, otherwise `409` is returned. `409` is also returned when the RUM pipelines of the organization change during the update: retry the request. The error `detail` tells the two cases apart.
func (a *RUMApi) UpdateRUMGeoIPProcessing(ctx _context.Context, appId uuid.UUID, body RUMGeoIPProcessingUpdateRequest) (RUMGeoIPProcessingResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPatch
		localVarPostBody    interface{}
		localVarReturnValue RUMGeoIPProcessingResponse
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.RUMApi.UpdateRUMGeoIPProcessing", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/rum/applications/{app_id}/geoip_processing"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{app_id}", _neturl.PathEscape(datadog.ParameterToString(appId, "")))

	localVarHeaderParams := make(map[string]string)
	localVarHeaderParams["User-Agent"] = userAgent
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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 409 || localVarHTTPResponse.StatusCode == 429 {
			var v JSONAPIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
			return localVarReturnValue, localVarHTTPResponse, newErr
		}
		if localVarHTTPResponse.StatusCode == 403 {
			var v APIErrorResponse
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

// NewRUMApi Returns NewRUMApi.
func NewRUMApi(client *datadog.APIClient) *RUMApi {
	return &RUMApi{
		Client: client,
	}
}
