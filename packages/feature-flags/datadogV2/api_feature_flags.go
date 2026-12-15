// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	_context "context"
	_nethttp "net/http"
	_neturl "net/url"
	"reflect"
	"time"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
	"github.com/google/uuid"
)

// FeatureFlagsApi service type
type FeatureFlagsApi datadog.Service

// ApplyFlagSuggestion Apply an approved flag change suggestion.
// Applies a previously approved feature flag change suggestion. Requires contributor or
// editor access to the flag. Pending, rejected, or discarded suggestions return `409 Conflict`.
// An already applied suggestion also returns `409 Conflict`, except that retrying an applied
// experiment action succeeds. This endpoint does not require a request body.
//
// When an `ALLOCATIONS` suggestion is applied, either by this endpoint or by an approval that applies it,
// each exposure schedule with `autostart` set to `true`, no `absolute_start_time`, and no future
// `scheduled_start_time` starts at apply time. This includes a schedule that is already running, so a
// suggestion that omits its `absolute_start_time` restarts its rollout. If its `selection_interval_ms` is
// greater than `0`, every step except the last uses that interval. An `absolute_start_time` in the
// suggestion is kept, including one set by the allocations request that built the suggestion, so time spent
// waiting for approval counts toward its rollout steps.
// Schedules with `apm_retention`, in the suggestion or on the saved schedule, are the exception: apply does
// not start them, and they start only through the exposure schedule start endpoint. When the suggestion omits
// `apm_retention` or `absolute_start_time` for a saved schedule with `apm_retention`, apply keeps the saved
// values, so a running schedule keeps its start, unless the suggestion changes its rollout strategy, which
// stops it.
func (a *FeatureFlagsApi) ApplyFlagSuggestion(ctx _context.Context, suggestionId uuid.UUID) (FeatureFlagSuggestionResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPost
		localVarPostBody    interface{}
		localVarReturnValue FeatureFlagSuggestionResponse
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.ApplyFlagSuggestion", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/suggestions/{suggestion_id}/apply"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{suggestion_id}", _neturl.PathEscape(datadog.ParameterToString(suggestionId, "")))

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
			var v FeatureFlagForbiddenResponse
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

// ApproveFlagSuggestion Approve a flag change suggestion.
// Approves a feature flag change suggestion and applies the change immediately by default.
// Set `apply` to `false` to approve without applying, then call `ApplyFlagSuggestion` later.
// Until it is applied or deleted, an approved suggestion still blocks conflicting changes.
// Requires editor access to the flag or the Feature Flag Approvals Override permission.
// A creator cannot approve their own suggestion unless they have override permission.
// Applied or discarded suggestions return `409 Conflict`. Retrying approval of an already
// applied experiment action with `apply` set to `true` succeeds.
func (a *FeatureFlagsApi) ApproveFlagSuggestion(ctx _context.Context, suggestionId uuid.UUID, body ApproveFlagSuggestionRequest) (FeatureFlagSuggestionResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPost
		localVarPostBody    interface{}
		localVarReturnValue FeatureFlagSuggestionResponse
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.ApproveFlagSuggestion", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/suggestions/{suggestion_id}/approve"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{suggestion_id}", _neturl.PathEscape(datadog.ParameterToString(suggestionId, "")))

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
			var v FeatureFlagForbiddenResponse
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

// ArchiveFeatureFlagOptionalParameters holds optional parameters for ArchiveFeatureFlag.
type ArchiveFeatureFlagOptionalParameters struct {
	CreationSource *FeatureFlagCreationSource
}

// NewArchiveFeatureFlagOptionalParameters creates an empty struct for parameters.
func NewArchiveFeatureFlagOptionalParameters() *ArchiveFeatureFlagOptionalParameters {
	this := ArchiveFeatureFlagOptionalParameters{}
	return &this
}

// WithCreationSource sets the corresponding parameter name and returns the struct.
func (r *ArchiveFeatureFlagOptionalParameters) WithCreationSource(creationSource FeatureFlagCreationSource) *ArchiveFeatureFlagOptionalParameters {
	r.CreationSource = &creationSource
	return r
}

// ArchiveFeatureFlag Archive a feature flag.
// Archives a feature flag. Archived flags are hidden from the main list but remain accessible
// and can be unarchived.
//
// When backend approvals are enabled and this change requires approval, callers without
// the Feature Flag Approvals Override permission receive `201 Created` with a persisted
// suggestion. The change is not applied until the suggestion is approved and applied.
// Use the returned suggestion ID with `GetFlagSuggestion`, `ApproveFlagSuggestion`,
// `RejectFlagSuggestion`, or `DeleteFlagSuggestion`.
//
// While backend approvals are enabled, a conflicting suggestion that is pending, or approved but
// not yet applied, returns `409 Conflict` without applying the change, including for callers with
// override permission or when approval is no longer required.
//
// If backend approvals are enabled and the flag requires approval, a Terraform-attributed archive
// returns 403 instead of creating a suggestion, unless the caller has the Feature Flag Approvals
// Override permission.
func (a *FeatureFlagsApi) ArchiveFeatureFlag(ctx _context.Context, featureFlagId uuid.UUID, o ...ArchiveFeatureFlagOptionalParameters) (FeatureFlagResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPost
		localVarPostBody    interface{}
		localVarReturnValue FeatureFlagResponse
		optionalParams      ArchiveFeatureFlagOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, datadog.ReportError("only one argument of type ArchiveFeatureFlagOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.ArchiveFeatureFlag", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/{feature_flag_id}/archive"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{feature_flag_id}", _neturl.PathEscape(datadog.ParameterToString(featureFlagId, "")))

	localVarHeaderParams := make(map[string]string)
	localVarHeaderParams["User-Agent"] = userAgent
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	if optionalParams.CreationSource != nil {
		localVarQueryParams.Add("creation_source", datadog.ParameterToString(*optionalParams.CreationSource, ""))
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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
			return localVarReturnValue, localVarHTTPResponse, newErr
		}
		if localVarHTTPResponse.StatusCode == 409 || localVarHTTPResponse.StatusCode == 429 {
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

// ArchiveSavedFilter Archive a saved filter.
// Archives a saved filter. Archived saved filters are hidden from the default saved-filter list and cannot be newly referenced by feature flags.
// Feature flags that already reference the filter continue to evaluate it. Archived saved filters remain retrievable by ID.
//
// Archiving an already archived saved filter succeeds without changing its original archive timestamp.
// Saved filters that are deleted or belong to another organization return a not found error.
// No request body is required. A successful request returns no response body.
func (a *FeatureFlagsApi) ArchiveSavedFilter(ctx _context.Context, savedFilterId uuid.UUID) (*_nethttp.Response, error) {
	var (
		localVarHTTPMethod = _nethttp.MethodPost
		localVarPostBody   interface{}
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.ArchiveSavedFilter", operationServers)
	if err != nil {
		return nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/saved-filters/{saved_filter_id}/archive"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{saved_filter_id}", _neturl.PathEscape(datadog.ParameterToString(savedFilterId, "")))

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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 429 {
			var v JSONAPIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
			return localVarHTTPResponse, newErr
		}
		if localVarHTTPResponse.StatusCode == 403 {
			var v APIErrorResponse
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

// CreateAllocationsForFeatureFlagInEnvironment Create targeting rules for a flag env.
// Creates a new targeting rule (allocation) for a feature flag in an environment.
//
// When backend approvals are enabled and this change requires approval, callers without
// the Feature Flag Approvals Override permission receive `202 Accepted` with an
// `approval-required` resource. No allocation is created and no suggestion is persisted.
// The resource ID is the flag ID. Submit its `property`, `action`, `suggestion`, and `environment_id`
// to `CreateFlagSuggestion`, together with `notification_rule_targets`, to request approval.
// The suggestion value contains the complete desired allocation set, including the new rule.
//
// While backend approvals are enabled, a conflicting suggestion that is pending, or approved but
// not yet applied, returns `409 Conflict`, including for callers with override permission or when
// approval is no longer required.
func (a *FeatureFlagsApi) CreateAllocationsForFeatureFlagInEnvironment(ctx _context.Context, featureFlagId uuid.UUID, environmentId uuid.UUID, body CreateAllocationsRequest) (AllocationResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPost
		localVarPostBody    interface{}
		localVarReturnValue AllocationResponse
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.CreateAllocationsForFeatureFlagInEnvironment", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/{feature_flag_id}/environments/{environment_id}/allocations"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{feature_flag_id}", _neturl.PathEscape(datadog.ParameterToString(featureFlagId, "")))
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{environment_id}", _neturl.PathEscape(datadog.ParameterToString(environmentId, "")))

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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 409 {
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

// CreateFeatureFlagOptionalParameters holds optional parameters for CreateFeatureFlag.
type CreateFeatureFlagOptionalParameters struct {
	CreationSource *FeatureFlagCreationSource
}

// NewCreateFeatureFlagOptionalParameters creates an empty struct for parameters.
func NewCreateFeatureFlagOptionalParameters() *CreateFeatureFlagOptionalParameters {
	this := CreateFeatureFlagOptionalParameters{}
	return &this
}

// WithCreationSource sets the corresponding parameter name and returns the struct.
func (r *CreateFeatureFlagOptionalParameters) WithCreationSource(creationSource FeatureFlagCreationSource) *CreateFeatureFlagOptionalParameters {
	r.CreationSource = &creationSource
	return r
}

// CreateFeatureFlag Create a feature flag.
// Creates a new feature flag with variants.
func (a *FeatureFlagsApi) CreateFeatureFlag(ctx _context.Context, body CreateFeatureFlagRequest, o ...CreateFeatureFlagOptionalParameters) (FeatureFlagResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPost
		localVarPostBody    interface{}
		localVarReturnValue FeatureFlagResponse
		optionalParams      CreateFeatureFlagOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, datadog.ReportError("only one argument of type CreateFeatureFlagOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.CreateFeatureFlag", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags"

	localVarHeaderParams := make(map[string]string)
	localVarHeaderParams["User-Agent"] = userAgent
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	if optionalParams.CreationSource != nil {
		localVarQueryParams.Add("creation_source", datadog.ParameterToString(*optionalParams.CreationSource, ""))
	}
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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 409 {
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

// CreateFeatureFlagsEnvironment Create an environment.
// Creates an environment for organizing feature flags. A non-null subject authorization provider ID
// must be registered in the current organization and site, even when authorization is disabled. An unknown
// ID returns `400 Bad Request`; an unavailable registry returns `503 Service Unavailable`.
func (a *FeatureFlagsApi) CreateFeatureFlagsEnvironment(ctx _context.Context, body CreateEnvironmentRequest) (EnvironmentResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPost
		localVarPostBody    interface{}
		localVarReturnValue EnvironmentResponse
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.CreateFeatureFlagsEnvironment", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/environments"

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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 409 {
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

// CreateFlagSuggestion Create a flag change suggestion.
// Creates a persisted suggestion for a feature flag change that requires approval.
// The change is not applied until the suggestion is approved and applied. Requires
// contributor or editor access to the flag. The request must contain at least one
// `notification_rule_targets` handle for review notifications.
//
// Use this endpoint to submit the proposed change from the `202 Accepted` approval-required
// response of `CreateAllocationsForFeatureFlagInEnvironment`. Other approval-gated mutation endpoints
// return `201 Created` with a persisted suggestion. Do not submit those suggestions again.
//
// An `environment_id` is required for `ALLOCATIONS`, `DEFAULT_VARIANT`, and `OVERRIDE_VARIANT`.
// For allocation and variant changes, `suggestion` is a JSON-encoded string, not a nested
// JSON object. Conflicting suggestions that are pending, or approved but not yet applied,
// return `409 Conflict`.
//
// The allocations in an `ALLOCATIONS` suggestion are validated with the rules that
// `UpdateAllocationsForFeatureFlagInEnvironment` applies to a change that requires approval, including the
// rules for request fields, targeting rules and their `ONE_OF` and `NOT_ONE_OF` value limits, variant and
// metric references, draft allocations, and exposure schedules. A schedule with `apm_retention` that has not
// started must be started with the exposure schedule start endpoint, not with `autostart` or an
// `absolute_start_time`. That endpoint's Product Analytics Experiments Write permission checks also apply.
// If that endpoint would reject the allocations, this endpoint returns the same error: `400 Bad Request` for
// invalid allocations, for example a `UNIFORM_INTERVALS` schedule with a `selection_interval_ms` of `0`,
// `403 Forbidden` when the caller lacks the Experiments Write permission the lineup needs, and
// `409 Conflict` for a lineup that changes or omits a draft allocation.
func (a *FeatureFlagsApi) CreateFlagSuggestion(ctx _context.Context, featureFlagId uuid.UUID, body CreateFlagSuggestionRequest) (FeatureFlagSuggestionResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPost
		localVarPostBody    interface{}
		localVarReturnValue FeatureFlagSuggestionResponse
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.CreateFlagSuggestion", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/{feature_flag_id}/suggestions"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{feature_flag_id}", _neturl.PathEscape(datadog.ParameterToString(featureFlagId, "")))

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
			var v FeatureFlagForbiddenResponse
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

// CreateSavedFilter Create a saved filter.
// Creates a saved filter: a reusable set of targeting conditions that many feature flags can reference.
// Datadog generates the saved filter ID; use the `data.id` returned in the response to reference the filter
// from dependent operations.
// Supports both `RULES` and `LIST` filters. Must contain at least one targeting rule.
// Filter names are unique within an organization, so a name that is already in use returns `409 Conflict`.
// Saved filters cannot reference other saved filters; a condition carrying a saved filter reference returns
// `400 Bad Request`. A saved filter can be referenced from a feature flag's allocation targeting rules and
// from experiment protocol targeting rules.
// The optional `migration_metadata` attribute is returned by this operation and by the list operation, which
// lets a migration tool recognize the filters it has already imported and make a re-run idempotent.
func (a *FeatureFlagsApi) CreateSavedFilter(ctx _context.Context, body CreateSavedFilterRequest) (SavedFilterResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPost
		localVarPostBody    interface{}
		localVarReturnValue SavedFilterResponse
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.CreateSavedFilter", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/saved-filters"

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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 429 {
			var v JSONAPIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
			return localVarReturnValue, localVarHTTPResponse, newErr
		}
		if localVarHTTPResponse.StatusCode == 409 {
			var v SavedFilterJSONAPIErrorResponse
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

// CreateVariantForFeatureFlagOptionalParameters holds optional parameters for CreateVariantForFeatureFlag.
type CreateVariantForFeatureFlagOptionalParameters struct {
	CreationSource *FeatureFlagCreationSource
}

// NewCreateVariantForFeatureFlagOptionalParameters creates an empty struct for parameters.
func NewCreateVariantForFeatureFlagOptionalParameters() *CreateVariantForFeatureFlagOptionalParameters {
	this := CreateVariantForFeatureFlagOptionalParameters{}
	return &this
}

// WithCreationSource sets the corresponding parameter name and returns the struct.
func (r *CreateVariantForFeatureFlagOptionalParameters) WithCreationSource(creationSource FeatureFlagCreationSource) *CreateVariantForFeatureFlagOptionalParameters {
	r.CreationSource = &creationSource
	return r
}

// CreateVariantForFeatureFlag Add a variant to a feature flag.
// Adds a single new variant to an existing feature flag. This endpoint is
// additive-only: it never modifies existing variants. A request whose `key`
// already exists on the flag is rejected with `409 Conflict`; a `value`
// whose type does not match the flag's `value_type` is rejected with `400`.
// The server generates the variant UUID and returns it in the response body;
// callers (for example, the flag-migration tool) need this UUID to reference
// the new variant in subsequent allocation syncs.
func (a *FeatureFlagsApi) CreateVariantForFeatureFlag(ctx _context.Context, featureFlagId uuid.UUID, body CreateVariantRequest, o ...CreateVariantForFeatureFlagOptionalParameters) (VariantResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPost
		localVarPostBody    interface{}
		localVarReturnValue VariantResponse
		optionalParams      CreateVariantForFeatureFlagOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, datadog.ReportError("only one argument of type CreateVariantForFeatureFlagOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.CreateVariantForFeatureFlag", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/{feature_flag_id}/variants"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{feature_flag_id}", _neturl.PathEscape(datadog.ParameterToString(featureFlagId, "")))

	localVarHeaderParams := make(map[string]string)
	localVarHeaderParams["User-Agent"] = userAgent
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	if optionalParams.CreationSource != nil {
		localVarQueryParams.Add("creation_source", datadog.ParameterToString(*optionalParams.CreationSource, ""))
	}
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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 409 {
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

// DeleteFeatureFlagsEnvironment Delete an environment.
// Deletes an environment. This operation cannot be undone.
func (a *FeatureFlagsApi) DeleteFeatureFlagsEnvironment(ctx _context.Context, environmentId uuid.UUID) (*_nethttp.Response, error) {
	var (
		localVarHTTPMethod = _nethttp.MethodDelete
		localVarPostBody   interface{}
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.DeleteFeatureFlagsEnvironment", operationServers)
	if err != nil {
		return nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/environments/{environment_id}"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{environment_id}", _neturl.PathEscape(datadog.ParameterToString(environmentId, "")))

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
		if localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
			return localVarHTTPResponse, newErr
		}
		if localVarHTTPResponse.StatusCode == 429 {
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

// DeleteFlagSuggestion Delete or discard a flag change suggestion.
// Deletes a pending suggestion or discards an approved suggestion that has not been
// applied. Requires editor access to the flag, or contributor access for the suggestion's
// creator. Applied and rejected suggestions return `409 Conflict`. A missing or already
// discarded suggestion returns `204 No Content`.
func (a *FeatureFlagsApi) DeleteFlagSuggestion(ctx _context.Context, suggestionId uuid.UUID) (*_nethttp.Response, error) {
	var (
		localVarHTTPMethod = _nethttp.MethodDelete
		localVarPostBody   interface{}
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.DeleteFlagSuggestion", operationServers)
	if err != nil {
		return nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/suggestions/{suggestion_id}"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{suggestion_id}", _neturl.PathEscape(datadog.ParameterToString(suggestionId, "")))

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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 409 || localVarHTTPResponse.StatusCode == 429 {
			var v JSONAPIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
			return localVarHTTPResponse, newErr
		}
		if localVarHTTPResponse.StatusCode == 403 {
			var v FeatureFlagForbiddenResponse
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

// DeleteVariantFromFeatureFlagOptionalParameters holds optional parameters for DeleteVariantFromFeatureFlag.
type DeleteVariantFromFeatureFlagOptionalParameters struct {
	CreationSource *FeatureFlagCreationSource
}

// NewDeleteVariantFromFeatureFlagOptionalParameters creates an empty struct for parameters.
func NewDeleteVariantFromFeatureFlagOptionalParameters() *DeleteVariantFromFeatureFlagOptionalParameters {
	this := DeleteVariantFromFeatureFlagOptionalParameters{}
	return &this
}

// WithCreationSource sets the corresponding parameter name and returns the struct.
func (r *DeleteVariantFromFeatureFlagOptionalParameters) WithCreationSource(creationSource FeatureFlagCreationSource) *DeleteVariantFromFeatureFlagOptionalParameters {
	r.CreationSource = &creationSource
	return r
}

// DeleteVariantFromFeatureFlag Delete a variant.
// Deletes a variant from a feature flag.
// When backend approvals are enabled and this change requires approval, callers without the Feature Flag Approvals Override permission receive `201 Created` with a persisted suggestion, in the same format as the `GetFlagSuggestion` response. The change is not applied until the suggestion is approved and applied. Use the returned suggestion ID with `GetFlagSuggestion`, `ApproveFlagSuggestion`, `RejectFlagSuggestion`, or `DeleteFlagSuggestion`.
// While backend approvals are enabled, a conflicting suggestion that is pending, or approved but not yet applied, returns `409 Conflict` without applying the change, including for callers with override permission or when approval is no longer required.
func (a *FeatureFlagsApi) DeleteVariantFromFeatureFlag(ctx _context.Context, featureFlagId uuid.UUID, variantId uuid.UUID, o ...DeleteVariantFromFeatureFlagOptionalParameters) (*_nethttp.Response, error) {
	var (
		localVarHTTPMethod = _nethttp.MethodDelete
		localVarPostBody   interface{}
		optionalParams     DeleteVariantFromFeatureFlagOptionalParameters
	)

	if len(o) > 1 {
		return nil, datadog.ReportError("only one argument of type DeleteVariantFromFeatureFlagOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.DeleteVariantFromFeatureFlag", operationServers)
	if err != nil {
		return nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/{feature_flag_id}/variants/{variant_id}"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{feature_flag_id}", _neturl.PathEscape(datadog.ParameterToString(featureFlagId, "")))
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{variant_id}", _neturl.PathEscape(datadog.ParameterToString(variantId, "")))

	localVarHeaderParams := make(map[string]string)
	localVarHeaderParams["User-Agent"] = userAgent
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	if optionalParams.CreationSource != nil {
		localVarQueryParams.Add("creation_source", datadog.ParameterToString(*optionalParams.CreationSource, ""))
	}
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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 409 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
			return localVarHTTPResponse, newErr
		}
		if localVarHTTPResponse.StatusCode == 429 {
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

// DisableFeatureFlagEnvironment Disable a feature flag in an environment.
// Disables a feature flag in a specific environment.
//
// When backend approvals are enabled and this change requires approval, callers without
// the Feature Flag Approvals Override permission receive `201 Created` with a persisted
// suggestion, in the same format as the `GetFlagSuggestion` response. The change is not
// applied until the suggestion is approved and applied.
// Use the returned suggestion ID with `GetFlagSuggestion`, `ApproveFlagSuggestion`,
// `RejectFlagSuggestion`, or `DeleteFlagSuggestion`.
//
// While backend approvals are enabled, a conflicting suggestion that is pending, or approved but
// not yet applied, returns `409 Conflict` without applying the change, including for callers with
// override permission or when approval is no longer required.
func (a *FeatureFlagsApi) DisableFeatureFlagEnvironment(ctx _context.Context, featureFlagId uuid.UUID, environmentId uuid.UUID) (*_nethttp.Response, error) {
	var (
		localVarHTTPMethod = _nethttp.MethodPost
		localVarPostBody   interface{}
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.DisableFeatureFlagEnvironment", operationServers)
	if err != nil {
		return nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/{feature_flag_id}/environments/{environment_id}/disable"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{feature_flag_id}", _neturl.PathEscape(datadog.ParameterToString(featureFlagId, "")))
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{environment_id}", _neturl.PathEscape(datadog.ParameterToString(environmentId, "")))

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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 409 || localVarHTTPResponse.StatusCode == 429 {
			var v JSONAPIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
			return localVarHTTPResponse, newErr
		}
		if localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 {
			var v APIErrorResponse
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

// EnableFeatureFlagEnvironment Enable a feature flag in an environment.
// Enables a feature flag in a specific environment.
//
// When backend approvals are enabled and this change requires approval, callers without
// the Feature Flag Approvals Override permission receive `201 Created` with a persisted
// suggestion, in the same format as the `GetFlagSuggestion` response. The change is not
// applied until the suggestion is approved and applied.
// Use the returned suggestion ID with `GetFlagSuggestion`, `ApproveFlagSuggestion`,
// `RejectFlagSuggestion`, or `DeleteFlagSuggestion`.
//
// While backend approvals are enabled, a conflicting suggestion that is pending, or approved but
// not yet applied, returns `409 Conflict` without applying the change, including for callers with
// override permission or when approval is no longer required.
func (a *FeatureFlagsApi) EnableFeatureFlagEnvironment(ctx _context.Context, featureFlagId uuid.UUID, environmentId uuid.UUID) (*_nethttp.Response, error) {
	var (
		localVarHTTPMethod = _nethttp.MethodPost
		localVarPostBody   interface{}
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.EnableFeatureFlagEnvironment", operationServers)
	if err != nil {
		return nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/{feature_flag_id}/environments/{environment_id}/enable"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{feature_flag_id}", _neturl.PathEscape(datadog.ParameterToString(featureFlagId, "")))
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{environment_id}", _neturl.PathEscape(datadog.ParameterToString(environmentId, "")))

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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 409 || localVarHTTPResponse.StatusCode == 429 {
			var v JSONAPIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
			return localVarHTTPResponse, newErr
		}
		if localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 {
			var v APIErrorResponse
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

// ExportFeatureFlagHistoryOptionalParameters holds optional parameters for ExportFeatureFlagHistory.
type ExportFeatureFlagHistoryOptionalParameters struct {
	StartDate               *time.Time
	EndDate                 *time.Time
	Teams                   *[]string
	Tags                    *[]string
	FeatureFlagId           *uuid.UUID
	EnvironmentId           *uuid.UUID
	IncludeSuggestionEvents *bool
}

// NewExportFeatureFlagHistoryOptionalParameters creates an empty struct for parameters.
func NewExportFeatureFlagHistoryOptionalParameters() *ExportFeatureFlagHistoryOptionalParameters {
	this := ExportFeatureFlagHistoryOptionalParameters{}
	return &this
}

// WithStartDate sets the corresponding parameter name and returns the struct.
func (r *ExportFeatureFlagHistoryOptionalParameters) WithStartDate(startDate time.Time) *ExportFeatureFlagHistoryOptionalParameters {
	r.StartDate = &startDate
	return r
}

// WithEndDate sets the corresponding parameter name and returns the struct.
func (r *ExportFeatureFlagHistoryOptionalParameters) WithEndDate(endDate time.Time) *ExportFeatureFlagHistoryOptionalParameters {
	r.EndDate = &endDate
	return r
}

// WithTeams sets the corresponding parameter name and returns the struct.
func (r *ExportFeatureFlagHistoryOptionalParameters) WithTeams(teams []string) *ExportFeatureFlagHistoryOptionalParameters {
	r.Teams = &teams
	return r
}

// WithTags sets the corresponding parameter name and returns the struct.
func (r *ExportFeatureFlagHistoryOptionalParameters) WithTags(tags []string) *ExportFeatureFlagHistoryOptionalParameters {
	r.Tags = &tags
	return r
}

// WithFeatureFlagId sets the corresponding parameter name and returns the struct.
func (r *ExportFeatureFlagHistoryOptionalParameters) WithFeatureFlagId(featureFlagId uuid.UUID) *ExportFeatureFlagHistoryOptionalParameters {
	r.FeatureFlagId = &featureFlagId
	return r
}

// WithEnvironmentId sets the corresponding parameter name and returns the struct.
func (r *ExportFeatureFlagHistoryOptionalParameters) WithEnvironmentId(environmentId uuid.UUID) *ExportFeatureFlagHistoryOptionalParameters {
	r.EnvironmentId = &environmentId
	return r
}

// WithIncludeSuggestionEvents sets the corresponding parameter name and returns the struct.
func (r *ExportFeatureFlagHistoryOptionalParameters) WithIncludeSuggestionEvents(includeSuggestionEvents bool) *ExportFeatureFlagHistoryOptionalParameters {
	r.IncludeSuggestionEvents = &includeSuggestionEvents
	return r
}

// ExportFeatureFlagHistory Export feature flag change history.
// Exports the organization's feature flag change events as a CSV file, newest first, without pagination.
// It accepts the same filters as the List feature flag change history endpoint, and its columns match the CSV export on the flag history page:
// Flag Version, Flag Name, Flag Key, Flag UUID, Action, User Name, User Email, User Type, Environment, and Timestamp.
//
// If an export fails before the file starts, the response is a JSON:API error. Large exports stream as they are read.
// If an export fails after streaming starts, the connection closes before the file ends, so the download fails instead of
// returning a file with missing rows. An export must finish within the 60-second request timeout. If an export times out,
// narrow the date range.
func (a *FeatureFlagsApi) ExportFeatureFlagHistory(ctx _context.Context, o ...ExportFeatureFlagHistoryOptionalParameters) (string, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue string
		optionalParams      ExportFeatureFlagHistoryOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, datadog.ReportError("only one argument of type ExportFeatureFlagHistoryOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.ExportFeatureFlagHistory", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/history/export"

	localVarHeaderParams := make(map[string]string)
	localVarHeaderParams["User-Agent"] = userAgent
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	if optionalParams.StartDate != nil {
		localVarQueryParams.Add("start_date", datadog.ParameterToString(*optionalParams.StartDate, ""))
	}
	if optionalParams.EndDate != nil {
		localVarQueryParams.Add("end_date", datadog.ParameterToString(*optionalParams.EndDate, ""))
	}
	if optionalParams.Teams != nil {
		t := *optionalParams.Teams
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("teams", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("teams", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.Tags != nil {
		t := *optionalParams.Tags
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("tags", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("tags", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FeatureFlagId != nil {
		localVarQueryParams.Add("feature_flag_id", datadog.ParameterToString(*optionalParams.FeatureFlagId, ""))
	}
	if optionalParams.EnvironmentId != nil {
		localVarQueryParams.Add("environment_id", datadog.ParameterToString(*optionalParams.EnvironmentId, ""))
	}
	if optionalParams.IncludeSuggestionEvents != nil {
		localVarQueryParams.Add("include_suggestion_events", datadog.ParameterToString(*optionalParams.IncludeSuggestionEvents, ""))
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

// GetFeatureFlag Get a feature flag.
// Returns the details of a specific feature flag
// including variants and environment status.
func (a *FeatureFlagsApi) GetFeatureFlag(ctx _context.Context, featureFlagId uuid.UUID) (FeatureFlagResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue FeatureFlagResponse
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.GetFeatureFlag", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/{feature_flag_id}"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{feature_flag_id}", _neturl.PathEscape(datadog.ParameterToString(featureFlagId, "")))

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
		if localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 {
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

// GetFeatureFlagsEnvironment Get an environment.
// Returns the details of a specific environment.
func (a *FeatureFlagsApi) GetFeatureFlagsEnvironment(ctx _context.Context, environmentId uuid.UUID) (EnvironmentResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue EnvironmentResponse
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.GetFeatureFlagsEnvironment", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/environments/{environment_id}"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{environment_id}", _neturl.PathEscape(datadog.ParameterToString(environmentId, "")))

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
		if localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 {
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

// GetFlagSuggestion Get a flag change suggestion.
// Returns a feature flag change suggestion by ID. Use `lifecycle_status` to distinguish
// pending, approved, applied, rejected, and discarded suggestions. An approved suggestion
// has not yet been applied; an applied suggestion has changed the flag.
func (a *FeatureFlagsApi) GetFlagSuggestion(ctx _context.Context, suggestionId uuid.UUID) (FeatureFlagSuggestionResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue FeatureFlagSuggestionResponse
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.GetFlagSuggestion", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/suggestions/{suggestion_id}"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{suggestion_id}", _neturl.PathEscape(datadog.ParameterToString(suggestionId, "")))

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
			var v FeatureFlagForbiddenResponse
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

// GetSavedFilter Get a saved filter.
// Returns a saved filter by ID, including its full targeting rules, conditions, and values.
// Supports both saved lists and saved rules. Targeting rules are combined with OR,
// and conditions within each rule are combined with AND.
// Returns the stored filter definition rather than evaluating it against users or organizations.
// Archived filters can be retrieved. Filters that are deleted or belong to another organization return a not found error.
func (a *FeatureFlagsApi) GetSavedFilter(ctx _context.Context, savedFilterId uuid.UUID) (SavedFilterResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue SavedFilterResponse
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.GetSavedFilter", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/saved-filters/{saved_filter_id}"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{saved_filter_id}", _neturl.PathEscape(datadog.ParameterToString(savedFilterId, "")))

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

// ListFeatureFlagHistoryOptionalParameters holds optional parameters for ListFeatureFlagHistory.
type ListFeatureFlagHistoryOptionalParameters struct {
	StartDate               *time.Time
	EndDate                 *time.Time
	Teams                   *[]string
	Tags                    *[]string
	FeatureFlagId           *uuid.UUID
	EnvironmentId           *uuid.UUID
	IncludeSuggestionEvents *bool
	PageLimit               *int64
	PageOffset              *int64
}

// NewListFeatureFlagHistoryOptionalParameters creates an empty struct for parameters.
func NewListFeatureFlagHistoryOptionalParameters() *ListFeatureFlagHistoryOptionalParameters {
	this := ListFeatureFlagHistoryOptionalParameters{}
	return &this
}

// WithStartDate sets the corresponding parameter name and returns the struct.
func (r *ListFeatureFlagHistoryOptionalParameters) WithStartDate(startDate time.Time) *ListFeatureFlagHistoryOptionalParameters {
	r.StartDate = &startDate
	return r
}

// WithEndDate sets the corresponding parameter name and returns the struct.
func (r *ListFeatureFlagHistoryOptionalParameters) WithEndDate(endDate time.Time) *ListFeatureFlagHistoryOptionalParameters {
	r.EndDate = &endDate
	return r
}

// WithTeams sets the corresponding parameter name and returns the struct.
func (r *ListFeatureFlagHistoryOptionalParameters) WithTeams(teams []string) *ListFeatureFlagHistoryOptionalParameters {
	r.Teams = &teams
	return r
}

// WithTags sets the corresponding parameter name and returns the struct.
func (r *ListFeatureFlagHistoryOptionalParameters) WithTags(tags []string) *ListFeatureFlagHistoryOptionalParameters {
	r.Tags = &tags
	return r
}

// WithFeatureFlagId sets the corresponding parameter name and returns the struct.
func (r *ListFeatureFlagHistoryOptionalParameters) WithFeatureFlagId(featureFlagId uuid.UUID) *ListFeatureFlagHistoryOptionalParameters {
	r.FeatureFlagId = &featureFlagId
	return r
}

// WithEnvironmentId sets the corresponding parameter name and returns the struct.
func (r *ListFeatureFlagHistoryOptionalParameters) WithEnvironmentId(environmentId uuid.UUID) *ListFeatureFlagHistoryOptionalParameters {
	r.EnvironmentId = &environmentId
	return r
}

// WithIncludeSuggestionEvents sets the corresponding parameter name and returns the struct.
func (r *ListFeatureFlagHistoryOptionalParameters) WithIncludeSuggestionEvents(includeSuggestionEvents bool) *ListFeatureFlagHistoryOptionalParameters {
	r.IncludeSuggestionEvents = &includeSuggestionEvents
	return r
}

// WithPageLimit sets the corresponding parameter name and returns the struct.
func (r *ListFeatureFlagHistoryOptionalParameters) WithPageLimit(pageLimit int64) *ListFeatureFlagHistoryOptionalParameters {
	r.PageLimit = &pageLimit
	return r
}

// WithPageOffset sets the corresponding parameter name and returns the struct.
func (r *ListFeatureFlagHistoryOptionalParameters) WithPageOffset(pageOffset int64) *ListFeatureFlagHistoryOptionalParameters {
	r.PageOffset = &pageOffset
	return r
}

// ListFeatureFlagHistory List feature flag change history.
// Returns the organization's feature flag change events, newest first.
// Each event includes a readable description of the change.
// All filters are optional, and events must match every filter you set. Without a date range, the whole history is listed.
// Results are paginated with `page[limit]` and `page[offset]`; follow `links.next` to read further back.
func (a *FeatureFlagsApi) ListFeatureFlagHistory(ctx _context.Context, o ...ListFeatureFlagHistoryOptionalParameters) (ListFeatureFlagHistoryResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue ListFeatureFlagHistoryResponse
		optionalParams      ListFeatureFlagHistoryOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, datadog.ReportError("only one argument of type ListFeatureFlagHistoryOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.ListFeatureFlagHistory", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/history"

	localVarHeaderParams := make(map[string]string)
	localVarHeaderParams["User-Agent"] = userAgent
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	if optionalParams.StartDate != nil {
		localVarQueryParams.Add("start_date", datadog.ParameterToString(*optionalParams.StartDate, ""))
	}
	if optionalParams.EndDate != nil {
		localVarQueryParams.Add("end_date", datadog.ParameterToString(*optionalParams.EndDate, ""))
	}
	if optionalParams.Teams != nil {
		t := *optionalParams.Teams
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("teams", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("teams", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.Tags != nil {
		t := *optionalParams.Tags
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("tags", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("tags", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FeatureFlagId != nil {
		localVarQueryParams.Add("feature_flag_id", datadog.ParameterToString(*optionalParams.FeatureFlagId, ""))
	}
	if optionalParams.EnvironmentId != nil {
		localVarQueryParams.Add("environment_id", datadog.ParameterToString(*optionalParams.EnvironmentId, ""))
	}
	if optionalParams.IncludeSuggestionEvents != nil {
		localVarQueryParams.Add("include_suggestion_events", datadog.ParameterToString(*optionalParams.IncludeSuggestionEvents, ""))
	}
	if optionalParams.PageLimit != nil {
		localVarQueryParams.Add("page[limit]", datadog.ParameterToString(*optionalParams.PageLimit, ""))
	}
	if optionalParams.PageOffset != nil {
		localVarQueryParams.Add("page[offset]", datadog.ParameterToString(*optionalParams.PageOffset, ""))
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

// ListFeatureFlagsOptionalParameters holds optional parameters for ListFeatureFlags.
type ListFeatureFlagsOptionalParameters struct {
	Key                 *string
	IsArchived          *bool
	Limit               *int64
	Offset              *int64
	Tags                *[]string
	Teams               *[]string
	ProductionStatus    *[]FeatureFlagProductionStatus
	DistributionChannel *FeatureFlagDistributionChannel
	Search              *string
	ValueType           *[]ValueType
	CreatedBy           *[]uuid.UUID
	FlagIds             *[]uuid.UUID
	StalenessStatus     *FeatureFlagStalenessStatus
	SavedFilterId       *uuid.UUID
	Sort                *string
	PageLimit           *int64
	PageOffset          *int64
}

// NewListFeatureFlagsOptionalParameters creates an empty struct for parameters.
func NewListFeatureFlagsOptionalParameters() *ListFeatureFlagsOptionalParameters {
	this := ListFeatureFlagsOptionalParameters{}
	return &this
}

// WithKey sets the corresponding parameter name and returns the struct.
func (r *ListFeatureFlagsOptionalParameters) WithKey(key string) *ListFeatureFlagsOptionalParameters {
	r.Key = &key
	return r
}

// WithIsArchived sets the corresponding parameter name and returns the struct.
func (r *ListFeatureFlagsOptionalParameters) WithIsArchived(isArchived bool) *ListFeatureFlagsOptionalParameters {
	r.IsArchived = &isArchived
	return r
}

// WithLimit sets the corresponding parameter name and returns the struct.
func (r *ListFeatureFlagsOptionalParameters) WithLimit(limit int64) *ListFeatureFlagsOptionalParameters {
	r.Limit = &limit
	return r
}

// WithOffset sets the corresponding parameter name and returns the struct.
func (r *ListFeatureFlagsOptionalParameters) WithOffset(offset int64) *ListFeatureFlagsOptionalParameters {
	r.Offset = &offset
	return r
}

// WithTags sets the corresponding parameter name and returns the struct.
func (r *ListFeatureFlagsOptionalParameters) WithTags(tags []string) *ListFeatureFlagsOptionalParameters {
	r.Tags = &tags
	return r
}

// WithTeams sets the corresponding parameter name and returns the struct.
func (r *ListFeatureFlagsOptionalParameters) WithTeams(teams []string) *ListFeatureFlagsOptionalParameters {
	r.Teams = &teams
	return r
}

// WithProductionStatus sets the corresponding parameter name and returns the struct.
func (r *ListFeatureFlagsOptionalParameters) WithProductionStatus(productionStatus []FeatureFlagProductionStatus) *ListFeatureFlagsOptionalParameters {
	r.ProductionStatus = &productionStatus
	return r
}

// WithDistributionChannel sets the corresponding parameter name and returns the struct.
func (r *ListFeatureFlagsOptionalParameters) WithDistributionChannel(distributionChannel FeatureFlagDistributionChannel) *ListFeatureFlagsOptionalParameters {
	r.DistributionChannel = &distributionChannel
	return r
}

// WithSearch sets the corresponding parameter name and returns the struct.
func (r *ListFeatureFlagsOptionalParameters) WithSearch(search string) *ListFeatureFlagsOptionalParameters {
	r.Search = &search
	return r
}

// WithValueType sets the corresponding parameter name and returns the struct.
func (r *ListFeatureFlagsOptionalParameters) WithValueType(valueType []ValueType) *ListFeatureFlagsOptionalParameters {
	r.ValueType = &valueType
	return r
}

// WithCreatedBy sets the corresponding parameter name and returns the struct.
func (r *ListFeatureFlagsOptionalParameters) WithCreatedBy(createdBy []uuid.UUID) *ListFeatureFlagsOptionalParameters {
	r.CreatedBy = &createdBy
	return r
}

// WithFlagIds sets the corresponding parameter name and returns the struct.
func (r *ListFeatureFlagsOptionalParameters) WithFlagIds(flagIds []uuid.UUID) *ListFeatureFlagsOptionalParameters {
	r.FlagIds = &flagIds
	return r
}

// WithStalenessStatus sets the corresponding parameter name and returns the struct.
func (r *ListFeatureFlagsOptionalParameters) WithStalenessStatus(stalenessStatus FeatureFlagStalenessStatus) *ListFeatureFlagsOptionalParameters {
	r.StalenessStatus = &stalenessStatus
	return r
}

// WithSavedFilterId sets the corresponding parameter name and returns the struct.
func (r *ListFeatureFlagsOptionalParameters) WithSavedFilterId(savedFilterId uuid.UUID) *ListFeatureFlagsOptionalParameters {
	r.SavedFilterId = &savedFilterId
	return r
}

// WithSort sets the corresponding parameter name and returns the struct.
func (r *ListFeatureFlagsOptionalParameters) WithSort(sort string) *ListFeatureFlagsOptionalParameters {
	r.Sort = &sort
	return r
}

// WithPageLimit sets the corresponding parameter name and returns the struct.
func (r *ListFeatureFlagsOptionalParameters) WithPageLimit(pageLimit int64) *ListFeatureFlagsOptionalParameters {
	r.PageLimit = &pageLimit
	return r
}

// WithPageOffset sets the corresponding parameter name and returns the struct.
func (r *ListFeatureFlagsOptionalParameters) WithPageOffset(pageOffset int64) *ListFeatureFlagsOptionalParameters {
	r.PageOffset = &pageOffset
	return r
}

// ListFeatureFlags List feature flags.
// Returns a paginated list of feature flags for the organization.
// Supports filtering by key, tags, teams, SDK availability, production status, and other flag properties.
// Use `page[limit]` and `page[offset]` to paginate, or follow the `next` link in the response.
func (a *FeatureFlagsApi) ListFeatureFlags(ctx _context.Context, o ...ListFeatureFlagsOptionalParameters) (ListFeatureFlagsResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue ListFeatureFlagsResponse
		optionalParams      ListFeatureFlagsOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, datadog.ReportError("only one argument of type ListFeatureFlagsOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.ListFeatureFlags", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags"

	localVarHeaderParams := make(map[string]string)
	localVarHeaderParams["User-Agent"] = userAgent
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	if optionalParams.Key != nil {
		localVarQueryParams.Add("key", datadog.ParameterToString(*optionalParams.Key, ""))
	}
	if optionalParams.IsArchived != nil {
		localVarQueryParams.Add("is_archived", datadog.ParameterToString(*optionalParams.IsArchived, ""))
	}
	if optionalParams.Limit != nil {
		localVarQueryParams.Add("limit", datadog.ParameterToString(*optionalParams.Limit, ""))
	}
	if optionalParams.Offset != nil {
		localVarQueryParams.Add("offset", datadog.ParameterToString(*optionalParams.Offset, ""))
	}
	if optionalParams.Tags != nil {
		t := *optionalParams.Tags
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("tags", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("tags", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.Teams != nil {
		t := *optionalParams.Teams
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("teams", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("teams", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.ProductionStatus != nil {
		t := *optionalParams.ProductionStatus
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("production_status", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("production_status", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.DistributionChannel != nil {
		localVarQueryParams.Add("distribution_channel", datadog.ParameterToString(*optionalParams.DistributionChannel, ""))
	}
	if optionalParams.Search != nil {
		localVarQueryParams.Add("search", datadog.ParameterToString(*optionalParams.Search, ""))
	}
	if optionalParams.ValueType != nil {
		t := *optionalParams.ValueType
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("value_type", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("value_type", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.CreatedBy != nil {
		t := *optionalParams.CreatedBy
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("created_by", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("created_by", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.FlagIds != nil {
		t := *optionalParams.FlagIds
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("flag_ids", datadog.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("flag_ids", datadog.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.StalenessStatus != nil {
		localVarQueryParams.Add("staleness_status", datadog.ParameterToString(*optionalParams.StalenessStatus, ""))
	}
	if optionalParams.SavedFilterId != nil {
		localVarQueryParams.Add("saved_filter_id", datadog.ParameterToString(*optionalParams.SavedFilterId, ""))
	}
	if optionalParams.Sort != nil {
		localVarQueryParams.Add("sort", datadog.ParameterToString(*optionalParams.Sort, ""))
	}
	if optionalParams.PageLimit != nil {
		localVarQueryParams.Add("page[limit]", datadog.ParameterToString(*optionalParams.PageLimit, ""))
	}
	if optionalParams.PageOffset != nil {
		localVarQueryParams.Add("page[offset]", datadog.ParameterToString(*optionalParams.PageOffset, ""))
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

// ListFeatureFlagsEnvironmentsOptionalParameters holds optional parameters for ListFeatureFlagsEnvironments.
type ListFeatureFlagsEnvironmentsOptionalParameters struct {
	Name   *string
	Key    *string
	DdEnv  *string
	Limit  *int64
	Offset *int64
}

// NewListFeatureFlagsEnvironmentsOptionalParameters creates an empty struct for parameters.
func NewListFeatureFlagsEnvironmentsOptionalParameters() *ListFeatureFlagsEnvironmentsOptionalParameters {
	this := ListFeatureFlagsEnvironmentsOptionalParameters{}
	return &this
}

// WithName sets the corresponding parameter name and returns the struct.
func (r *ListFeatureFlagsEnvironmentsOptionalParameters) WithName(name string) *ListFeatureFlagsEnvironmentsOptionalParameters {
	r.Name = &name
	return r
}

// WithKey sets the corresponding parameter name and returns the struct.
func (r *ListFeatureFlagsEnvironmentsOptionalParameters) WithKey(key string) *ListFeatureFlagsEnvironmentsOptionalParameters {
	r.Key = &key
	return r
}

// WithDdEnv sets the corresponding parameter name and returns the struct.
func (r *ListFeatureFlagsEnvironmentsOptionalParameters) WithDdEnv(ddEnv string) *ListFeatureFlagsEnvironmentsOptionalParameters {
	r.DdEnv = &ddEnv
	return r
}

// WithLimit sets the corresponding parameter name and returns the struct.
func (r *ListFeatureFlagsEnvironmentsOptionalParameters) WithLimit(limit int64) *ListFeatureFlagsEnvironmentsOptionalParameters {
	r.Limit = &limit
	return r
}

// WithOffset sets the corresponding parameter name and returns the struct.
func (r *ListFeatureFlagsEnvironmentsOptionalParameters) WithOffset(offset int64) *ListFeatureFlagsEnvironmentsOptionalParameters {
	r.Offset = &offset
	return r
}

// ListFeatureFlagsEnvironments List environments.
// Returns a list of environments for the organization.
// Use `dd_env` to filter by an exact DD_ENV value in an environment's `queries` list.
func (a *FeatureFlagsApi) ListFeatureFlagsEnvironments(ctx _context.Context, o ...ListFeatureFlagsEnvironmentsOptionalParameters) (ListEnvironmentsResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue ListEnvironmentsResponse
		optionalParams      ListFeatureFlagsEnvironmentsOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, datadog.ReportError("only one argument of type ListFeatureFlagsEnvironmentsOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.ListFeatureFlagsEnvironments", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/environments"

	localVarHeaderParams := make(map[string]string)
	localVarHeaderParams["User-Agent"] = userAgent
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	if optionalParams.Name != nil {
		localVarQueryParams.Add("name", datadog.ParameterToString(*optionalParams.Name, ""))
	}
	if optionalParams.Key != nil {
		localVarQueryParams.Add("key", datadog.ParameterToString(*optionalParams.Key, ""))
	}
	if optionalParams.DdEnv != nil {
		localVarQueryParams.Add("dd_env", datadog.ParameterToString(*optionalParams.DdEnv, ""))
	}
	if optionalParams.Limit != nil {
		localVarQueryParams.Add("limit", datadog.ParameterToString(*optionalParams.Limit, ""))
	}
	if optionalParams.Offset != nil {
		localVarQueryParams.Add("offset", datadog.ParameterToString(*optionalParams.Offset, ""))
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
		if localVarHTTPResponse.StatusCode == 403 {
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

// ListSavedFiltersOptionalParameters holds optional parameters for ListSavedFilters.
type ListSavedFiltersOptionalParameters struct {
	Search          *string
	Offset          *int64
	IncludeArchived *bool
	IncludeRules    *bool
}

// NewListSavedFiltersOptionalParameters creates an empty struct for parameters.
func NewListSavedFiltersOptionalParameters() *ListSavedFiltersOptionalParameters {
	this := ListSavedFiltersOptionalParameters{}
	return &this
}

// WithSearch sets the corresponding parameter name and returns the struct.
func (r *ListSavedFiltersOptionalParameters) WithSearch(search string) *ListSavedFiltersOptionalParameters {
	r.Search = &search
	return r
}

// WithOffset sets the corresponding parameter name and returns the struct.
func (r *ListSavedFiltersOptionalParameters) WithOffset(offset int64) *ListSavedFiltersOptionalParameters {
	r.Offset = &offset
	return r
}

// WithIncludeArchived sets the corresponding parameter name and returns the struct.
func (r *ListSavedFiltersOptionalParameters) WithIncludeArchived(includeArchived bool) *ListSavedFiltersOptionalParameters {
	r.IncludeArchived = &includeArchived
	return r
}

// WithIncludeRules sets the corresponding parameter name and returns the struct.
func (r *ListSavedFiltersOptionalParameters) WithIncludeRules(includeRules bool) *ListSavedFiltersOptionalParameters {
	r.IncludeRules = &includeRules
	return r
}

// ListSavedFilters List saved filters.
// Returns a page of saved filters for the organization, each with the number of feature flags that reference it.
// Page size is fixed at 50; paginate by stepping `offset`. The `meta.total` field carries the full count.
// Each item includes `migration_metadata` when present, which lets a migration tool match filters against its
// source system without fetching each one individually.
func (a *FeatureFlagsApi) ListSavedFilters(ctx _context.Context, o ...ListSavedFiltersOptionalParameters) (SavedFiltersListResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue SavedFiltersListResponse
		optionalParams      ListSavedFiltersOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, datadog.ReportError("only one argument of type ListSavedFiltersOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.ListSavedFilters", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/saved-filters"

	localVarHeaderParams := make(map[string]string)
	localVarHeaderParams["User-Agent"] = userAgent
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	if optionalParams.Search != nil {
		localVarQueryParams.Add("search", datadog.ParameterToString(*optionalParams.Search, ""))
	}
	if optionalParams.Offset != nil {
		localVarQueryParams.Add("offset", datadog.ParameterToString(*optionalParams.Offset, ""))
	}
	if optionalParams.IncludeArchived != nil {
		localVarQueryParams.Add("include_archived", datadog.ParameterToString(*optionalParams.IncludeArchived, ""))
	}
	if optionalParams.IncludeRules != nil {
		localVarQueryParams.Add("include_rules", datadog.ParameterToString(*optionalParams.IncludeRules, ""))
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

// PauseExposureSchedule Pause a progressive rollout.
// Pauses a progressive rollout while preserving rollout state.
func (a *FeatureFlagsApi) PauseExposureSchedule(ctx _context.Context, exposureScheduleId uuid.UUID) (AllocationExposureScheduleResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPost
		localVarPostBody    interface{}
		localVarReturnValue AllocationExposureScheduleResponse
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.PauseExposureSchedule", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/exposure-schedules/{exposure_schedule_id}/pause"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{exposure_schedule_id}", _neturl.PathEscape(datadog.ParameterToString(exposureScheduleId, "")))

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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 409 {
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

// RejectFlagSuggestion Reject a flag change suggestion.
// Rejects a pending feature flag change suggestion without applying the change. Requires
// editor access to the flag or the Feature Flag Approvals Override permission. Rejecting
// an already rejected suggestion succeeds. Approved, applied, or discarded suggestions
// return `409 Conflict`.
func (a *FeatureFlagsApi) RejectFlagSuggestion(ctx _context.Context, suggestionId uuid.UUID, body RejectFlagSuggestionRequest) (FeatureFlagSuggestionResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPost
		localVarPostBody    interface{}
		localVarReturnValue FeatureFlagSuggestionResponse
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.RejectFlagSuggestion", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/suggestions/{suggestion_id}/reject"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{suggestion_id}", _neturl.PathEscape(datadog.ParameterToString(suggestionId, "")))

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
			var v FeatureFlagForbiddenResponse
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

// ResumeExposureSchedule Resume a progressive rollout.
// Resumes progression for a previously paused progressive rollout.
func (a *FeatureFlagsApi) ResumeExposureSchedule(ctx _context.Context, exposureScheduleId uuid.UUID) (AllocationExposureScheduleResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPost
		localVarPostBody    interface{}
		localVarReturnValue AllocationExposureScheduleResponse
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.ResumeExposureSchedule", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/exposure-schedules/{exposure_schedule_id}/resume"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{exposure_schedule_id}", _neturl.PathEscape(datadog.ParameterToString(exposureScheduleId, "")))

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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 409 {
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

// StartExposureSchedule Start a progressive rollout.
// Starts a progressive rollout and begins progression.
func (a *FeatureFlagsApi) StartExposureSchedule(ctx _context.Context, exposureScheduleId uuid.UUID) (AllocationExposureScheduleResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPost
		localVarPostBody    interface{}
		localVarReturnValue AllocationExposureScheduleResponse
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.StartExposureSchedule", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/exposure-schedules/{exposure_schedule_id}/start"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{exposure_schedule_id}", _neturl.PathEscape(datadog.ParameterToString(exposureScheduleId, "")))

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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 409 {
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

// StopExposureSchedule Stop a progressive rollout.
// Stops a progressive rollout and marks it as aborted.
func (a *FeatureFlagsApi) StopExposureSchedule(ctx _context.Context, exposureScheduleId uuid.UUID) (AllocationExposureScheduleResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPost
		localVarPostBody    interface{}
		localVarReturnValue AllocationExposureScheduleResponse
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.StopExposureSchedule", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/exposure-schedules/{exposure_schedule_id}/stop"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{exposure_schedule_id}", _neturl.PathEscape(datadog.ParameterToString(exposureScheduleId, "")))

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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 409 {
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

// UnarchiveFeatureFlagOptionalParameters holds optional parameters for UnarchiveFeatureFlag.
type UnarchiveFeatureFlagOptionalParameters struct {
	CreationSource *FeatureFlagCreationSource
}

// NewUnarchiveFeatureFlagOptionalParameters creates an empty struct for parameters.
func NewUnarchiveFeatureFlagOptionalParameters() *UnarchiveFeatureFlagOptionalParameters {
	this := UnarchiveFeatureFlagOptionalParameters{}
	return &this
}

// WithCreationSource sets the corresponding parameter name and returns the struct.
func (r *UnarchiveFeatureFlagOptionalParameters) WithCreationSource(creationSource FeatureFlagCreationSource) *UnarchiveFeatureFlagOptionalParameters {
	r.CreationSource = &creationSource
	return r
}

// UnarchiveFeatureFlag Unarchive a feature flag.
// Unarchives a previously archived feature flag, making it visible in the main list again.
//
// When backend approvals are enabled and this change requires approval, callers without
// the Feature Flag Approvals Override permission receive `201 Created` with a persisted
// suggestion. The change is not applied until the suggestion is approved and applied.
// Use the returned suggestion ID with `GetFlagSuggestion`, `ApproveFlagSuggestion`,
// `RejectFlagSuggestion`, or `DeleteFlagSuggestion`.
//
// While backend approvals are enabled, a conflicting suggestion that is pending, or approved but
// not yet applied, returns `409 Conflict` without applying the change, including for callers with
// override permission or when approval is no longer required.
//
// If backend approvals are enabled and the flag requires approval, a Terraform-attributed
// unarchive returns 403 instead of creating a suggestion, unless the caller has the Feature Flag
// Approvals Override permission.
func (a *FeatureFlagsApi) UnarchiveFeatureFlag(ctx _context.Context, featureFlagId uuid.UUID, o ...UnarchiveFeatureFlagOptionalParameters) (FeatureFlagResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPost
		localVarPostBody    interface{}
		localVarReturnValue FeatureFlagResponse
		optionalParams      UnarchiveFeatureFlagOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, datadog.ReportError("only one argument of type UnarchiveFeatureFlagOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.UnarchiveFeatureFlag", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/{feature_flag_id}/unarchive"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{feature_flag_id}", _neturl.PathEscape(datadog.ParameterToString(featureFlagId, "")))

	localVarHeaderParams := make(map[string]string)
	localVarHeaderParams["User-Agent"] = userAgent
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	if optionalParams.CreationSource != nil {
		localVarQueryParams.Add("creation_source", datadog.ParameterToString(*optionalParams.CreationSource, ""))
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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
			return localVarReturnValue, localVarHTTPResponse, newErr
		}
		if localVarHTTPResponse.StatusCode == 409 || localVarHTTPResponse.StatusCode == 429 {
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

// UpdateAllocationsForFeatureFlagInEnvironmentOptionalParameters holds optional parameters for UpdateAllocationsForFeatureFlagInEnvironment.
type UpdateAllocationsForFeatureFlagInEnvironmentOptionalParameters struct {
	DefaultVariantKey *string
}

// NewUpdateAllocationsForFeatureFlagInEnvironmentOptionalParameters creates an empty struct for parameters.
func NewUpdateAllocationsForFeatureFlagInEnvironmentOptionalParameters() *UpdateAllocationsForFeatureFlagInEnvironmentOptionalParameters {
	this := UpdateAllocationsForFeatureFlagInEnvironmentOptionalParameters{}
	return &this
}

// WithDefaultVariantKey sets the corresponding parameter name and returns the struct.
func (r *UpdateAllocationsForFeatureFlagInEnvironmentOptionalParameters) WithDefaultVariantKey(defaultVariantKey string) *UpdateAllocationsForFeatureFlagInEnvironmentOptionalParameters {
	r.DefaultVariantKey = &defaultVariantKey
	return r
}

// UpdateAllocationsForFeatureFlagInEnvironment Update targeting rules for a flag.
// Updates targeting rules (allocations) for a feature flag in an environment. This operation
// replaces the existing allocation set with the request payload.
//
// When backend approvals are enabled and this change requires approval, callers without
// the Feature Flag Approvals Override permission receive `201 Created` with a persisted
// suggestion. The change is not applied until the suggestion is approved and applied.
// Use the returned suggestion ID with `GetFlagSuggestion`, `ApproveFlagSuggestion`,
// `RejectFlagSuggestion`, or `DeleteFlagSuggestion`.
//
// While backend approvals are enabled, a conflicting suggestion that is pending, or approved but
// not yet applied, returns `409 Conflict` without applying the change, including for callers with
// override permission or when approval is no longer required.
//
// When approval is required, combining allocation replacement with `default_variant_key`
// returns `400 Bad Request`. Omit that parameter and submit the default variant change
// separately with `CreateFlagSuggestion` using the `DEFAULT_VARIANT` property and the variant ID.
func (a *FeatureFlagsApi) UpdateAllocationsForFeatureFlagInEnvironment(ctx _context.Context, featureFlagId uuid.UUID, environmentId uuid.UUID, body OverwriteAllocationsRequest, o ...UpdateAllocationsForFeatureFlagInEnvironmentOptionalParameters) (ListAllocationsResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPut
		localVarPostBody    interface{}
		localVarReturnValue ListAllocationsResponse
		optionalParams      UpdateAllocationsForFeatureFlagInEnvironmentOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, datadog.ReportError("only one argument of type UpdateAllocationsForFeatureFlagInEnvironmentOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.UpdateAllocationsForFeatureFlagInEnvironment", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/{feature_flag_id}/environments/{environment_id}/allocations"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{feature_flag_id}", _neturl.PathEscape(datadog.ParameterToString(featureFlagId, "")))
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{environment_id}", _neturl.PathEscape(datadog.ParameterToString(environmentId, "")))

	localVarHeaderParams := make(map[string]string)
	localVarHeaderParams["User-Agent"] = userAgent
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	if optionalParams.DefaultVariantKey != nil {
		localVarQueryParams.Add("default_variant_key", datadog.ParameterToString(*optionalParams.DefaultVariantKey, ""))
	}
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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 409 {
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

// UpdateFeatureFlagOptionalParameters holds optional parameters for UpdateFeatureFlag.
type UpdateFeatureFlagOptionalParameters struct {
	CreationSource *FeatureFlagCreationSource
}

// NewUpdateFeatureFlagOptionalParameters creates an empty struct for parameters.
func NewUpdateFeatureFlagOptionalParameters() *UpdateFeatureFlagOptionalParameters {
	this := UpdateFeatureFlagOptionalParameters{}
	return &this
}

// WithCreationSource sets the corresponding parameter name and returns the struct.
func (r *UpdateFeatureFlagOptionalParameters) WithCreationSource(creationSource FeatureFlagCreationSource) *UpdateFeatureFlagOptionalParameters {
	r.CreationSource = &creationSource
	return r
}

// UpdateFeatureFlag Update a feature flag.
// Updates an existing feature flag's metadata, including its name,
// description, distribution channel, and tags. Does not modify targeting rules or allocations.
//
// To change the owning team, update `tags` and include a tag of the form
// `team:<team-handle>` in the array. `tags` is a full replacement of the
// existing tag set (including any `team:` tag), so include every tag you
// want to keep, not just the ones you're adding.
//
// To change the lifecycle, set `staleness_status` to `ACTIVE` (temporary) or `PERMANENT`.
// Either value clears any snooze; omit it to keep the lifecycle. Send `staleness_status` in a
// separate request from `distribution_channel` or `variants`. Do not copy the top-level
// `staleness_status` from a response into the request: that legacy response field is always
// `ACTIVE`, so copying it makes a `PERMANENT` flag temporary.
//
// When backend approvals are enabled and a distribution channel change in a request without
// `variants` requires approval, callers without the Feature Flag Approvals Override permission
// receive `201 Created` with a suggestion instead of an updated flag. No fields in the request
// are applied. The suggestion contains only the distribution channel change. To update other
// fields, such as name, description, JSON schema, and tags, send a separate request without
// `distribution_channel`.
//
// While backend approvals are enabled, a request that includes `distribution_channel` and not
// `variants` returns `409 Conflict` if a distribution channel suggestion for the flag is pending,
// or approved but not yet applied. No fields are applied, including for callers with override
// permission.
//
// When backend approvals are enabled and the flag requires approval, a Terraform-attributed
// update requires the Feature Flag Approvals Override permission, even for a metadata-only edit.
// Without that permission the request returns 403 and creates no suggestion.
//
// Include `variants` to replace the flag's variants in the same transaction as the other changes.
// While backend approvals are enabled, if the flag requires approval and a request with `variants`
// edits or deletes existing variants or changes `distribution_channel`, the request returns 403
// unless the caller has the Feature Flag Approvals Override permission. A 403 response creates no
// suggestion. Otherwise the request returns 409 when a pending suggestion exists for a changed
// `distribution_channel`, or when a variant suggestion is pending and the request edits or deletes
// any existing variant. For non-Terraform requests, adding variants needs no approval and does not
// conflict with pending suggestions, the same as creating a single variant.
func (a *FeatureFlagsApi) UpdateFeatureFlag(ctx _context.Context, featureFlagId uuid.UUID, body UpdateFeatureFlagRequest, o ...UpdateFeatureFlagOptionalParameters) (FeatureFlagResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPut
		localVarPostBody    interface{}
		localVarReturnValue FeatureFlagResponse
		optionalParams      UpdateFeatureFlagOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, datadog.ReportError("only one argument of type UpdateFeatureFlagOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.UpdateFeatureFlag", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/{feature_flag_id}"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{feature_flag_id}", _neturl.PathEscape(datadog.ParameterToString(featureFlagId, "")))

	localVarHeaderParams := make(map[string]string)
	localVarHeaderParams["User-Agent"] = userAgent
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	if optionalParams.CreationSource != nil {
		localVarQueryParams.Add("creation_source", datadog.ParameterToString(*optionalParams.CreationSource, ""))
	}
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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
			return localVarReturnValue, localVarHTTPResponse, newErr
		}
		if localVarHTTPResponse.StatusCode == 409 || localVarHTTPResponse.StatusCode == 429 {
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

// UpdateFeatureFlagApprovals Set the approval requirement for a feature flag.
// Enables or disables the approval requirement for a feature flag. Requires the Feature
// Flag Write permission and contributor or editor access to the flag. Disabling approvals
// also requires the Feature Flag Approvals Override permission, even if approvals are already disabled.
// This operation updates the setting directly and does not create a suggestion. Changing the setting
// returns `409 Conflict` when a pending experiment request or a running approved experiment uses the flag.
func (a *FeatureFlagsApi) UpdateFeatureFlagApprovals(ctx _context.Context, featureFlagId uuid.UUID, body UpdateFeatureFlagApprovalsRequest) (FeatureFlagResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPost
		localVarPostBody    interface{}
		localVarReturnValue FeatureFlagResponse
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.UpdateFeatureFlagApprovals", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/{feature_flag_id}/require-approval"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{feature_flag_id}", _neturl.PathEscape(datadog.ParameterToString(featureFlagId, "")))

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
			var v FeatureFlagForbiddenResponse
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

// UpdateFeatureFlagsEnvironment Update an environment.
// Updates an environment's name, DD_ENV values, and settings.
//
// Every request must include `name` and `queries`, even when changing only subject authorization or evaluation data settings.
// To preserve the current name and DD_ENV values, get the environment first and include those values in the request.
//
// Omitting `is_production` or `require_feature_flag_approval` resets that setting to `false`.
// Include their current values to preserve them. Omitting `observe_full_evaluation_data` preserves its current value. Omitting either subject authorization field preserves its stored value. Set `subject_authorization_oidc_provider_id` to `null` to clear the association while subject authorization is disabled. The following requests return `400 Bad Request`: enabling subject authorization without a provider, an unrecognized `subject_authorization_state` value, a malformed or zero UUID provider ID, or an unregistered provider ID. If the provider registry is unavailable, a new provider ID returns `503 Service Unavailable`. Omitted, cleared, or unchanged provider IDs skip the registry check, including when enabling a retained provider. Saving does not verify provider eligibility or key publication, so a successful save does not mean the environment is ready for assignment requests. Concurrent policy changes return `409 Conflict`; reload the environment and retry.
func (a *FeatureFlagsApi) UpdateFeatureFlagsEnvironment(ctx _context.Context, environmentId uuid.UUID, body UpdateEnvironmentRequest) (EnvironmentResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPut
		localVarPostBody    interface{}
		localVarReturnValue EnvironmentResponse
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.UpdateFeatureFlagsEnvironment", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/environments/{environment_id}"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{environment_id}", _neturl.PathEscape(datadog.ParameterToString(environmentId, "")))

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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
			return localVarReturnValue, localVarHTTPResponse, newErr
		}
		if localVarHTTPResponse.StatusCode == 409 || localVarHTTPResponse.StatusCode == 429 {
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

// UpdateSavedFilterAttributes Patch a saved filter.
// Partially updates a saved filter. Supports both `LIST` and `RULES` filters.
// Supply at least one of `name`, `description`, or `targeting_rules`. Omitted or null fields
// are preserved. Supplying `targeting_rules` replaces the entire collection and propagates
// changes to every feature flag that references the saved filter.
// Metadata-only updates do not require edit permission or approval on those feature flags.
// Rule updates require edit permission on all consumer flags and are rejected when approval
// is required, unless the caller has the `feature_flag_approvals_override` permission.
// The optional `last_updated_at` field detects stale updates. It does not set the update time.
func (a *FeatureFlagsApi) UpdateSavedFilterAttributes(ctx _context.Context, savedFilterId uuid.UUID, body PatchSavedFilterRequest) (SavedFilterResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPatch
		localVarPostBody    interface{}
		localVarReturnValue SavedFilterResponse
	)

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.UpdateSavedFilterAttributes", operationServers)
	if err != nil {
		return localVarReturnValue, nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/saved-filters/{saved_filter_id}"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{saved_filter_id}", _neturl.PathEscape(datadog.ParameterToString(savedFilterId, "")))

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
			var v PatchSavedFilterForbiddenResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
			return localVarReturnValue, localVarHTTPResponse, newErr
		}
		if localVarHTTPResponse.StatusCode == 409 {
			var v PatchSavedFilterConflictResponse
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

// UpdateVariantForFeatureFlagOptionalParameters holds optional parameters for UpdateVariantForFeatureFlag.
type UpdateVariantForFeatureFlagOptionalParameters struct {
	CreationSource *FeatureFlagCreationSource
}

// NewUpdateVariantForFeatureFlagOptionalParameters creates an empty struct for parameters.
func NewUpdateVariantForFeatureFlagOptionalParameters() *UpdateVariantForFeatureFlagOptionalParameters {
	this := UpdateVariantForFeatureFlagOptionalParameters{}
	return &this
}

// WithCreationSource sets the corresponding parameter name and returns the struct.
func (r *UpdateVariantForFeatureFlagOptionalParameters) WithCreationSource(creationSource FeatureFlagCreationSource) *UpdateVariantForFeatureFlagOptionalParameters {
	r.CreationSource = &creationSource
	return r
}

// UpdateVariantForFeatureFlag Update a variant.
// Updates the name and value of an existing variant on a feature flag.
// When backend approvals are enabled and this change requires approval, callers without the Feature Flag Approvals Override permission receive `201 Created` with a persisted suggestion, in the same format as the `GetFlagSuggestion` response. The change is not applied until the suggestion is approved and applied. Use the returned suggestion ID with `GetFlagSuggestion`, `ApproveFlagSuggestion`, `RejectFlagSuggestion`, or `DeleteFlagSuggestion`.
// While backend approvals are enabled, a conflicting suggestion that is pending, or approved but not yet applied, returns `409 Conflict` without applying the change, including for callers with override permission or when approval is no longer required.
func (a *FeatureFlagsApi) UpdateVariantForFeatureFlag(ctx _context.Context, featureFlagId uuid.UUID, variantId uuid.UUID, body UpdateVariantRequest, o ...UpdateVariantForFeatureFlagOptionalParameters) (*_nethttp.Response, error) {
	var (
		localVarHTTPMethod = _nethttp.MethodPut
		localVarPostBody   interface{}
		optionalParams     UpdateVariantForFeatureFlagOptionalParameters
	)

	if len(o) > 1 {
		return nil, datadog.ReportError("only one argument of type UpdateVariantForFeatureFlagOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	localBasePath, err := a.Client.Cfg.ServerURLWithDefaults(ctx, "v2.FeatureFlagsApi.UpdateVariantForFeatureFlag", operationServers)
	if err != nil {
		return nil, datadog.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v2/feature-flags/{feature_flag_id}/variants/{variant_id}"
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{feature_flag_id}", _neturl.PathEscape(datadog.ParameterToString(featureFlagId, "")))
	localVarPath = datadog.ReplacePathParameter(localVarPath, "{variant_id}", _neturl.PathEscape(datadog.ParameterToString(variantId, "")))

	localVarHeaderParams := make(map[string]string)
	localVarHeaderParams["User-Agent"] = userAgent
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	if optionalParams.CreationSource != nil {
		localVarQueryParams.Add("creation_source", datadog.ParameterToString(*optionalParams.CreationSource, ""))
	}
	localVarHeaderParams["Content-Type"] = "application/json"
	localVarHeaderParams["Accept"] = "*/*"

	// body params
	localVarPostBody = &body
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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 409 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
			return localVarHTTPResponse, newErr
		}
		if localVarHTTPResponse.StatusCode == 429 {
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

// NewFeatureFlagsApi Returns NewFeatureFlagsApi.
func NewFeatureFlagsApi(client *datadog.APIClient) *FeatureFlagsApi {
	return &FeatureFlagsApi{
		Client: client,
	}
}
