// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FolderAttributes Notebook folder metadata.
type FolderAttributes struct {
	// The user who created the notebook folder.
	Author NullableFolderAuthor `json:"author"`
	// The UUID of the user who created the notebook folder.
	AuthorId uuid.UUID `json:"author_id"`
	// Notebook folder ancestors ordered from the root folder to the immediate parent.
	Breadcrumbs []FolderBreadcrumb `json:"breadcrumbs"`
	// The notebook folder creation time.
	CreatedAt time.Time `json:"created_at"`
	// Optional freeform text describing the notebook folder.
	Description datadog.NullableString `json:"description"`
	// The number of active nested notebook folders.
	FolderCount int64 `json:"folder_count"`
	// Whether the requesting user has favorited the notebook folder.
	IsFavorited bool `json:"is_favorited"`
	// The notebook folder last modification time.
	ModifiedAt time.Time `json:"modified_at"`
	// The notebook folder display name.
	Name string `json:"name"`
	// The non-negative count of notebooks visible to the requesting user. Mutation responses can return null
	// when the operation does not hydrate authorization-aware counts.
	NotebookCount datadog.NullableInt64 `json:"notebook_count"`
	// A saved query associated with a notebook folder.
	Query map[string]interface{} `json:"query"`
	// The root ancestor UUID, or null when this notebook folder is a root.
	RootFolderId datadog.NullableUUID `json:"root_folder_id"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewFolderAttributes instantiates a new FolderAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewFolderAttributes(author NullableFolderAuthor, authorId uuid.UUID, breadcrumbs []FolderBreadcrumb, createdAt time.Time, description datadog.NullableString, folderCount int64, isFavorited bool, modifiedAt time.Time, name string, notebookCount datadog.NullableInt64, query map[string]interface{}, rootFolderId datadog.NullableUUID) *FolderAttributes {
	this := FolderAttributes{}
	this.Author = author
	this.AuthorId = authorId
	this.Breadcrumbs = breadcrumbs
	this.CreatedAt = createdAt
	this.Description = description
	this.FolderCount = folderCount
	this.IsFavorited = isFavorited
	this.ModifiedAt = modifiedAt
	this.Name = name
	this.NotebookCount = notebookCount
	this.Query = query
	this.RootFolderId = rootFolderId
	return &this
}

// NewFolderAttributesWithDefaults instantiates a new FolderAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewFolderAttributesWithDefaults() *FolderAttributes {
	this := FolderAttributes{}
	return &this
}

// GetAuthor returns the Author field value.
// If the value is explicit nil, the zero value for FolderAuthor will be returned.
func (o *FolderAttributes) GetAuthor() FolderAuthor {
	if o == nil || o.Author.Get() == nil {
		var ret FolderAuthor
		return ret
	}
	return *o.Author.Get()
}

// GetAuthorOk returns a tuple with the Author field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *FolderAttributes) GetAuthorOk() (*FolderAuthor, bool) {
	if o == nil {
		return nil, false
	}
	return o.Author.Get(), o.Author.IsSet()
}

// SetAuthor sets field value.
func (o *FolderAttributes) SetAuthor(v FolderAuthor) {
	o.Author.Set(&v)
}

// GetAuthorId returns the AuthorId field value.
func (o *FolderAttributes) GetAuthorId() uuid.UUID {
	if o == nil {
		var ret uuid.UUID
		return ret
	}
	return o.AuthorId
}

// GetAuthorIdOk returns a tuple with the AuthorId field value
// and a boolean to check if the value has been set.
func (o *FolderAttributes) GetAuthorIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AuthorId, true
}

// SetAuthorId sets field value.
func (o *FolderAttributes) SetAuthorId(v uuid.UUID) {
	o.AuthorId = v
}

// GetBreadcrumbs returns the Breadcrumbs field value.
func (o *FolderAttributes) GetBreadcrumbs() []FolderBreadcrumb {
	if o == nil {
		var ret []FolderBreadcrumb
		return ret
	}
	return o.Breadcrumbs
}

// GetBreadcrumbsOk returns a tuple with the Breadcrumbs field value
// and a boolean to check if the value has been set.
func (o *FolderAttributes) GetBreadcrumbsOk() (*[]FolderBreadcrumb, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Breadcrumbs, true
}

// SetBreadcrumbs sets field value.
func (o *FolderAttributes) SetBreadcrumbs(v []FolderBreadcrumb) {
	o.Breadcrumbs = v
}

// GetCreatedAt returns the CreatedAt field value.
func (o *FolderAttributes) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *FolderAttributes) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *FolderAttributes) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// GetDescription returns the Description field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *FolderAttributes) GetDescription() string {
	if o == nil || o.Description.Get() == nil {
		var ret string
		return ret
	}
	return *o.Description.Get()
}

// GetDescriptionOk returns a tuple with the Description field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *FolderAttributes) GetDescriptionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Description.Get(), o.Description.IsSet()
}

// SetDescription sets field value.
func (o *FolderAttributes) SetDescription(v string) {
	o.Description.Set(&v)
}

// GetFolderCount returns the FolderCount field value.
func (o *FolderAttributes) GetFolderCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.FolderCount
}

// GetFolderCountOk returns a tuple with the FolderCount field value
// and a boolean to check if the value has been set.
func (o *FolderAttributes) GetFolderCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.FolderCount, true
}

// SetFolderCount sets field value.
func (o *FolderAttributes) SetFolderCount(v int64) {
	o.FolderCount = v
}

// GetIsFavorited returns the IsFavorited field value.
func (o *FolderAttributes) GetIsFavorited() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.IsFavorited
}

// GetIsFavoritedOk returns a tuple with the IsFavorited field value
// and a boolean to check if the value has been set.
func (o *FolderAttributes) GetIsFavoritedOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.IsFavorited, true
}

// SetIsFavorited sets field value.
func (o *FolderAttributes) SetIsFavorited(v bool) {
	o.IsFavorited = v
}

// GetModifiedAt returns the ModifiedAt field value.
func (o *FolderAttributes) GetModifiedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.ModifiedAt
}

// GetModifiedAtOk returns a tuple with the ModifiedAt field value
// and a boolean to check if the value has been set.
func (o *FolderAttributes) GetModifiedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ModifiedAt, true
}

// SetModifiedAt sets field value.
func (o *FolderAttributes) SetModifiedAt(v time.Time) {
	o.ModifiedAt = v
}

// GetName returns the Name field value.
func (o *FolderAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *FolderAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *FolderAttributes) SetName(v string) {
	o.Name = v
}

// GetNotebookCount returns the NotebookCount field value.
// If the value is explicit nil, the zero value for int64 will be returned.
func (o *FolderAttributes) GetNotebookCount() int64 {
	if o == nil || o.NotebookCount.Get() == nil {
		var ret int64
		return ret
	}
	return *o.NotebookCount.Get()
}

// GetNotebookCountOk returns a tuple with the NotebookCount field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *FolderAttributes) GetNotebookCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return o.NotebookCount.Get(), o.NotebookCount.IsSet()
}

// SetNotebookCount sets field value.
func (o *FolderAttributes) SetNotebookCount(v int64) {
	o.NotebookCount.Set(&v)
}

// GetQuery returns the Query field value.
// If the value is explicit nil, the zero value for map[string]interface{} will be returned.
func (o *FolderAttributes) GetQuery() map[string]interface{} {
	if o == nil {
		var ret map[string]interface{}
		return ret
	}
	return o.Query
}

// GetQueryOk returns a tuple with the Query field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *FolderAttributes) GetQueryOk() (*map[string]interface{}, bool) {
	if o == nil || o.Query == nil {
		return nil, false
	}
	return &o.Query, true
}

// SetQuery sets field value.
func (o *FolderAttributes) SetQuery(v map[string]interface{}) {
	o.Query = v
}

// GetRootFolderId returns the RootFolderId field value.
// If the value is explicit nil, the zero value for uuid.UUID will be returned.
func (o *FolderAttributes) GetRootFolderId() uuid.UUID {
	if o == nil || o.RootFolderId.Get() == nil {
		var ret uuid.UUID
		return ret
	}
	return *o.RootFolderId.Get()
}

// GetRootFolderIdOk returns a tuple with the RootFolderId field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *FolderAttributes) GetRootFolderIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return o.RootFolderId.Get(), o.RootFolderId.IsSet()
}

// SetRootFolderId sets field value.
func (o *FolderAttributes) SetRootFolderId(v uuid.UUID) {
	o.RootFolderId.Set(&v)
}

// MarshalJSON serializes the struct using spec logic.
func (o FolderAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["author"] = o.Author.Get()
	toSerialize["author_id"] = o.AuthorId
	toSerialize["breadcrumbs"] = o.Breadcrumbs
	if o.CreatedAt.Nanosecond() == 0 {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["description"] = o.Description.Get()
	toSerialize["folder_count"] = o.FolderCount
	toSerialize["is_favorited"] = o.IsFavorited
	if o.ModifiedAt.Nanosecond() == 0 {
		toSerialize["modified_at"] = o.ModifiedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["modified_at"] = o.ModifiedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["name"] = o.Name
	toSerialize["notebook_count"] = o.NotebookCount.Get()
	if o.Query != nil {
		toSerialize["query"] = o.Query
	}
	toSerialize["root_folder_id"] = o.RootFolderId.Get()

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *FolderAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Author        NullableFolderAuthor   `json:"author"`
		AuthorId      *uuid.UUID             `json:"author_id"`
		Breadcrumbs   *[]FolderBreadcrumb    `json:"breadcrumbs"`
		CreatedAt     *time.Time             `json:"created_at"`
		Description   datadog.NullableString `json:"description"`
		FolderCount   *int64                 `json:"folder_count"`
		IsFavorited   *bool                  `json:"is_favorited"`
		ModifiedAt    *time.Time             `json:"modified_at"`
		Name          *string                `json:"name"`
		NotebookCount datadog.NullableInt64  `json:"notebook_count"`
		Query         map[string]interface{} `json:"query"`
		RootFolderId  datadog.NullableUUID   `json:"root_folder_id"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if !all.Author.IsSet() {
		return fmt.Errorf("required field author missing")
	}
	if all.AuthorId == nil {
		return fmt.Errorf("required field author_id missing")
	}
	if all.Breadcrumbs == nil {
		return fmt.Errorf("required field breadcrumbs missing")
	}
	if all.CreatedAt == nil {
		return fmt.Errorf("required field created_at missing")
	}
	if !all.Description.IsSet() {
		return fmt.Errorf("required field description missing")
	}
	if all.FolderCount == nil {
		return fmt.Errorf("required field folder_count missing")
	}
	if all.IsFavorited == nil {
		return fmt.Errorf("required field is_favorited missing")
	}
	if all.ModifiedAt == nil {
		return fmt.Errorf("required field modified_at missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if !all.NotebookCount.IsSet() {
		return fmt.Errorf("required field notebook_count missing")
	}
	if all.Query == nil {
		return fmt.Errorf("required field query missing")
	}
	if !all.RootFolderId.IsSet() {
		return fmt.Errorf("required field root_folder_id missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"author", "author_id", "breadcrumbs", "created_at", "description", "folder_count", "is_favorited", "modified_at", "name", "notebook_count", "query", "root_folder_id"})
	} else {
		return err
	}
	o.Author = all.Author
	o.AuthorId = *all.AuthorId
	o.Breadcrumbs = *all.Breadcrumbs
	o.CreatedAt = *all.CreatedAt
	o.Description = all.Description
	o.FolderCount = *all.FolderCount
	o.IsFavorited = *all.IsFavorited
	o.ModifiedAt = *all.ModifiedAt
	o.Name = *all.Name
	o.NotebookCount = all.NotebookCount
	o.Query = all.Query
	o.RootFolderId = all.RootFolderId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
