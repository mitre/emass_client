# MilestonesRequestPutBodyItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MilestoneId** | **int64** | [Required] Unique milestone identifier. | 
**Description** | **string** | [Required] Provide a description of the milestone. | 
**ScheduledCompletionDate** | **int64** | [Required] Unix date format. | 

## Methods

### NewMilestonesRequestPutBodyItem

`func NewMilestonesRequestPutBodyItem(milestoneId int64, description string, scheduledCompletionDate int64, ) *MilestonesRequestPutBodyItem`

NewMilestonesRequestPutBodyItem instantiates a new MilestonesRequestPutBodyItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMilestonesRequestPutBodyItemWithDefaults

`func NewMilestonesRequestPutBodyItemWithDefaults() *MilestonesRequestPutBodyItem`

NewMilestonesRequestPutBodyItemWithDefaults instantiates a new MilestonesRequestPutBodyItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMilestoneId

`func (o *MilestonesRequestPutBodyItem) GetMilestoneId() int64`

GetMilestoneId returns the MilestoneId field if non-nil, zero value otherwise.

### GetMilestoneIdOk

`func (o *MilestonesRequestPutBodyItem) GetMilestoneIdOk() (*int64, bool)`

GetMilestoneIdOk returns a tuple with the MilestoneId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMilestoneId

`func (o *MilestonesRequestPutBodyItem) SetMilestoneId(v int64)`

SetMilestoneId sets MilestoneId field to given value.


### GetDescription

`func (o *MilestonesRequestPutBodyItem) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *MilestonesRequestPutBodyItem) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *MilestonesRequestPutBodyItem) SetDescription(v string)`

SetDescription sets Description field to given value.


### GetScheduledCompletionDate

`func (o *MilestonesRequestPutBodyItem) GetScheduledCompletionDate() int64`

GetScheduledCompletionDate returns the ScheduledCompletionDate field if non-nil, zero value otherwise.

### GetScheduledCompletionDateOk

`func (o *MilestonesRequestPutBodyItem) GetScheduledCompletionDateOk() (*int64, bool)`

GetScheduledCompletionDateOk returns a tuple with the ScheduledCompletionDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduledCompletionDate

`func (o *MilestonesRequestPutBodyItem) SetScheduledCompletionDate(v int64)`

SetScheduledCompletionDate sets ScheduledCompletionDate field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


