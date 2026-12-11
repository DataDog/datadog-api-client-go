// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ApplicationSecurityWafCustomRuleTransformer A WAF transformer applied to the inputs before the conditions are evaluated. `keys_only` and `values_only` select whether the conditions run on the keys or the values of the inputs.
type ApplicationSecurityWafCustomRuleTransformer string

// List of ApplicationSecurityWafCustomRuleTransformer.
const (
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_KEYS_ONLY           ApplicationSecurityWafCustomRuleTransformer = "keys_only"
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_VALUES_ONLY         ApplicationSecurityWafCustomRuleTransformer = "values_only"
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_LOWERCASE           ApplicationSecurityWafCustomRuleTransformer = "lowercase"
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_REMOVE_NULLS        ApplicationSecurityWafCustomRuleTransformer = "remove_nulls"
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_COMPRESS_WHITESPACE ApplicationSecurityWafCustomRuleTransformer = "compress_whitespace"
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_NORMALIZE_PATH      ApplicationSecurityWafCustomRuleTransformer = "normalize_path"
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_NORMALIZE_PATH_WIN  ApplicationSecurityWafCustomRuleTransformer = "normalize_path_win"
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_URL_DECODE          ApplicationSecurityWafCustomRuleTransformer = "url_decode"
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_URL_DECODE_IIS      ApplicationSecurityWafCustomRuleTransformer = "url_decode_iis"
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_CSS_DECODE          ApplicationSecurityWafCustomRuleTransformer = "css_decode"
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_JS_DECODE           ApplicationSecurityWafCustomRuleTransformer = "js_decode"
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_HTML_ENTITY_DECODE  ApplicationSecurityWafCustomRuleTransformer = "html_entity_decode"
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_BASE64_DECODE       ApplicationSecurityWafCustomRuleTransformer = "base64_decode"
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_BASE64URL_DECODE    ApplicationSecurityWafCustomRuleTransformer = "base64url_decode"
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_BASE64_ENCODE       ApplicationSecurityWafCustomRuleTransformer = "base64_encode"
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_SHELL_UNESCAPE      ApplicationSecurityWafCustomRuleTransformer = "shell_unescape"
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_URL_BASENAME        ApplicationSecurityWafCustomRuleTransformer = "url_basename"
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_URL_PATH            ApplicationSecurityWafCustomRuleTransformer = "url_path"
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_URL_QUERYSTRING     ApplicationSecurityWafCustomRuleTransformer = "url_querystring"
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_REMOVE_COMMENTS     ApplicationSecurityWafCustomRuleTransformer = "remove_comments"
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_UNICODE_NORMALIZE   ApplicationSecurityWafCustomRuleTransformer = "unicode_normalize"
)

var allowedApplicationSecurityWafCustomRuleTransformerEnumValues = []ApplicationSecurityWafCustomRuleTransformer{
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_KEYS_ONLY,
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_VALUES_ONLY,
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_LOWERCASE,
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_REMOVE_NULLS,
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_COMPRESS_WHITESPACE,
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_NORMALIZE_PATH,
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_NORMALIZE_PATH_WIN,
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_URL_DECODE,
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_URL_DECODE_IIS,
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_CSS_DECODE,
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_JS_DECODE,
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_HTML_ENTITY_DECODE,
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_BASE64_DECODE,
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_BASE64URL_DECODE,
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_BASE64_ENCODE,
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_SHELL_UNESCAPE,
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_URL_BASENAME,
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_URL_PATH,
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_URL_QUERYSTRING,
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_REMOVE_COMMENTS,
	APPLICATIONSECURITYWAFCUSTOMRULETRANSFORMER_UNICODE_NORMALIZE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ApplicationSecurityWafCustomRuleTransformer) GetAllowedValues() []ApplicationSecurityWafCustomRuleTransformer {
	return allowedApplicationSecurityWafCustomRuleTransformerEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ApplicationSecurityWafCustomRuleTransformer) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ApplicationSecurityWafCustomRuleTransformer(value)
	return nil
}

// NewApplicationSecurityWafCustomRuleTransformerFromValue returns a pointer to a valid ApplicationSecurityWafCustomRuleTransformer
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewApplicationSecurityWafCustomRuleTransformerFromValue(v string) (*ApplicationSecurityWafCustomRuleTransformer, error) {
	ev := ApplicationSecurityWafCustomRuleTransformer(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ApplicationSecurityWafCustomRuleTransformer: valid values are %v", v, allowedApplicationSecurityWafCustomRuleTransformerEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ApplicationSecurityWafCustomRuleTransformer) IsValid() bool {
	for _, existing := range allowedApplicationSecurityWafCustomRuleTransformerEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ApplicationSecurityWafCustomRuleTransformer value.
func (v ApplicationSecurityWafCustomRuleTransformer) Ptr() *ApplicationSecurityWafCustomRuleTransformer {
	return &v
}
