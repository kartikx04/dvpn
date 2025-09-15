# BandwidthAssignment

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AssignmentId** | Pointer to **string** |  | [optional] 
**UserId** | Pointer to **string** |  | [optional] 
**Providers** | Pointer to [**[]AssignedProvider**](AssignedProvider.md) |  | [optional] 
**TotalEstimatedTokens** | Pointer to **float32** |  | [optional] 
**PeakInfo** | Pointer to [**PeakInfo**](PeakInfo.md) |  | [optional] 
**CreatedAt** | Pointer to **time.Time** |  | [optional] 

## Methods

### NewBandwidthAssignment

`func NewBandwidthAssignment() *BandwidthAssignment`

NewBandwidthAssignment instantiates a new BandwidthAssignment object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBandwidthAssignmentWithDefaults

`func NewBandwidthAssignmentWithDefaults() *BandwidthAssignment`

NewBandwidthAssignmentWithDefaults instantiates a new BandwidthAssignment object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAssignmentId

`func (o *BandwidthAssignment) GetAssignmentId() string`

GetAssignmentId returns the AssignmentId field if non-nil, zero value otherwise.

### GetAssignmentIdOk

`func (o *BandwidthAssignment) GetAssignmentIdOk() (*string, bool)`

GetAssignmentIdOk returns a tuple with the AssignmentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssignmentId

`func (o *BandwidthAssignment) SetAssignmentId(v string)`

SetAssignmentId sets AssignmentId field to given value.

### HasAssignmentId

`func (o *BandwidthAssignment) HasAssignmentId() bool`

HasAssignmentId returns a boolean if a field has been set.

### GetUserId

`func (o *BandwidthAssignment) GetUserId() string`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *BandwidthAssignment) GetUserIdOk() (*string, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *BandwidthAssignment) SetUserId(v string)`

SetUserId sets UserId field to given value.

### HasUserId

`func (o *BandwidthAssignment) HasUserId() bool`

HasUserId returns a boolean if a field has been set.

### GetProviders

`func (o *BandwidthAssignment) GetProviders() []AssignedProvider`

GetProviders returns the Providers field if non-nil, zero value otherwise.

### GetProvidersOk

`func (o *BandwidthAssignment) GetProvidersOk() (*[]AssignedProvider, bool)`

GetProvidersOk returns a tuple with the Providers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviders

`func (o *BandwidthAssignment) SetProviders(v []AssignedProvider)`

SetProviders sets Providers field to given value.

### HasProviders

`func (o *BandwidthAssignment) HasProviders() bool`

HasProviders returns a boolean if a field has been set.

### GetTotalEstimatedTokens

`func (o *BandwidthAssignment) GetTotalEstimatedTokens() float32`

GetTotalEstimatedTokens returns the TotalEstimatedTokens field if non-nil, zero value otherwise.

### GetTotalEstimatedTokensOk

`func (o *BandwidthAssignment) GetTotalEstimatedTokensOk() (*float32, bool)`

GetTotalEstimatedTokensOk returns a tuple with the TotalEstimatedTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalEstimatedTokens

`func (o *BandwidthAssignment) SetTotalEstimatedTokens(v float32)`

SetTotalEstimatedTokens sets TotalEstimatedTokens field to given value.

### HasTotalEstimatedTokens

`func (o *BandwidthAssignment) HasTotalEstimatedTokens() bool`

HasTotalEstimatedTokens returns a boolean if a field has been set.

### GetPeakInfo

`func (o *BandwidthAssignment) GetPeakInfo() PeakInfo`

GetPeakInfo returns the PeakInfo field if non-nil, zero value otherwise.

### GetPeakInfoOk

`func (o *BandwidthAssignment) GetPeakInfoOk() (*PeakInfo, bool)`

GetPeakInfoOk returns a tuple with the PeakInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPeakInfo

`func (o *BandwidthAssignment) SetPeakInfo(v PeakInfo)`

SetPeakInfo sets PeakInfo field to given value.

### HasPeakInfo

`func (o *BandwidthAssignment) HasPeakInfo() bool`

HasPeakInfo returns a boolean if a field has been set.

### GetCreatedAt

`func (o *BandwidthAssignment) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *BandwidthAssignment) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *BandwidthAssignment) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *BandwidthAssignment) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


