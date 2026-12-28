// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package credhelperauth

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"
)

const (
	APIVersion        = "credentials.datadoghq.com/v1alpha1"
	KindRequest       = "CredentialRequest"
	KindCredential    = "Credential"
	TokenTypeBearer   = "Bearer"
	StagingSite       = "datad0g.com"
	maxCredentialSize = 1 << 20
)

var (
	orgIDPattern    = regexp.MustCompile(`^[0-9]+$`)
	audiencePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:/-]*$`)
	uuidPattern     = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

// KnownSites are the sites a credential may be requested for and sent to.
var KnownSites = []string{
	"datadoghq.com",
	"us3.datadoghq.com",
	"us5.datadoghq.com",
	"ap1.datadoghq.com",
	"ap2.datadoghq.com",
	"datadoghq.eu",
	"ddog-gov.com",
	"us2.ddog-gov.com",
	StagingSite,
}

// IsKnownSite reports whether site is one of KnownSites.
func IsKnownSite(site string) bool {
	for _, known := range KnownSites {
		if site == known {
			return true
		}
	}
	return false
}

// siteOfHost returns the most specific known site host belongs to, so api.us3.datadoghq.com is us3, not US1.
func siteOfHost(host string) string {
	match := ""
	for _, site := range KnownSites {
		if (host == site || strings.HasSuffix(host, "."+site)) && len(site) > len(match) {
			match = site
		}
	}
	return match
}

// Target is the site and org a credential is for.
type Target struct {
	Site     string `json:"site"`
	OrgID    string `json:"orgID,omitempty"`
	OrgUUID  string `json:"orgUUID"`
	Audience string `json:"audience,omitempty"`
}

func (target Target) describe() string {
	if target.OrgID != "" {
		return target.Site + "/" + target.OrgID
	}
	return target.Site
}

type Request struct {
	APIVersion string      `json:"apiVersion"`
	Kind       string      `json:"kind"`
	Spec       RequestSpec `json:"spec"`
}

type RequestSpec struct {
	Target
	Options map[string]string `json:"options,omitempty"`
}

type Credential struct {
	APIVersion string           `json:"apiVersion"`
	Kind       string           `json:"kind"`
	Status     CredentialStatus `json:"status"`
}

type CredentialStatus struct {
	Token               string     `json:"token"`
	TokenType           string     `json:"tokenType"`
	ExpirationTimestamp *time.Time `json:"expirationTimestamp,omitempty"`
	Site                string     `json:"site"`
	OrgUUID             string     `json:"orgUUID"`
}

func newRequest(target Target, options map[string]string) Request {
	return Request{APIVersion: APIVersion, Kind: KindRequest, Spec: RequestSpec{Target: target, Options: options}}
}

// decodeCredential parses a helper's stdout and applies the spec's checks; errors never quote the output.
func decodeCredential(reader io.Reader, request Request, now time.Time) (CredentialStatus, error) {
	var credential Credential
	data, err := io.ReadAll(io.LimitReader(reader, maxCredentialSize+1))
	if err != nil {
		return CredentialStatus{}, errors.New("reading the credential")
	}
	if len(data) > maxCredentialSize {
		return CredentialStatus{}, errors.New("the credential exceeds 1 MiB")
	}
	if err := json.Unmarshal(data, &credential); err != nil {
		return CredentialStatus{}, errors.New("the credential is not valid JSON")
	}
	if credential.APIVersion != request.APIVersion {
		return CredentialStatus{}, fmt.Errorf("the credential has apiVersion %q, want %q", credential.APIVersion, request.APIVersion)
	}
	if credential.Kind != KindCredential {
		return CredentialStatus{}, fmt.Errorf("the credential has kind %q, want %q", credential.Kind, KindCredential)
	}
	status := credential.Status
	if status.Token == "" {
		return CredentialStatus{}, errors.New("the credential has no token")
	}
	if status.TokenType != TokenTypeBearer {
		return CredentialStatus{}, fmt.Errorf("the credential has unsupported tokenType %q", status.TokenType)
	}
	if status.Site != request.Spec.Site {
		return CredentialStatus{}, fmt.Errorf("the credential is for site %q, not the requested %s", status.Site, request.Spec.Site)
	}
	if !strings.EqualFold(status.OrgUUID, request.Spec.OrgUUID) {
		return CredentialStatus{}, errors.New("the credential is for a different org than the one requested")
	}
	if status.ExpirationTimestamp != nil && !now.Before(*status.ExpirationTimestamp) {
		return CredentialStatus{}, errors.New("the credential has already expired")
	}
	return status, nil
}

func isOrgID(value string) bool    { return orgIDPattern.MatchString(value) }
func isUUID(value string) bool     { return uuidPattern.MatchString(value) }
func isAudience(value string) bool { return audiencePattern.MatchString(value) }
