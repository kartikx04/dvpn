# NodeInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**NodeId** | Pointer to **string** |  | [optional] 
**Multiaddr** | Pointer to **string** |  | [optional] 
**CapacityMbps** | Pointer to **float32** |  | [optional] 
**AvailableMbps** | Pointer to **float32** |  | [optional] 
**PricePerMb** | Pointer to **float32** |  | [optional] 
**UptimePercent** | Pointer to **float32** |  | [optional] 
**LastSeen** | Pointer to **time.Time** |  | [optional] 

## Methods

### NewNodeInfo

`func NewNodeInfo() *NodeInfo`

NewNodeInfo instantiates a new NodeInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNodeInfoWithDefaults

`func NewNodeInfoWithDefaults() *NodeInfo`

NewNodeInfoWithDefaults instantiates a new NodeInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetNodeId

`func (o *NodeInfo) GetNodeId() string`

GetNodeId returns the NodeId field if non-nil, zero value otherwise.

### GetNodeIdOk

`func (o *NodeInfo) GetNodeIdOk() (*string, bool)`

GetNodeIdOk returns a tuple with the NodeId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNodeId

`func (o *NodeInfo) SetNodeId(v string)`

SetNodeId sets NodeId field to given value.

### HasNodeId

`func (o *NodeInfo) HasNodeId() bool`

HasNodeId returns a boolean if a field has been set.

### GetMultiaddr

`func (o *NodeInfo) GetMultiaddr() string`

GetMultiaddr returns the Multiaddr field if non-nil, zero value otherwise.

### GetMultiaddrOk

`func (o *NodeInfo) GetMultiaddrOk() (*string, bool)`

GetMultiaddrOk returns a tuple with the Multiaddr field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMultiaddr

`func (o *NodeInfo) SetMultiaddr(v string)`

SetMultiaddr sets Multiaddr field to given value.

### HasMultiaddr

`func (o *NodeInfo) HasMultiaddr() bool`

HasMultiaddr returns a boolean if a field has been set.

### GetCapacityMbps

`func (o *NodeInfo) GetCapacityMbps() float32`

GetCapacityMbps returns the CapacityMbps field if non-nil, zero value otherwise.

### GetCapacityMbpsOk

`func (o *NodeInfo) GetCapacityMbpsOk() (*float32, bool)`

GetCapacityMbpsOk returns a tuple with the CapacityMbps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCapacityMbps

`func (o *NodeInfo) SetCapacityMbps(v float32)`

SetCapacityMbps sets CapacityMbps field to given value.

### HasCapacityMbps

`func (o *NodeInfo) HasCapacityMbps() bool`

HasCapacityMbps returns a boolean if a field has been set.

### GetAvailableMbps

`func (o *NodeInfo) GetAvailableMbps() float32`

GetAvailableMbps returns the AvailableMbps field if non-nil, zero value otherwise.

### GetAvailableMbpsOk

`func (o *NodeInfo) GetAvailableMbpsOk() (*float32, bool)`

GetAvailableMbpsOk returns a tuple with the AvailableMbps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvailableMbps

`func (o *NodeInfo) SetAvailableMbps(v float32)`

SetAvailableMbps sets AvailableMbps field to given value.

### HasAvailableMbps

`func (o *NodeInfo) HasAvailableMbps() bool`

HasAvailableMbps returns a boolean if a field has been set.

### GetPricePerMb

`func (o *NodeInfo) GetPricePerMb() float32`

GetPricePerMb returns the PricePerMb field if non-nil, zero value otherwise.

### GetPricePerMbOk

`func (o *NodeInfo) GetPricePerMbOk() (*float32, bool)`

GetPricePerMbOk returns a tuple with the PricePerMb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPricePerMb

`func (o *NodeInfo) SetPricePerMb(v float32)`

SetPricePerMb sets PricePerMb field to given value.

### HasPricePerMb

`func (o *NodeInfo) HasPricePerMb() bool`

HasPricePerMb returns a boolean if a field has been set.

### GetUptimePercent

`func (o *NodeInfo) GetUptimePercent() float32`

GetUptimePercent returns the UptimePercent field if non-nil, zero value otherwise.

### GetUptimePercentOk

`func (o *NodeInfo) GetUptimePercentOk() (*float32, bool)`

GetUptimePercentOk returns a tuple with the UptimePercent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUptimePercent

`func (o *NodeInfo) SetUptimePercent(v float32)`

SetUptimePercent sets UptimePercent field to given value.

### HasUptimePercent

`func (o *NodeInfo) HasUptimePercent() bool`

HasUptimePercent returns a boolean if a field has been set.

### GetLastSeen

`func (o *NodeInfo) GetLastSeen() time.Time`

GetLastSeen returns the LastSeen field if non-nil, zero value otherwise.

### GetLastSeenOk

`func (o *NodeInfo) GetLastSeenOk() (*time.Time, bool)`

GetLastSeenOk returns a tuple with the LastSeen field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastSeen

`func (o *NodeInfo) SetLastSeen(v time.Time)`

SetLastSeen sets LastSeen field to given value.

### HasLastSeen

`func (o *NodeInfo) HasLastSeen() bool`

HasLastSeen returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


