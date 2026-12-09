# CacRequestPostBodyItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ControlAcronym** | **string** | [Required] System acronym name. | 
**Comments** | Pointer to **string** | [Conditional] Control Approval Chain comments - 2000 Characters. | [optional] 

## Methods

### NewCacRequestPostBodyItem

`func NewCacRequestPostBodyItem(controlAcronym string, ) *CacRequestPostBodyItem`

NewCacRequestPostBodyItem instantiates a new CacRequestPostBodyItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCacRequestPostBodyItemWithDefaults

`func NewCacRequestPostBodyItemWithDefaults() *CacRequestPostBodyItem`

NewCacRequestPostBodyItemWithDefaults instantiates a new CacRequestPostBodyItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetControlAcronym

`func (o *CacRequestPostBodyItem) GetControlAcronym() string`

GetControlAcronym returns the ControlAcronym field if non-nil, zero value otherwise.

### GetControlAcronymOk

`func (o *CacRequestPostBodyItem) GetControlAcronymOk() (*string, bool)`

GetControlAcronymOk returns a tuple with the ControlAcronym field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetControlAcronym

`func (o *CacRequestPostBodyItem) SetControlAcronym(v string)`

SetControlAcronym sets ControlAcronym field to given value.


### GetComments

`func (o *CacRequestPostBodyItem) GetComments() string`

GetComments returns the Comments field if non-nil, zero value otherwise.

### GetCommentsOk

`func (o *CacRequestPostBodyItem) GetCommentsOk() (*string, bool)`

GetCommentsOk returns a tuple with the Comments field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComments

`func (o *CacRequestPostBodyItem) SetComments(v string)`

SetComments sets Comments field to given value.

### HasComments

`func (o *CacRequestPostBodyItem) HasComments() bool`

HasComments returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


