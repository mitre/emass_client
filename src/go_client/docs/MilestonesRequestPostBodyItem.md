# MilestonesRequestPostBodyItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | **string** | [Required] Provide a description of the milestone. | 
**ScheduledCompletionDate** | **int64** | [Required] Unix date format. | 

## Methods

### NewMilestonesRequestPostBodyItem

`func NewMilestonesRequestPostBodyItem(description string, scheduledCompletionDate int64, ) *MilestonesRequestPostBodyItem`

NewMilestonesRequestPostBodyItem instantiates a new MilestonesRequestPostBodyItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMilestonesRequestPostBodyItemWithDefaults

`func NewMilestonesRequestPostBodyItemWithDefaults() *MilestonesRequestPostBodyItem`

NewMilestonesRequestPostBodyItemWithDefaults instantiates a new MilestonesRequestPostBodyItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *MilestonesRequestPostBodyItem) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *MilestonesRequestPostBodyItem) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *MilestonesRequestPostBodyItem) SetDescription(v string)`

SetDescription sets Description field to given value.


### GetScheduledCompletionDate

`func (o *MilestonesRequestPostBodyItem) GetScheduledCompletionDate() int64`

GetScheduledCompletionDate returns the ScheduledCompletionDate field if non-nil, zero value otherwise.

### GetScheduledCompletionDateOk

`func (o *MilestonesRequestPostBodyItem) GetScheduledCompletionDateOk() (*int64, bool)`

GetScheduledCompletionDateOk returns a tuple with the ScheduledCompletionDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduledCompletionDate

`func (o *MilestonesRequestPostBodyItem) SetScheduledCompletionDate(v int64)`

SetScheduledCompletionDate sets ScheduledCompletionDate field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


