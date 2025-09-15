# UsageReport

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AssignmentId** | **string** |  | 
**NodeId** | **string** |  | 
**UserId** | **string** |  | 
**ConsumedMb** | **float32** |  | 
**StartTime** | **time.Time** |  | 
**EndTime** | **time.Time** |  | 
**ReceiptSignature** | **string** | signed receipt by the provider (base64 or hex) | 

## Methods

### NewUsageReport

`func NewUsageReport(assignmentId string, nodeId string, userId string, consumedMb float32, startTime time.Time, endTime time.Time, receiptSignature string, ) *UsageReport`

NewUsageReport instantiates a new UsageReport object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUsageReportWithDefaults

`func NewUsageReportWithDefaults() *UsageReport`

NewUsageReportWithDefaults instantiates a new UsageReport object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAssignmentId

`func (o *UsageReport) GetAssignmentId() string`

GetAssignmentId returns the AssignmentId field if non-nil, zero value otherwise.

### GetAssignmentIdOk

`func (o *UsageReport) GetAssignmentIdOk() (*string, bool)`

GetAssignmentIdOk returns a tuple with the AssignmentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssignmentId

`func (o *UsageReport) SetAssignmentId(v string)`

SetAssignmentId sets AssignmentId field to given value.


### GetNodeId

`func (o *UsageReport) GetNodeId() string`

GetNodeId returns the NodeId field if non-nil, zero value otherwise.

### GetNodeIdOk

`func (o *UsageReport) GetNodeIdOk() (*string, bool)`

GetNodeIdOk returns a tuple with the NodeId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNodeId

`func (o *UsageReport) SetNodeId(v string)`

SetNodeId sets NodeId field to given value.


### GetUserId

`func (o *UsageReport) GetUserId() string`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *UsageReport) GetUserIdOk() (*string, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *UsageReport) SetUserId(v string)`

SetUserId sets UserId field to given value.


### GetConsumedMb

`func (o *UsageReport) GetConsumedMb() float32`

GetConsumedMb returns the ConsumedMb field if non-nil, zero value otherwise.

### GetConsumedMbOk

`func (o *UsageReport) GetConsumedMbOk() (*float32, bool)`

GetConsumedMbOk returns a tuple with the ConsumedMb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConsumedMb

`func (o *UsageReport) SetConsumedMb(v float32)`

SetConsumedMb sets ConsumedMb field to given value.


### GetStartTime

`func (o *UsageReport) GetStartTime() time.Time`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *UsageReport) GetStartTimeOk() (*time.Time, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *UsageReport) SetStartTime(v time.Time)`

SetStartTime sets StartTime field to given value.


### GetEndTime

`func (o *UsageReport) GetEndTime() time.Time`

GetEndTime returns the EndTime field if non-nil, zero value otherwise.

### GetEndTimeOk

`func (o *UsageReport) GetEndTimeOk() (*time.Time, bool)`

GetEndTimeOk returns a tuple with the EndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTime

`func (o *UsageReport) SetEndTime(v time.Time)`

SetEndTime sets EndTime field to given value.


### GetReceiptSignature

`func (o *UsageReport) GetReceiptSignature() string`

GetReceiptSignature returns the ReceiptSignature field if non-nil, zero value otherwise.

### GetReceiptSignatureOk

`func (o *UsageReport) GetReceiptSignatureOk() (*string, bool)`

GetReceiptSignatureOk returns a tuple with the ReceiptSignature field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReceiptSignature

`func (o *UsageReport) SetReceiptSignature(v string)`

SetReceiptSignature sets ReceiptSignature field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


