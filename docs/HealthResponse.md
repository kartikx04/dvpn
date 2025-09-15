# HealthResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | Pointer to **string** |  | [optional] 
**UptimeSeconds** | Pointer to **float32** |  | [optional] 
**NodeCount** | Pointer to **int32** |  | [optional] 
**PendingAssignments** | Pointer to **int32** |  | [optional] 

## Methods

### NewHealthResponse

`func NewHealthResponse() *HealthResponse`

NewHealthResponse instantiates a new HealthResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHealthResponseWithDefaults

`func NewHealthResponseWithDefaults() *HealthResponse`

NewHealthResponseWithDefaults instantiates a new HealthResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *HealthResponse) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *HealthResponse) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *HealthResponse) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *HealthResponse) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetUptimeSeconds

`func (o *HealthResponse) GetUptimeSeconds() float32`

GetUptimeSeconds returns the UptimeSeconds field if non-nil, zero value otherwise.

### GetUptimeSecondsOk

`func (o *HealthResponse) GetUptimeSecondsOk() (*float32, bool)`

GetUptimeSecondsOk returns a tuple with the UptimeSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUptimeSeconds

`func (o *HealthResponse) SetUptimeSeconds(v float32)`

SetUptimeSeconds sets UptimeSeconds field to given value.

### HasUptimeSeconds

`func (o *HealthResponse) HasUptimeSeconds() bool`

HasUptimeSeconds returns a boolean if a field has been set.

### GetNodeCount

`func (o *HealthResponse) GetNodeCount() int32`

GetNodeCount returns the NodeCount field if non-nil, zero value otherwise.

### GetNodeCountOk

`func (o *HealthResponse) GetNodeCountOk() (*int32, bool)`

GetNodeCountOk returns a tuple with the NodeCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNodeCount

`func (o *HealthResponse) SetNodeCount(v int32)`

SetNodeCount sets NodeCount field to given value.

### HasNodeCount

`func (o *HealthResponse) HasNodeCount() bool`

HasNodeCount returns a boolean if a field has been set.

### GetPendingAssignments

`func (o *HealthResponse) GetPendingAssignments() int32`

GetPendingAssignments returns the PendingAssignments field if non-nil, zero value otherwise.

### GetPendingAssignmentsOk

`func (o *HealthResponse) GetPendingAssignmentsOk() (*int32, bool)`

GetPendingAssignmentsOk returns a tuple with the PendingAssignments field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPendingAssignments

`func (o *HealthResponse) SetPendingAssignments(v int32)`

SetPendingAssignments sets PendingAssignments field to given value.

### HasPendingAssignments

`func (o *HealthResponse) HasPendingAssignments() bool`

HasPendingAssignments returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


