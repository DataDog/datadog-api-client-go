// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// GitHubCostsIntegrationAccountAuthenticationRequest - Authentication for creating the GitHub Costs integration account. Exactly one method is set.
type GitHubCostsIntegrationAccountAuthenticationRequest struct {
	GitHubCostsIntegrationAccountBearerTokenAuthRequest *GitHubCostsIntegrationAccountBearerTokenAuthRequest

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// GitHubCostsIntegrationAccountBearerTokenAuthRequestAsGitHubCostsIntegrationAccountAuthenticationRequest is a convenience function that returns GitHubCostsIntegrationAccountBearerTokenAuthRequest wrapped in GitHubCostsIntegrationAccountAuthenticationRequest.
func GitHubCostsIntegrationAccountBearerTokenAuthRequestAsGitHubCostsIntegrationAccountAuthenticationRequest(v *GitHubCostsIntegrationAccountBearerTokenAuthRequest) GitHubCostsIntegrationAccountAuthenticationRequest {
	return GitHubCostsIntegrationAccountAuthenticationRequest{GitHubCostsIntegrationAccountBearerTokenAuthRequest: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *GitHubCostsIntegrationAccountAuthenticationRequest) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into GitHubCostsIntegrationAccountBearerTokenAuthRequest
	err = datadog.Unmarshal(data, &obj.GitHubCostsIntegrationAccountBearerTokenAuthRequest)
	if err == nil {
		if obj.GitHubCostsIntegrationAccountBearerTokenAuthRequest != nil && obj.GitHubCostsIntegrationAccountBearerTokenAuthRequest.UnparsedObject == nil {
			jsonGitHubCostsIntegrationAccountBearerTokenAuthRequest, _ := datadog.Marshal(obj.GitHubCostsIntegrationAccountBearerTokenAuthRequest)
			if string(jsonGitHubCostsIntegrationAccountBearerTokenAuthRequest) == "{}" { // empty struct
				obj.GitHubCostsIntegrationAccountBearerTokenAuthRequest = nil
			} else {
				match++
			}
		} else {
			obj.GitHubCostsIntegrationAccountBearerTokenAuthRequest = nil
		}
	} else {
		obj.GitHubCostsIntegrationAccountBearerTokenAuthRequest = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.GitHubCostsIntegrationAccountBearerTokenAuthRequest = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj GitHubCostsIntegrationAccountAuthenticationRequest) MarshalJSON() ([]byte, error) {
	if obj.GitHubCostsIntegrationAccountBearerTokenAuthRequest != nil {
		return datadog.Marshal(&obj.GitHubCostsIntegrationAccountBearerTokenAuthRequest)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *GitHubCostsIntegrationAccountAuthenticationRequest) GetActualInstance() interface{} {
	if obj.GitHubCostsIntegrationAccountBearerTokenAuthRequest != nil {
		return obj.GitHubCostsIntegrationAccountBearerTokenAuthRequest
	}

	// all schemas are nil
	return nil
}
