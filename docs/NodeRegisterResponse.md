# NodeRegisterResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Registered** | Pointer to **bool** |  | [optional] 
**NodeId** | Pointer to **string** |  | [optional] 
**Message** | Pointer to **string** |  | [optional] 

## Methods

### NewNodeRegisterResponse

`func NewNodeRegisterResponse() *NodeRegisterResponse`

NewNodeRegisterResponse instantiates a new NodeRegisterResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNodeRegisterResponseWithDefaults

`func NewNodeRegisterResponseWithDefaults() *NodeRegisterResponse`

NewNodeRegisterResponseWithDefaults instantiates a new NodeRegisterResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRegistered

`func (o *NodeRegisterResponse) GetRegistered() bool`

GetRegistered returns the Registered field if non-nil, zero value otherwise.

### GetRegisteredOk

`func (o *NodeRegisterResponse) GetRegisteredOk() (*bool, bool)`

GetRegisteredOk returns a tuple with the Registered field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegistered

`func (o *NodeRegisterResponse) SetRegistered(v bool)`

SetRegistered sets Registered field to given value.

### HasRegistered

`func (o *NodeRegisterResponse) HasRegistered() bool`

HasRegistered returns a boolean if a field has been set.

### GetNodeId

`func (o *NodeRegisterResponse) GetNodeId() string`

GetNodeId returns the NodeId field if non-nil, zero value otherwise.

### GetNodeIdOk

`func (o *NodeRegisterResponse) GetNodeIdOk() (*string, bool)`

GetNodeIdOk returns a tuple with the NodeId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNodeId

`func (o *NodeRegisterResponse) SetNodeId(v string)`

SetNodeId sets NodeId field to given value.

### HasNodeId

`func (o *NodeRegisterResponse) HasNodeId() bool`

HasNodeId returns a boolean if a field has been set.

### GetMessage

`func (o *NodeRegisterResponse) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *NodeRegisterResponse) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *NodeRegisterResponse) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *NodeRegisterResponse) HasMessage() bool`

HasMessage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


