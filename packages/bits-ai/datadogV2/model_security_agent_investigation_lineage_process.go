// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// SecurityAgentInvestigationLineageProcess A process in a process tree.
type SecurityAgentInvestigationLineageProcess struct {
	// Command line of the process. URLs and email addresses in it are rewritten so they can't be clicked,
	// such as `hxxps://example[.]com`.
	CommandLine *string `json:"command_line,omitempty"`
	// Path of the process's executable.
	ImagePath *string `json:"image_path,omitempty"`
	// Whether the alert was raised on this process.
	IsAlertProcess bool `json:"is_alert_process"`
	// ID of the parent process.
	ParentProcessId *string `json:"parent_process_id,omitempty"`
	// When the parent process started.
	ParentStartTime *string `json:"parent_start_time,omitempty"`
	// Operating system ID of the process.
	Pid *int64 `json:"pid,omitempty"`
	// ID of the process, as the endpoint security product reports it.
	ProcessId string `json:"process_id"`
	// When the process started.
	StartTime *string `json:"start_time,omitempty"`
	// The step that investigated this process, as named in `steps`.
	Step *string `json:"step,omitempty"`
	// Verdict on the process. Absent when the process has none.
	Verdict *SecurityAgentInvestigationLineageProcessVerdict `json:"verdict,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentInvestigationLineageProcess instantiates a new SecurityAgentInvestigationLineageProcess object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentInvestigationLineageProcess(isAlertProcess bool, processId string) *SecurityAgentInvestigationLineageProcess {
	this := SecurityAgentInvestigationLineageProcess{}
	this.IsAlertProcess = isAlertProcess
	this.ProcessId = processId
	return &this
}

// NewSecurityAgentInvestigationLineageProcessWithDefaults instantiates a new SecurityAgentInvestigationLineageProcess object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentInvestigationLineageProcessWithDefaults() *SecurityAgentInvestigationLineageProcess {
	this := SecurityAgentInvestigationLineageProcess{}
	return &this
}

// GetCommandLine returns the CommandLine field value if set, zero value otherwise.
func (o *SecurityAgentInvestigationLineageProcess) GetCommandLine() string {
	if o == nil || o.CommandLine == nil {
		var ret string
		return ret
	}
	return *o.CommandLine
}

// GetCommandLineOk returns a tuple with the CommandLine field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentInvestigationLineageProcess) GetCommandLineOk() (*string, bool) {
	if o == nil || o.CommandLine == nil {
		return nil, false
	}
	return o.CommandLine, true
}

// HasCommandLine returns a boolean if a field has been set.
func (o *SecurityAgentInvestigationLineageProcess) HasCommandLine() bool {
	return o != nil && o.CommandLine != nil
}

// SetCommandLine gets a reference to the given string and assigns it to the CommandLine field.
func (o *SecurityAgentInvestigationLineageProcess) SetCommandLine(v string) {
	o.CommandLine = &v
}

// GetImagePath returns the ImagePath field value if set, zero value otherwise.
func (o *SecurityAgentInvestigationLineageProcess) GetImagePath() string {
	if o == nil || o.ImagePath == nil {
		var ret string
		return ret
	}
	return *o.ImagePath
}

// GetImagePathOk returns a tuple with the ImagePath field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentInvestigationLineageProcess) GetImagePathOk() (*string, bool) {
	if o == nil || o.ImagePath == nil {
		return nil, false
	}
	return o.ImagePath, true
}

// HasImagePath returns a boolean if a field has been set.
func (o *SecurityAgentInvestigationLineageProcess) HasImagePath() bool {
	return o != nil && o.ImagePath != nil
}

// SetImagePath gets a reference to the given string and assigns it to the ImagePath field.
func (o *SecurityAgentInvestigationLineageProcess) SetImagePath(v string) {
	o.ImagePath = &v
}

// GetIsAlertProcess returns the IsAlertProcess field value.
func (o *SecurityAgentInvestigationLineageProcess) GetIsAlertProcess() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.IsAlertProcess
}

// GetIsAlertProcessOk returns a tuple with the IsAlertProcess field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentInvestigationLineageProcess) GetIsAlertProcessOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.IsAlertProcess, true
}

// SetIsAlertProcess sets field value.
func (o *SecurityAgentInvestigationLineageProcess) SetIsAlertProcess(v bool) {
	o.IsAlertProcess = v
}

// GetParentProcessId returns the ParentProcessId field value if set, zero value otherwise.
func (o *SecurityAgentInvestigationLineageProcess) GetParentProcessId() string {
	if o == nil || o.ParentProcessId == nil {
		var ret string
		return ret
	}
	return *o.ParentProcessId
}

// GetParentProcessIdOk returns a tuple with the ParentProcessId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentInvestigationLineageProcess) GetParentProcessIdOk() (*string, bool) {
	if o == nil || o.ParentProcessId == nil {
		return nil, false
	}
	return o.ParentProcessId, true
}

// HasParentProcessId returns a boolean if a field has been set.
func (o *SecurityAgentInvestigationLineageProcess) HasParentProcessId() bool {
	return o != nil && o.ParentProcessId != nil
}

// SetParentProcessId gets a reference to the given string and assigns it to the ParentProcessId field.
func (o *SecurityAgentInvestigationLineageProcess) SetParentProcessId(v string) {
	o.ParentProcessId = &v
}

// GetParentStartTime returns the ParentStartTime field value if set, zero value otherwise.
func (o *SecurityAgentInvestigationLineageProcess) GetParentStartTime() string {
	if o == nil || o.ParentStartTime == nil {
		var ret string
		return ret
	}
	return *o.ParentStartTime
}

// GetParentStartTimeOk returns a tuple with the ParentStartTime field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentInvestigationLineageProcess) GetParentStartTimeOk() (*string, bool) {
	if o == nil || o.ParentStartTime == nil {
		return nil, false
	}
	return o.ParentStartTime, true
}

// HasParentStartTime returns a boolean if a field has been set.
func (o *SecurityAgentInvestigationLineageProcess) HasParentStartTime() bool {
	return o != nil && o.ParentStartTime != nil
}

// SetParentStartTime gets a reference to the given string and assigns it to the ParentStartTime field.
func (o *SecurityAgentInvestigationLineageProcess) SetParentStartTime(v string) {
	o.ParentStartTime = &v
}

// GetPid returns the Pid field value if set, zero value otherwise.
func (o *SecurityAgentInvestigationLineageProcess) GetPid() int64 {
	if o == nil || o.Pid == nil {
		var ret int64
		return ret
	}
	return *o.Pid
}

// GetPidOk returns a tuple with the Pid field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentInvestigationLineageProcess) GetPidOk() (*int64, bool) {
	if o == nil || o.Pid == nil {
		return nil, false
	}
	return o.Pid, true
}

// HasPid returns a boolean if a field has been set.
func (o *SecurityAgentInvestigationLineageProcess) HasPid() bool {
	return o != nil && o.Pid != nil
}

// SetPid gets a reference to the given int64 and assigns it to the Pid field.
func (o *SecurityAgentInvestigationLineageProcess) SetPid(v int64) {
	o.Pid = &v
}

// GetProcessId returns the ProcessId field value.
func (o *SecurityAgentInvestigationLineageProcess) GetProcessId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ProcessId
}

// GetProcessIdOk returns a tuple with the ProcessId field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentInvestigationLineageProcess) GetProcessIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ProcessId, true
}

// SetProcessId sets field value.
func (o *SecurityAgentInvestigationLineageProcess) SetProcessId(v string) {
	o.ProcessId = v
}

// GetStartTime returns the StartTime field value if set, zero value otherwise.
func (o *SecurityAgentInvestigationLineageProcess) GetStartTime() string {
	if o == nil || o.StartTime == nil {
		var ret string
		return ret
	}
	return *o.StartTime
}

// GetStartTimeOk returns a tuple with the StartTime field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentInvestigationLineageProcess) GetStartTimeOk() (*string, bool) {
	if o == nil || o.StartTime == nil {
		return nil, false
	}
	return o.StartTime, true
}

// HasStartTime returns a boolean if a field has been set.
func (o *SecurityAgentInvestigationLineageProcess) HasStartTime() bool {
	return o != nil && o.StartTime != nil
}

// SetStartTime gets a reference to the given string and assigns it to the StartTime field.
func (o *SecurityAgentInvestigationLineageProcess) SetStartTime(v string) {
	o.StartTime = &v
}

// GetStep returns the Step field value if set, zero value otherwise.
func (o *SecurityAgentInvestigationLineageProcess) GetStep() string {
	if o == nil || o.Step == nil {
		var ret string
		return ret
	}
	return *o.Step
}

// GetStepOk returns a tuple with the Step field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentInvestigationLineageProcess) GetStepOk() (*string, bool) {
	if o == nil || o.Step == nil {
		return nil, false
	}
	return o.Step, true
}

// HasStep returns a boolean if a field has been set.
func (o *SecurityAgentInvestigationLineageProcess) HasStep() bool {
	return o != nil && o.Step != nil
}

// SetStep gets a reference to the given string and assigns it to the Step field.
func (o *SecurityAgentInvestigationLineageProcess) SetStep(v string) {
	o.Step = &v
}

// GetVerdict returns the Verdict field value if set, zero value otherwise.
func (o *SecurityAgentInvestigationLineageProcess) GetVerdict() SecurityAgentInvestigationLineageProcessVerdict {
	if o == nil || o.Verdict == nil {
		var ret SecurityAgentInvestigationLineageProcessVerdict
		return ret
	}
	return *o.Verdict
}

// GetVerdictOk returns a tuple with the Verdict field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentInvestigationLineageProcess) GetVerdictOk() (*SecurityAgentInvestigationLineageProcessVerdict, bool) {
	if o == nil || o.Verdict == nil {
		return nil, false
	}
	return o.Verdict, true
}

// HasVerdict returns a boolean if a field has been set.
func (o *SecurityAgentInvestigationLineageProcess) HasVerdict() bool {
	return o != nil && o.Verdict != nil
}

// SetVerdict gets a reference to the given SecurityAgentInvestigationLineageProcessVerdict and assigns it to the Verdict field.
func (o *SecurityAgentInvestigationLineageProcess) SetVerdict(v SecurityAgentInvestigationLineageProcessVerdict) {
	o.Verdict = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentInvestigationLineageProcess) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.CommandLine != nil {
		toSerialize["command_line"] = o.CommandLine
	}
	if o.ImagePath != nil {
		toSerialize["image_path"] = o.ImagePath
	}
	toSerialize["is_alert_process"] = o.IsAlertProcess
	if o.ParentProcessId != nil {
		toSerialize["parent_process_id"] = o.ParentProcessId
	}
	if o.ParentStartTime != nil {
		toSerialize["parent_start_time"] = o.ParentStartTime
	}
	if o.Pid != nil {
		toSerialize["pid"] = o.Pid
	}
	toSerialize["process_id"] = o.ProcessId
	if o.StartTime != nil {
		toSerialize["start_time"] = o.StartTime
	}
	if o.Step != nil {
		toSerialize["step"] = o.Step
	}
	if o.Verdict != nil {
		toSerialize["verdict"] = o.Verdict
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentInvestigationLineageProcess) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CommandLine     *string                                          `json:"command_line,omitempty"`
		ImagePath       *string                                          `json:"image_path,omitempty"`
		IsAlertProcess  *bool                                            `json:"is_alert_process"`
		ParentProcessId *string                                          `json:"parent_process_id,omitempty"`
		ParentStartTime *string                                          `json:"parent_start_time,omitempty"`
		Pid             *int64                                           `json:"pid,omitempty"`
		ProcessId       *string                                          `json:"process_id"`
		StartTime       *string                                          `json:"start_time,omitempty"`
		Step            *string                                          `json:"step,omitempty"`
		Verdict         *SecurityAgentInvestigationLineageProcessVerdict `json:"verdict,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.IsAlertProcess == nil {
		return fmt.Errorf("required field is_alert_process missing")
	}
	if all.ProcessId == nil {
		return fmt.Errorf("required field process_id missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"command_line", "image_path", "is_alert_process", "parent_process_id", "parent_start_time", "pid", "process_id", "start_time", "step", "verdict"})
	} else {
		return err
	}

	hasInvalidField := false
	o.CommandLine = all.CommandLine
	o.ImagePath = all.ImagePath
	o.IsAlertProcess = *all.IsAlertProcess
	o.ParentProcessId = all.ParentProcessId
	o.ParentStartTime = all.ParentStartTime
	o.Pid = all.Pid
	o.ProcessId = *all.ProcessId
	o.StartTime = all.StartTime
	o.Step = all.Step
	if all.Verdict != nil && !all.Verdict.IsValid() {
		hasInvalidField = true
	} else {
		o.Verdict = all.Verdict
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
