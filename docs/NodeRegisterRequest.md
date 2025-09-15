# NodeRegisterRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**NodeId** | **string** |  | 
**Multiaddr** | **string** | libp2p multiaddr or reachable address | 
**PublicKey** | **string** | WireGuard or node public key | 
**CapacityMbps** | **float32** |  | 
**PricePerMb** | Pointer to **float32** |  | [optional] 
**Metadata** | Pointer to **map[string]string** |  | [optional] 

## Methods

### NewNodeRegisterRequest

`func NewNodeRegisterRequest(nodeId string, multiaddr string, publicKey string, capacityMbps float32, ) *NodeRegisterRequest`

NewNodeRegisterRequest instantiates a new NodeRegisterRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNodeRegisterRequestWithDefaults

`func NewNodeRegisterRequestWithDefaults() *NodeRegisterRequest`

NewNodeRegisterRequestWithDefaults instantiates a new NodeRegisterRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetNodeId

`func (o *NodeRegisterRequest) GetNodeId() string`

GetNodeId returns the NodeId field if non-nil, zero value otherwise.

### GetNodeIdOk

`func (o *NodeRegisterRequest) GetNodeIdOk() (*string, bool)`

GetNodeIdOk returns a tuple with the NodeId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNodeId

`func (o *NodeRegisterRequest) SetNodeId(v string)`

SetNodeId sets NodeId field to given value.


### GetMultiaddr

`func (o *NodeRegisterRequest) GetMultiaddr() string`

GetMultiaddr returns the Multiaddr field if non-nil, zero value otherwise.

### GetMultiaddrOk

`func (o *NodeRegisterRequest) GetMultiaddrOk() (*string, bool)`

GetMultiaddrOk returns a tuple with the Multiaddr field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMultiaddr

`func (o *NodeRegisterRequest) SetMultiaddr(v string)`

SetMultiaddr sets Multiaddr field to given value.


### GetPublicKey

`func (o *NodeRegisterRequest) GetPublicKey() string`

GetPublicKey returns the PublicKey field if non-nil, zero value otherwise.

### GetPublicKeyOk

`func (o *NodeRegisterRequest) GetPublicKeyOk() (*string, bool)`

GetPublicKeyOk returns a tuple with the PublicKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicKey

`func (o *NodeRegisterRequest) SetPublicKey(v string)`

SetPublicKey sets PublicKey field to given value.


### GetCapacityMbps

`func (o *NodeRegisterRequest) GetCapacityMbps() float32`

GetCapacityMbps returns the CapacityMbps field if non-nil, zero value otherwise.

### GetCapacityMbpsOk

`func (o *NodeRegisterRequest) GetCapacityMbpsOk() (*float32, bool)`

GetCapacityMbpsOk returns a tuple with the CapacityMbps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCapacityMbps

`func (o *NodeRegisterRequest) SetCapacityMbps(v float32)`

SetCapacityMbps sets CapacityMbps field to given value.


### GetPricePerMb

`func (o *NodeRegisterRequest) GetPricePerMb() float32`

GetPricePerMb returns the PricePerMb field if non-nil, zero value otherwise.

### GetPricePerMbOk

`func (o *NodeRegisterRequest) GetPricePerMbOk() (*float32, bool)`

GetPricePerMbOk returns a tuple with the PricePerMb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPricePerMb

`func (o *NodeRegisterRequest) SetPricePerMb(v float32)`

SetPricePerMb sets PricePerMb field to given value.

### HasPricePerMb

`func (o *NodeRegisterRequest) HasPricePerMb() bool`

HasPricePerMb returns a boolean if a field has been set.

### GetMetadata

`func (o *NodeRegisterRequest) GetMetadata() map[string]string`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *NodeRegisterRequest) GetMetadataOk() (*map[string]string, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *NodeRegisterRequest) SetMetadata(v map[string]string)`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *NodeRegisterRequest) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


