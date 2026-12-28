// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package oidctoken

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

const (
	audiencePrefix = "datadog/"
	// 9999-12-31T23:59:59Z; bounds exp so its int64 conversion is well defined.
	maxNumericDate = 253402300799
)

// TokenScopeError reports why a workload token was refused before contacting Datadog.
type TokenScopeError struct {
	Reason string
}

func (err *TokenScopeError) Error() string {
	return "workload token is not scoped to Datadog: " + err.Reason
}

type audience []string

func (value *audience) UnmarshalJSON(data []byte) error {
	var single string
	if err := json.Unmarshal(data, &single); err == nil {
		*value = audience{single}
		return nil
	}
	var list []string
	if err := json.Unmarshal(data, &list); err != nil {
		return errors.New("aud is neither a string nor a list of strings")
	}
	*value = list
	return nil
}

type scopeClaims struct {
	Audience audience
	Expiry   *float64
	OrgUUID  string
}

// CheckDatadogScoped requires a token with a single audience that names orgUUID: either datadog/{orgUUID},
// or, for identity providers that cannot issue that audience (such as Microsoft Entra ID), any other audience
// with a matching dd_org_uuid claim. It does not verify the signature.
func CheckDatadogScoped(token, orgUUID string, now time.Time) error {
	claims, err := decodeClaims(token)
	if err != nil {
		return &TokenScopeError{Reason: err.Error()}
	}
	want := audiencePrefix + orgUUID
	// Reasons omit claim and org values because they reach logs and support flares.
	switch {
	case len(claims.Audience) == 0:
		return &TokenScopeError{Reason: "no aud claim"}
	case len(claims.Audience) > 1:
		return &TokenScopeError{Reason: fmt.Sprintf("aud has %d values; only a single audience for the configured org is accepted", len(claims.Audience))}
	case claims.Audience[0] != want && strings.HasPrefix(claims.Audience[0], audiencePrefix):
		return &TokenScopeError{Reason: "aud is a datadog/ audience that does not match the configured org UUID"}
	case claims.Audience[0] != want && claims.OrgUUID == "":
		return &TokenScopeError{Reason: "aud is not a Datadog audience and no dd_org_uuid claim names the org"}
	}
	if claims.OrgUUID != "" && compactUUID(claims.OrgUUID) != compactUUID(orgUUID) {
		return &TokenScopeError{Reason: "dd_org_uuid does not match the configured org UUID"}
	}
	if claims.Expiry == nil {
		return &TokenScopeError{Reason: "no exp claim"}
	}
	if math.Abs(*claims.Expiry) > maxNumericDate {
		return &TokenScopeError{Reason: "exp is out of range"}
	}
	if expiry := time.Unix(int64(*claims.Expiry), 0); !now.Before(expiry) {
		return &TokenScopeError{Reason: "token expired at " + expiry.UTC().Format(time.RFC3339)}
	}
	return nil
}

// compactUUID drops hyphens and case, so a dd_org_uuid in the compact form some identity providers require
// (Oracle Identity Domains reject hyphens in claim values) names the same org, as Datadog accepts it.
func compactUUID(value string) string {
	return strings.ToLower(strings.ReplaceAll(value, "-", ""))
}

func decodeClaims(token string) (*scopeClaims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, errors.New("not a JWT")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, errors.New("JWT payload is not base64url")
	}
	// Claim names are case-sensitive; struct decoding would let "AUD" override "aud".
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(payload, &raw); err != nil {
		return nil, errors.New("JWT payload is not a JSON object")
	}
	var claims scopeClaims
	if value, ok := claim(raw, "aud"); ok {
		if err := json.Unmarshal(value, &claims.Audience); err != nil {
			return nil, err
		}
	}
	if value, ok := claim(raw, "exp"); ok {
		var expiry float64
		if err := json.Unmarshal(value, &expiry); err != nil {
			return nil, errors.New("exp is not a number")
		}
		claims.Expiry = &expiry
	}
	if value, ok := claim(raw, "dd_org_uuid"); ok {
		if err := json.Unmarshal(value, &claims.OrgUUID); err != nil {
			return nil, errors.New("dd_org_uuid is not a string")
		}
	}
	return &claims, nil
}

// claim treats null as absent, since decoding null into a Go value is a silent no-op.
func claim(raw map[string]json.RawMessage, name string) (json.RawMessage, bool) {
	value, ok := raw[name]
	if !ok || bytes.Equal(value, []byte("null")) {
		return nil, false
	}
	return value, true
}
