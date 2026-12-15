# TestResultsRequestPostBodyItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TestedBy** | **string** | [Required] Last Name, First Name. 100 Characters. | 
**TestDate** | **int64** | [Required] Unix time format. | 
**Description** | **string** | [Required] Include description of test result. 4000 Characters. | 
**ComplianceStatus** | **string** | [Required] Test result compliance status | 
**AssessmentProcedure** | **string** | [Required] The Security Control Assessment Procedure being assessed. | 

## Methods

### NewTestResultsRequestPostBodyItem

`func NewTestResultsRequestPostBodyItem(testedBy string, testDate int64, description string, complianceStatus string, assessmentProcedure string, ) *TestResultsRequestPostBodyItem`

NewTestResultsRequestPostBodyItem instantiates a new TestResultsRequestPostBodyItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTestResultsRequestPostBodyItemWithDefaults

`func NewTestResultsRequestPostBodyItemWithDefaults() *TestResultsRequestPostBodyItem`

NewTestResultsRequestPostBodyItemWithDefaults instantiates a new TestResultsRequestPostBodyItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTestedBy

`func (o *TestResultsRequestPostBodyItem) GetTestedBy() string`

GetTestedBy returns the TestedBy field if non-nil, zero value otherwise.

### GetTestedByOk

`func (o *TestResultsRequestPostBodyItem) GetTestedByOk() (*string, bool)`

GetTestedByOk returns a tuple with the TestedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestedBy

`func (o *TestResultsRequestPostBodyItem) SetTestedBy(v string)`

SetTestedBy sets TestedBy field to given value.


### GetTestDate

`func (o *TestResultsRequestPostBodyItem) GetTestDate() int64`

GetTestDate returns the TestDate field if non-nil, zero value otherwise.

### GetTestDateOk

`func (o *TestResultsRequestPostBodyItem) GetTestDateOk() (*int64, bool)`

GetTestDateOk returns a tuple with the TestDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestDate

`func (o *TestResultsRequestPostBodyItem) SetTestDate(v int64)`

SetTestDate sets TestDate field to given value.


### GetDescription

`func (o *TestResultsRequestPostBodyItem) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *TestResultsRequestPostBodyItem) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *TestResultsRequestPostBodyItem) SetDescription(v string)`

SetDescription sets Description field to given value.


### GetComplianceStatus

`func (o *TestResultsRequestPostBodyItem) GetComplianceStatus() string`

GetComplianceStatus returns the ComplianceStatus field if non-nil, zero value otherwise.

### GetComplianceStatusOk

`func (o *TestResultsRequestPostBodyItem) GetComplianceStatusOk() (*string, bool)`

GetComplianceStatusOk returns a tuple with the ComplianceStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComplianceStatus

`func (o *TestResultsRequestPostBodyItem) SetComplianceStatus(v string)`

SetComplianceStatus sets ComplianceStatus field to given value.


### GetAssessmentProcedure

`func (o *TestResultsRequestPostBodyItem) GetAssessmentProcedure() string`

GetAssessmentProcedure returns the AssessmentProcedure field if non-nil, zero value otherwise.

### GetAssessmentProcedureOk

`func (o *TestResultsRequestPostBodyItem) GetAssessmentProcedureOk() (*string, bool)`

GetAssessmentProcedureOk returns a tuple with the AssessmentProcedure field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssessmentProcedure

`func (o *TestResultsRequestPostBodyItem) SetAssessmentProcedure(v string)`

SetAssessmentProcedure sets AssessmentProcedure field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


