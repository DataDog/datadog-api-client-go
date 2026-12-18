// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package credhelperauth

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

const (
	EnvConfig  = "DD_CREDENTIAL_CONFIG"
	EnvHelper  = "DD_CREDENTIAL_HELPER"
	EnvSite    = "DD_SITE"
	EnvOrg     = "DD_ORG"
	EnvOrgUUID = "DD_ORG_UUID"

	// HelperPrefix is prepended to a helper name to find its program on PATH.
	HelperPrefix = "datadog-credential-"
)

// ErrNotConfigured reports that no credential helper is configured, so callers can try another credential source.
var ErrNotConfigured = errors.New("no credential helper configured")

// Config is the credentials.json document.
type Config struct {
	Default    string          `json:"default,omitempty"`
	CredsStore string          `json:"credsStore,omitempty"`
	Sites      map[string]Site `json:"sites,omitempty"`
}

type Site struct {
	Helper  string            `json:"helper,omitempty"`
	Options map[string]string `json:"options,omitempty"`
	Orgs    map[string]Org    `json:"orgs,omitempty"`
}

type Org struct {
	OrgUUID  string            `json:"orgUUID"`
	Audience string            `json:"audience,omitempty"`
	Helper   string            `json:"helper,omitempty"`
	Options  map[string]string `json:"options,omitempty"`
	Aliases  []string          `json:"aliases,omitempty"`
}

// Selector names the org a caller wants. Org is an org ID or alias.
type Selector struct {
	Site    string
	Org     string
	OrgUUID string
}

type resolved struct {
	target  Target
	helper  string
	options map[string]string
}

// ConfigPath returns the credentials.json path the client reads.
func ConfigPath() string {
	return configPath(runtime.GOOS, os.Getenv)
}

func configPath(goos string, getenv func(string) string) string {
	if path := getenv(EnvConfig); path != "" {
		return path
	}
	if goos == "windows" && getenv("APPDATA") != "" {
		return filepath.Join(getenv("APPDATA"), "datadog", "credentials.json")
	}
	base := getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "datadog", "credentials.json")
}

// LoadConfig reads a config file; a missing file is an empty config unless required is set.
func LoadConfig(path string, required bool) (Config, error) {
	var config Config
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) && !required {
		return config, nil
	}
	if err != nil {
		return config, fmt.Errorf("reading credential helper config: %w", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&config); err != nil {
		return config, fmt.Errorf("%s: %w", path, err)
	}
	if err := config.Validate(); err != nil {
		return config, fmt.Errorf("%s: %w", path, err)
	}
	return config, nil
}

func (config Config) configured(getenv func(string) string) bool {
	return getenv(EnvHelper) != "" || config.CredsStore != "" || len(config.Sites) > 0
}

// Validate checks the rules the spec places on a config.
func (config Config) Validate() error {
	seen := map[string]string{}
	for _, site := range sortedKeys(config.Sites) {
		if !IsKnownSite(site) {
			return fmt.Errorf("sites[%q]: not a known Datadog site", site)
		}
		if err := validateHelperName(config.Sites[site].Helper); err != nil {
			return fmt.Errorf("sites[%q]: %w", site, err)
		}
		orgs := config.Sites[site].Orgs
		for _, id := range sortedKeys(orgs) {
			org := orgs[id]
			if !isOrgID(id) {
				return fmt.Errorf("sites[%q].orgs[%q]: org keys are numeric org IDs", site, id)
			}
			if !isUUID(org.OrgUUID) {
				return fmt.Errorf("sites[%q].orgs[%q]: orgUUID is required and must be a UUID", site, id)
			}
			if org.Audience != "" && !isAudience(org.Audience) {
				return fmt.Errorf("sites[%q].orgs[%q]: audience has unsupported characters", site, id)
			}
			if err := validateHelperName(org.Helper); err != nil {
				return fmt.Errorf("sites[%q].orgs[%q]: %w", site, id, err)
			}
			for _, alias := range org.Aliases {
				if alias == "" || isOrgID(alias) || strings.Contains(alias, "/") {
					return fmt.Errorf("sites[%q].orgs[%q]: alias %q must be non-numeric and contain no /", site, id, alias)
				}
				if previous, ok := seen[alias]; ok {
					return fmt.Errorf("alias %q is used by both %s and %s/%s", alias, previous, site, id)
				}
				seen[alias] = site + "/" + id
			}
		}
	}
	return validateHelperName(config.CredsStore)
}

func (config Config) resolve(selector Selector, getenv func(string) string) (resolved, error) {
	selector, err := config.complete(selector, getenv)
	if err != nil {
		return resolved{}, err
	}
	site, id, org, err := config.find(selector)
	if err != nil {
		return resolved{}, err
	}
	if site == "" {
		return resolved{}, fmt.Errorf("no Datadog site for the credential helper: pass a site, set %s, or set default in the config: %w", EnvSite, ErrNotConfigured)
	}
	if !IsKnownSite(site) {
		return resolved{}, fmt.Errorf("%q is not a known Datadog site", site)
	}
	target := Target{Site: site, OrgID: id, OrgUUID: firstNonEmpty(org.OrgUUID, selector.OrgUUID), Audience: org.Audience}
	if target.OrgUUID == "" {
		return resolved{}, fmt.Errorf("no Datadog org for the credential helper on %s: pass an org, set %s or %s, or set default in the config: %w", site, EnvOrg, EnvOrgUUID, ErrNotConfigured)
	}
	if !isUUID(target.OrgUUID) {
		return resolved{}, errors.New("the Datadog org UUID for the credential helper is not a UUID")
	}
	if target.Audience == "" {
		target.Audience = "datadog/" + target.OrgUUID
	}
	siteConfig := config.Sites[site]
	helper := firstNonEmpty(getenv(EnvHelper), org.Helper, siteConfig.Helper, config.CredsStore)
	if helper == "" {
		return resolved{}, fmt.Errorf("no credential helper for %s: set helper or credsStore in the config, or %s: %w", target.describe(), EnvHelper, ErrNotConfigured)
	}
	if err := validateHelperName(helper); err != nil {
		return resolved{}, err
	}
	var options map[string]string
	if len(siteConfig.Options)+len(org.Options) > 0 {
		options = map[string]string{}
		for key, value := range siteConfig.Options {
			options[key] = value
		}
		for key, value := range org.Options {
			options[key] = value
		}
	}
	return resolved{target: target, helper: helper, options: options}, nil
}

// complete fills an empty selector from the environment, then from default; caller and environment values never mix.
func (config Config) complete(selector Selector, getenv func(string) string) (Selector, error) {
	if selector == (Selector{}) {
		selector = Selector{Site: getenv(EnvSite), Org: getenv(EnvOrg), OrgUUID: getenv(EnvOrgUUID)}
	}
	if selector.Org != "" || selector.OrgUUID != "" || config.Default == "" {
		return selector, nil
	}
	defaultSite, defaultOrg, hasSite := strings.Cut(config.Default, "/")
	if !hasSite {
		aliasSite, _, _, ok := config.byAlias(config.Default)
		if !ok {
			return selector, fmt.Errorf("default %q is not an alias in the config (use an alias or site/orgID)", config.Default)
		}
		defaultSite, defaultOrg = aliasSite, config.Default
	}
	if selector.Site == "" || selector.Site == defaultSite {
		selector.Site, selector.Org = defaultSite, defaultOrg
	}
	return selector, nil
}

func (config Config) find(selector Selector) (string, string, Org, error) {
	switch {
	case selector.Org != "":
		if site, id, org, ok := config.byAlias(selector.Org); ok {
			if selector.Site != "" && selector.Site != site {
				return "", "", Org{}, fmt.Errorf("org alias %q is on site %s, not %s", selector.Org, site, selector.Site)
			}
			return site, id, org, nil
		}
		if !isOrgID(selector.Org) {
			return "", "", Org{}, fmt.Errorf("org %q is neither a configured alias nor a numeric org ID", selector.Org)
		}
		hits := config.hits(selector.Site, func(site, id string, _ Org) bool {
			return id == selector.Org && (selector.Site != "" || site != StagingSite)
		})
		switch {
		case len(hits) == 1:
			return hits[0].site, hits[0].id, hits[0].org, nil
		case len(hits) > 1:
			return "", "", Org{}, fmt.Errorf("org %q is configured under more than one production site; org IDs are unique across production, so fix the config", selector.Org)
		case selector.Site == "":
			return "", "", Org{}, fmt.Errorf("org %q is not configured under a production site (staging orgs need site %s)", selector.Org, StagingSite)
		default:
			return "", "", Org{}, fmt.Errorf("org %q is not configured under %s", selector.Org, selector.Site)
		}
	case selector.OrgUUID != "":
		hits := config.hits(selector.Site, func(_, _ string, org Org) bool { return strings.EqualFold(org.OrgUUID, selector.OrgUUID) })
		switch {
		case len(hits) == 1:
			return hits[0].site, hits[0].id, hits[0].org, nil
		case len(hits) > 1:
			return "", "", Org{}, errors.New("the org UUID is configured under more than one site; pass a site")
		case selector.Site != "":
			return selector.Site, "", Org{}, nil
		default:
			return "", "", Org{}, errors.New("the org UUID is not configured; pass a site to use it anyway")
		}
	default:
		return selector.Site, "", Org{}, nil
	}
}

func (config Config) byAlias(alias string) (string, string, Org, bool) {
	for _, site := range sortedKeys(config.Sites) {
		orgs := config.Sites[site].Orgs
		for _, id := range sortedKeys(orgs) {
			for _, candidate := range orgs[id].Aliases {
				if candidate == alias {
					return site, id, orgs[id], true
				}
			}
		}
	}
	return "", "", Org{}, false
}

type configHit struct {
	site, id string
	org      Org
}

func (config Config) hits(site string, match func(site, id string, org Org) bool) []configHit {
	var hits []configHit
	for _, name := range sortedKeys(config.Sites) {
		if site != "" && name != site {
			continue
		}
		orgs := config.Sites[name].Orgs
		for _, id := range sortedKeys(orgs) {
			if match(name, id, orgs[id]) {
				hits = append(hits, configHit{name, id, orgs[id]})
			}
		}
	}
	return hits
}

func validateHelperName(name string) error {
	if strings.ContainsAny(name, `/\`) {
		return fmt.Errorf("invalid credential helper name %q", name)
	}
	return nil
}

func sortedKeys[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
