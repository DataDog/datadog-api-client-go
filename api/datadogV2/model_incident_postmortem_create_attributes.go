// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// IncidentPostmortemCreateAttributes Attributes for creating an incident postmortem. Send `title` and `document_url` to link
// an existing document, or `postmortem_template_id` to generate one from a template.
type IncidentPostmortemCreateAttributes struct {
	// The postmortem cells, for templates stored in Datadog Notebooks.
	Cells []PostmortemCell `json:"cells,omitempty"`
	// The postmortem content in Markdown, for templates stored in Confluence, Google Docs,
	// or Notion.
	Content *string `json:"content,omitempty"`
	// The URL of an existing postmortem document to link. Ignored when `postmortem_template_id` is set.
	DocumentUrl *string `json:"document_url,omitempty"`
	// The ID of the postmortem template to generate the document from.
	PostmortemTemplateId *uuid.UUID `json:"postmortem_template_id,omitempty"`
	// The title of the postmortem. Required with `document_url`. Ignored for Datadog
	// Notebooks templates, which name the notebook after the incident.
	Title *string `json:"title,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewIncidentPostmortemCreateAttributes instantiates a new IncidentPostmortemCreateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIncidentPostmortemCreateAttributes() *IncidentPostmortemCreateAttributes {
	this := IncidentPostmortemCreateAttributes{}
	return &this
}

// NewIncidentPostmortemCreateAttributesWithDefaults instantiates a new IncidentPostmortemCreateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIncidentPostmortemCreateAttributesWithDefaults() *IncidentPostmortemCreateAttributes {
	this := IncidentPostmortemCreateAttributes{}
	return &this
}

// GetCells returns the Cells field value if set, zero value otherwise.
func (o *IncidentPostmortemCreateAttributes) GetCells() []PostmortemCell {
	if o == nil || o.Cells == nil {
		var ret []PostmortemCell
		return ret
	}
	return o.Cells
}

// GetCellsOk returns a tuple with the Cells field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IncidentPostmortemCreateAttributes) GetCellsOk() (*[]PostmortemCell, bool) {
	if o == nil || o.Cells == nil {
		return nil, false
	}
	return &o.Cells, true
}

// HasCells returns a boolean if a field has been set.
func (o *IncidentPostmortemCreateAttributes) HasCells() bool {
	return o != nil && o.Cells != nil
}

// SetCells gets a reference to the given []PostmortemCell and assigns it to the Cells field.
func (o *IncidentPostmortemCreateAttributes) SetCells(v []PostmortemCell) {
	o.Cells = v
}

// GetContent returns the Content field value if set, zero value otherwise.
func (o *IncidentPostmortemCreateAttributes) GetContent() string {
	if o == nil || o.Content == nil {
		var ret string
		return ret
	}
	return *o.Content
}

// GetContentOk returns a tuple with the Content field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IncidentPostmortemCreateAttributes) GetContentOk() (*string, bool) {
	if o == nil || o.Content == nil {
		return nil, false
	}
	return o.Content, true
}

// HasContent returns a boolean if a field has been set.
func (o *IncidentPostmortemCreateAttributes) HasContent() bool {
	return o != nil && o.Content != nil
}

// SetContent gets a reference to the given string and assigns it to the Content field.
func (o *IncidentPostmortemCreateAttributes) SetContent(v string) {
	o.Content = &v
}

// GetDocumentUrl returns the DocumentUrl field value if set, zero value otherwise.
func (o *IncidentPostmortemCreateAttributes) GetDocumentUrl() string {
	if o == nil || o.DocumentUrl == nil {
		var ret string
		return ret
	}
	return *o.DocumentUrl
}

// GetDocumentUrlOk returns a tuple with the DocumentUrl field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IncidentPostmortemCreateAttributes) GetDocumentUrlOk() (*string, bool) {
	if o == nil || o.DocumentUrl == nil {
		return nil, false
	}
	return o.DocumentUrl, true
}

// HasDocumentUrl returns a boolean if a field has been set.
func (o *IncidentPostmortemCreateAttributes) HasDocumentUrl() bool {
	return o != nil && o.DocumentUrl != nil
}

// SetDocumentUrl gets a reference to the given string and assigns it to the DocumentUrl field.
func (o *IncidentPostmortemCreateAttributes) SetDocumentUrl(v string) {
	o.DocumentUrl = &v
}

// GetPostmortemTemplateId returns the PostmortemTemplateId field value if set, zero value otherwise.
func (o *IncidentPostmortemCreateAttributes) GetPostmortemTemplateId() uuid.UUID {
	if o == nil || o.PostmortemTemplateId == nil {
		var ret uuid.UUID
		return ret
	}
	return *o.PostmortemTemplateId
}

// GetPostmortemTemplateIdOk returns a tuple with the PostmortemTemplateId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IncidentPostmortemCreateAttributes) GetPostmortemTemplateIdOk() (*uuid.UUID, bool) {
	if o == nil || o.PostmortemTemplateId == nil {
		return nil, false
	}
	return o.PostmortemTemplateId, true
}

// HasPostmortemTemplateId returns a boolean if a field has been set.
func (o *IncidentPostmortemCreateAttributes) HasPostmortemTemplateId() bool {
	return o != nil && o.PostmortemTemplateId != nil
}

// SetPostmortemTemplateId gets a reference to the given uuid.UUID and assigns it to the PostmortemTemplateId field.
func (o *IncidentPostmortemCreateAttributes) SetPostmortemTemplateId(v uuid.UUID) {
	o.PostmortemTemplateId = &v
}

// GetTitle returns the Title field value if set, zero value otherwise.
func (o *IncidentPostmortemCreateAttributes) GetTitle() string {
	if o == nil || o.Title == nil {
		var ret string
		return ret
	}
	return *o.Title
}

// GetTitleOk returns a tuple with the Title field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IncidentPostmortemCreateAttributes) GetTitleOk() (*string, bool) {
	if o == nil || o.Title == nil {
		return nil, false
	}
	return o.Title, true
}

// HasTitle returns a boolean if a field has been set.
func (o *IncidentPostmortemCreateAttributes) HasTitle() bool {
	return o != nil && o.Title != nil
}

// SetTitle gets a reference to the given string and assigns it to the Title field.
func (o *IncidentPostmortemCreateAttributes) SetTitle(v string) {
	o.Title = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o IncidentPostmortemCreateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Cells != nil {
		toSerialize["cells"] = o.Cells
	}
	if o.Content != nil {
		toSerialize["content"] = o.Content
	}
	if o.DocumentUrl != nil {
		toSerialize["document_url"] = o.DocumentUrl
	}
	if o.PostmortemTemplateId != nil {
		toSerialize["postmortem_template_id"] = o.PostmortemTemplateId
	}
	if o.Title != nil {
		toSerialize["title"] = o.Title
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *IncidentPostmortemCreateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Cells                []PostmortemCell `json:"cells,omitempty"`
		Content              *string          `json:"content,omitempty"`
		DocumentUrl          *string          `json:"document_url,omitempty"`
		PostmortemTemplateId *uuid.UUID       `json:"postmortem_template_id,omitempty"`
		Title                *string          `json:"title,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"cells", "content", "document_url", "postmortem_template_id", "title"})
	} else {
		return err
	}
	o.Cells = all.Cells
	o.Content = all.Content
	o.DocumentUrl = all.DocumentUrl
	o.PostmortemTemplateId = all.PostmortemTemplateId
	o.Title = all.Title

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
