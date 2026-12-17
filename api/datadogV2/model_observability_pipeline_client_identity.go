// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ObservabilityPipelineClientIdentity - Restricts which clients may connect, based on the identities in their TLS certificate. Checks run during the TLS handshake, after the client certificate chain is validated against `ca_file`, and never relax that validation.
// Requires `verify_certificate: true` and `ca_file`. Set exactly one of `allowlist_file` or `allowlist`.
// When `client_identity` is set, the Worker closes each connection after 300 seconds by default, so that clients removed from the allowlist are disconnected. On `splunk_tcp` sources, `max_connection_duration_secs` overrides this default.
// Requires Observability Pipelines Worker 2.27 or later.
type ObservabilityPipelineClientIdentity struct {
	ObservabilityPipelineClientIdentityWithAllowlistFile   *ObservabilityPipelineClientIdentityWithAllowlistFile
	ObservabilityPipelineClientIdentityWithInlineAllowlist *ObservabilityPipelineClientIdentityWithInlineAllowlist

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// ObservabilityPipelineClientIdentityWithAllowlistFileAsObservabilityPipelineClientIdentity is a convenience function that returns ObservabilityPipelineClientIdentityWithAllowlistFile wrapped in ObservabilityPipelineClientIdentity.
func ObservabilityPipelineClientIdentityWithAllowlistFileAsObservabilityPipelineClientIdentity(v *ObservabilityPipelineClientIdentityWithAllowlistFile) ObservabilityPipelineClientIdentity {
	return ObservabilityPipelineClientIdentity{ObservabilityPipelineClientIdentityWithAllowlistFile: v}
}

// ObservabilityPipelineClientIdentityWithInlineAllowlistAsObservabilityPipelineClientIdentity is a convenience function that returns ObservabilityPipelineClientIdentityWithInlineAllowlist wrapped in ObservabilityPipelineClientIdentity.
func ObservabilityPipelineClientIdentityWithInlineAllowlistAsObservabilityPipelineClientIdentity(v *ObservabilityPipelineClientIdentityWithInlineAllowlist) ObservabilityPipelineClientIdentity {
	return ObservabilityPipelineClientIdentity{ObservabilityPipelineClientIdentityWithInlineAllowlist: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *ObservabilityPipelineClientIdentity) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into ObservabilityPipelineClientIdentityWithAllowlistFile
	err = datadog.Unmarshal(data, &obj.ObservabilityPipelineClientIdentityWithAllowlistFile)
	if err == nil {
		if obj.ObservabilityPipelineClientIdentityWithAllowlistFile != nil && obj.ObservabilityPipelineClientIdentityWithAllowlistFile.UnparsedObject == nil {
			jsonObservabilityPipelineClientIdentityWithAllowlistFile, _ := datadog.Marshal(obj.ObservabilityPipelineClientIdentityWithAllowlistFile)
			if string(jsonObservabilityPipelineClientIdentityWithAllowlistFile) == "{}" { // empty struct
				obj.ObservabilityPipelineClientIdentityWithAllowlistFile = nil
			} else {
				match++
			}
		} else {
			obj.ObservabilityPipelineClientIdentityWithAllowlistFile = nil
		}
	} else {
		obj.ObservabilityPipelineClientIdentityWithAllowlistFile = nil
	}

	// try to unmarshal data into ObservabilityPipelineClientIdentityWithInlineAllowlist
	err = datadog.Unmarshal(data, &obj.ObservabilityPipelineClientIdentityWithInlineAllowlist)
	if err == nil {
		if obj.ObservabilityPipelineClientIdentityWithInlineAllowlist != nil && obj.ObservabilityPipelineClientIdentityWithInlineAllowlist.UnparsedObject == nil {
			jsonObservabilityPipelineClientIdentityWithInlineAllowlist, _ := datadog.Marshal(obj.ObservabilityPipelineClientIdentityWithInlineAllowlist)
			if string(jsonObservabilityPipelineClientIdentityWithInlineAllowlist) == "{}" { // empty struct
				obj.ObservabilityPipelineClientIdentityWithInlineAllowlist = nil
			} else {
				match++
			}
		} else {
			obj.ObservabilityPipelineClientIdentityWithInlineAllowlist = nil
		}
	} else {
		obj.ObservabilityPipelineClientIdentityWithInlineAllowlist = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.ObservabilityPipelineClientIdentityWithAllowlistFile = nil
		obj.ObservabilityPipelineClientIdentityWithInlineAllowlist = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj ObservabilityPipelineClientIdentity) MarshalJSON() ([]byte, error) {
	if obj.ObservabilityPipelineClientIdentityWithAllowlistFile != nil {
		return datadog.Marshal(&obj.ObservabilityPipelineClientIdentityWithAllowlistFile)
	}

	if obj.ObservabilityPipelineClientIdentityWithInlineAllowlist != nil {
		return datadog.Marshal(&obj.ObservabilityPipelineClientIdentityWithInlineAllowlist)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *ObservabilityPipelineClientIdentity) GetActualInstance() interface{} {
	if obj.ObservabilityPipelineClientIdentityWithAllowlistFile != nil {
		return obj.ObservabilityPipelineClientIdentityWithAllowlistFile
	}

	if obj.ObservabilityPipelineClientIdentityWithInlineAllowlist != nil {
		return obj.ObservabilityPipelineClientIdentityWithInlineAllowlist
	}

	// all schemas are nil
	return nil
}
