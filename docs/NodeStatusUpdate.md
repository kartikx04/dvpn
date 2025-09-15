# NodeStatusUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**NodeId** | **string** |  | 
**AvailableMbps** | **float32** |  | 
**UptimePercent** | **float32** |  | 

## Methods

### NewNodeStatusUpdate

`func NewNodeStatusUpdate(nodeId string, availableMbps float32, uptimePercent float32, ) *NodeStatusUpdate`

NewNodeStatusUpdate instantiates a new NodeStatusUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNodeStatusUpdateWithDefaults

`func NewNodeStatusUpdateWithDefaults() *NodeStatusUpdate`

NewNodeStatusUpdateWithDefaults instantiates a new NodeStatusUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetNodeId

`func (o *NodeStatusUpdate) GetNodeId() string`

GetNodeId returns the NodeId field if non-nil, zero value otherwise.

### GetNodeIdOk

`func (o *NodeStatusUpdate) GetNodeIdOk() (*string, bool)`

GetNodeIdOk returns a tuple with the NodeId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNodeId

`func (o *NodeStatusUpdate) SetNodeId(v string)`

SetNodeId sets NodeId field to given value.


### GetAvailableMbps

`func (o *NodeStatusUpdate) GetAvailableMbps() float32`

GetAvailableMbps returns the AvailableMbps field if non-nil, zero value otherwise.

### GetAvailableMbpsOk

`func (o *NodeStatusUpdate) GetAvailableMbpsOk() (*float32, bool)`

GetAvailableMbpsOk returns a tuple with the AvailableMbps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvailableMbps

`func (o *NodeStatusUpdate) SetAvailableMbps(v float32)`

SetAvailableMbps sets AvailableMbps field to given value.


### GetUptimePercent

`func (o *NodeStatusUpdate) GetUptimePercent() float32`

GetUptimePercent returns the UptimePercent field if non-nil, zero value otherwise.

### GetUptimePercentOk

`func (o *NodeStatusUpdate) GetUptimePercentOk() (*float32, bool)`

GetUptimePercentOk returns a tuple with the UptimePercent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUptimePercent

`func (o *NodeStatusUpdate) SetUptimePercent(v float32)`

SetUptimePercent sets UptimePercent field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


