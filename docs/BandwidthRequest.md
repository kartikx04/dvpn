# BandwidthRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**UserId** | **string** |  | 
**RequestedMb** | **float32** | requested total data in MB | 
**MaxSpendTokens** | Pointer to **float32** | maximum tokens user is willing to spend | [optional] 
**PreferredNodes** | Pointer to **[]string** | optional list of nodeIds preferred | [optional] 

## Methods

### NewBandwidthRequest

`func NewBandwidthRequest(userId string, requestedMb float32, ) *BandwidthRequest`

NewBandwidthRequest instantiates a new BandwidthRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBandwidthRequestWithDefaults

`func NewBandwidthRequestWithDefaults() *BandwidthRequest`

NewBandwidthRequestWithDefaults instantiates a new BandwidthRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUserId

`func (o *BandwidthRequest) GetUserId() string`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *BandwidthRequest) GetUserIdOk() (*string, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *BandwidthRequest) SetUserId(v string)`

SetUserId sets UserId field to given value.


### GetRequestedMb

`func (o *BandwidthRequest) GetRequestedMb() float32`

GetRequestedMb returns the RequestedMb field if non-nil, zero value otherwise.

### GetRequestedMbOk

`func (o *BandwidthRequest) GetRequestedMbOk() (*float32, bool)`

GetRequestedMbOk returns a tuple with the RequestedMb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestedMb

`func (o *BandwidthRequest) SetRequestedMb(v float32)`

SetRequestedMb sets RequestedMb field to given value.


### GetMaxSpendTokens

`func (o *BandwidthRequest) GetMaxSpendTokens() float32`

GetMaxSpendTokens returns the MaxSpendTokens field if non-nil, zero value otherwise.

### GetMaxSpendTokensOk

`func (o *BandwidthRequest) GetMaxSpendTokensOk() (*float32, bool)`

GetMaxSpendTokensOk returns a tuple with the MaxSpendTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxSpendTokens

`func (o *BandwidthRequest) SetMaxSpendTokens(v float32)`

SetMaxSpendTokens sets MaxSpendTokens field to given value.

### HasMaxSpendTokens

`func (o *BandwidthRequest) HasMaxSpendTokens() bool`

HasMaxSpendTokens returns a boolean if a field has been set.

### GetPreferredNodes

`func (o *BandwidthRequest) GetPreferredNodes() []string`

GetPreferredNodes returns the PreferredNodes field if non-nil, zero value otherwise.

### GetPreferredNodesOk

`func (o *BandwidthRequest) GetPreferredNodesOk() (*[]string, bool)`

GetPreferredNodesOk returns a tuple with the PreferredNodes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreferredNodes

`func (o *BandwidthRequest) SetPreferredNodes(v []string)`

SetPreferredNodes sets PreferredNodes field to given value.

### HasPreferredNodes

`func (o *BandwidthRequest) HasPreferredNodes() bool`

HasPreferredNodes returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


