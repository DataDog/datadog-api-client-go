// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FolderNotebookAttributes Public notebook metadata returned when listing or including direct folder contents.
type FolderNotebookAttributes struct {
	// The user who created the notebook folder.
	Author NullableFolderAuthor `json:"author"`
	// The notebook's last modification time, when available.
	ModifiedAt datadog.NullableTime `json:"modified_at"`
	// The notebook type.
	NotebookType datadog.NullableString `json:"notebook_type"`
	// Tags associated with a notebook in a folder.
	Tags datadog.NullableList[string] `json:"tags"`
	// The notebook title, when visible.
	Title datadog.NullableString `json:"title"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewFolderNotebookAttributes instantiates a new FolderNotebookAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewFolderNotebookAttributes(author NullableFolderAuthor, modifiedAt datadog.NullableTime, notebookType datadog.NullableString, tags datadog.NullableList[string], title datadog.NullableString) *FolderNotebookAttributes {
	this := FolderNotebookAttributes{}
	this.Author = author
	this.ModifiedAt = modifiedAt
	this.NotebookType = notebookType
	this.Tags = tags
	this.Title = title
	return &this
}

// NewFolderNotebookAttributesWithDefaults instantiates a new FolderNotebookAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewFolderNotebookAttributesWithDefaults() *FolderNotebookAttributes {
	this := FolderNotebookAttributes{}
	return &this
}

// GetAuthor returns the Author field value.
// If the value is explicit nil, the zero value for FolderAuthor will be returned.
func (o *FolderNotebookAttributes) GetAuthor() FolderAuthor {
	if o == nil || o.Author.Get() == nil {
		var ret FolderAuthor
		return ret
	}
	return *o.Author.Get()
}

// GetAuthorOk returns a tuple with the Author field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *FolderNotebookAttributes) GetAuthorOk() (*FolderAuthor, bool) {
	if o == nil {
		return nil, false
	}
	return o.Author.Get(), o.Author.IsSet()
}

// SetAuthor sets field value.
func (o *FolderNotebookAttributes) SetAuthor(v FolderAuthor) {
	o.Author.Set(&v)
}

// GetModifiedAt returns the ModifiedAt field value.
// If the value is explicit nil, the zero value for time.Time will be returned.
func (o *FolderNotebookAttributes) GetModifiedAt() time.Time {
	if o == nil || o.ModifiedAt.Get() == nil {
		var ret time.Time
		return ret
	}
	return *o.ModifiedAt.Get()
}

// GetModifiedAtOk returns a tuple with the ModifiedAt field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *FolderNotebookAttributes) GetModifiedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return o.ModifiedAt.Get(), o.ModifiedAt.IsSet()
}

// SetModifiedAt sets field value.
func (o *FolderNotebookAttributes) SetModifiedAt(v time.Time) {
	o.ModifiedAt.Set(&v)
}

// GetNotebookType returns the NotebookType field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *FolderNotebookAttributes) GetNotebookType() string {
	if o == nil || o.NotebookType.Get() == nil {
		var ret string
		return ret
	}
	return *o.NotebookType.Get()
}

// GetNotebookTypeOk returns a tuple with the NotebookType field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *FolderNotebookAttributes) GetNotebookTypeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.NotebookType.Get(), o.NotebookType.IsSet()
}

// SetNotebookType sets field value.
func (o *FolderNotebookAttributes) SetNotebookType(v string) {
	o.NotebookType.Set(&v)
}

// GetTags returns the Tags field value.
// If the value is explicit nil, the zero value for []string will be returned.
func (o *FolderNotebookAttributes) GetTags() []string {
	if o == nil || o.Tags.Get() == nil {
		var ret []string
		return ret
	}
	return *o.Tags.Get()
}

// GetTagsOk returns a tuple with the Tags field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *FolderNotebookAttributes) GetTagsOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Tags.Get(), o.Tags.IsSet()
}

// SetTags sets field value.
func (o *FolderNotebookAttributes) SetTags(v []string) {
	o.Tags.Set(&v)
}

// GetTitle returns the Title field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *FolderNotebookAttributes) GetTitle() string {
	if o == nil || o.Title.Get() == nil {
		var ret string
		return ret
	}
	return *o.Title.Get()
}

// GetTitleOk returns a tuple with the Title field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *FolderNotebookAttributes) GetTitleOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Title.Get(), o.Title.IsSet()
}

// SetTitle sets field value.
func (o *FolderNotebookAttributes) SetTitle(v string) {
	o.Title.Set(&v)
}

// MarshalJSON serializes the struct using spec logic.
func (o FolderNotebookAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["author"] = o.Author.Get()
	toSerialize["modified_at"] = o.ModifiedAt.Get()
	toSerialize["notebook_type"] = o.NotebookType.Get()
	toSerialize["tags"] = o.Tags.Get()
	toSerialize["title"] = o.Title.Get()

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *FolderNotebookAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Author       NullableFolderAuthor         `json:"author"`
		ModifiedAt   datadog.NullableTime         `json:"modified_at"`
		NotebookType datadog.NullableString       `json:"notebook_type"`
		Tags         datadog.NullableList[string] `json:"tags"`
		Title        datadog.NullableString       `json:"title"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if !all.Author.IsSet() {
		return fmt.Errorf("required field author missing")
	}
	if !all.ModifiedAt.IsSet() {
		return fmt.Errorf("required field modified_at missing")
	}
	if !all.NotebookType.IsSet() {
		return fmt.Errorf("required field notebook_type missing")
	}
	if !all.Tags.IsSet() {
		return fmt.Errorf("required field tags missing")
	}
	if !all.Title.IsSet() {
		return fmt.Errorf("required field title missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"author", "modified_at", "notebook_type", "tags", "title"})
	} else {
		return err
	}
	o.Author = all.Author
	o.ModifiedAt = all.ModifiedAt
	o.NotebookType = all.NotebookType
	o.Tags = all.Tags
	o.Title = all.Title

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
