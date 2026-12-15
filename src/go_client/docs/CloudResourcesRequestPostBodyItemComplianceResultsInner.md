# CloudResourcesRequestPostBodyItemComplianceResultsInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CspPolicyDefinitionId** | **string** | [Required] Unique identifier/compliance namespace for CSP/Resource&#39;s policy definition/compliance check | 
**PolicyDefinitionTitle** | **string** | [Required] Friendly policy/compliance check title. Recommend short title | 
**IsCompliant** | **bool** | [Required] Compliance status of the policy for the identified cloud resource | 
**ComplianceCheckTimestamp** | Pointer to **int64** | [Optional] Unix date format | [optional] 
**Control** | Pointer to **string** | [Optional] Comma separated correlation to Security Control (e.g. exact NIST Control acronym) | [optional] 
**AssessmentProcedure** | Pointer to **string** | [Optional] Comma separated correlation to Assessment Procedure (i.e. CCI number for DoD Control Set) | [optional] 
**ComplianceReason** | Pointer to **string** | [Optional] Reason/comments for compliance result | [optional] 
**PolicyDeploymentName** | Pointer to **string** | [Optional] Name of policy deployment | [optional] 
**PolicyDeploymentVersion** | Pointer to **string** | [Optional] Version of policy deployment | [optional] 
**Severity** | Pointer to **string** | [Optional] Severity value | [optional] 

## Methods

### NewCloudResourcesRequestPostBodyItemComplianceResultsInner

`func NewCloudResourcesRequestPostBodyItemComplianceResultsInner(cspPolicyDefinitionId string, policyDefinitionTitle string, isCompliant bool, ) *CloudResourcesRequestPostBodyItemComplianceResultsInner`

NewCloudResourcesRequestPostBodyItemComplianceResultsInner instantiates a new CloudResourcesRequestPostBodyItemComplianceResultsInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudResourcesRequestPostBodyItemComplianceResultsInnerWithDefaults

`func NewCloudResourcesRequestPostBodyItemComplianceResultsInnerWithDefaults() *CloudResourcesRequestPostBodyItemComplianceResultsInner`

NewCloudResourcesRequestPostBodyItemComplianceResultsInnerWithDefaults instantiates a new CloudResourcesRequestPostBodyItemComplianceResultsInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCspPolicyDefinitionId

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) GetCspPolicyDefinitionId() string`

GetCspPolicyDefinitionId returns the CspPolicyDefinitionId field if non-nil, zero value otherwise.

### GetCspPolicyDefinitionIdOk

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) GetCspPolicyDefinitionIdOk() (*string, bool)`

GetCspPolicyDefinitionIdOk returns a tuple with the CspPolicyDefinitionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCspPolicyDefinitionId

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) SetCspPolicyDefinitionId(v string)`

SetCspPolicyDefinitionId sets CspPolicyDefinitionId field to given value.


### GetPolicyDefinitionTitle

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) GetPolicyDefinitionTitle() string`

GetPolicyDefinitionTitle returns the PolicyDefinitionTitle field if non-nil, zero value otherwise.

### GetPolicyDefinitionTitleOk

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) GetPolicyDefinitionTitleOk() (*string, bool)`

GetPolicyDefinitionTitleOk returns a tuple with the PolicyDefinitionTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPolicyDefinitionTitle

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) SetPolicyDefinitionTitle(v string)`

SetPolicyDefinitionTitle sets PolicyDefinitionTitle field to given value.


### GetIsCompliant

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) GetIsCompliant() bool`

GetIsCompliant returns the IsCompliant field if non-nil, zero value otherwise.

### GetIsCompliantOk

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) GetIsCompliantOk() (*bool, bool)`

GetIsCompliantOk returns a tuple with the IsCompliant field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsCompliant

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) SetIsCompliant(v bool)`

SetIsCompliant sets IsCompliant field to given value.


### GetComplianceCheckTimestamp

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) GetComplianceCheckTimestamp() int64`

GetComplianceCheckTimestamp returns the ComplianceCheckTimestamp field if non-nil, zero value otherwise.

### GetComplianceCheckTimestampOk

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) GetComplianceCheckTimestampOk() (*int64, bool)`

GetComplianceCheckTimestampOk returns a tuple with the ComplianceCheckTimestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComplianceCheckTimestamp

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) SetComplianceCheckTimestamp(v int64)`

SetComplianceCheckTimestamp sets ComplianceCheckTimestamp field to given value.

### HasComplianceCheckTimestamp

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) HasComplianceCheckTimestamp() bool`

HasComplianceCheckTimestamp returns a boolean if a field has been set.

### GetControl

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) GetControl() string`

GetControl returns the Control field if non-nil, zero value otherwise.

### GetControlOk

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) GetControlOk() (*string, bool)`

GetControlOk returns a tuple with the Control field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetControl

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) SetControl(v string)`

SetControl sets Control field to given value.

### HasControl

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) HasControl() bool`

HasControl returns a boolean if a field has been set.

### GetAssessmentProcedure

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) GetAssessmentProcedure() string`

GetAssessmentProcedure returns the AssessmentProcedure field if non-nil, zero value otherwise.

### GetAssessmentProcedureOk

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) GetAssessmentProcedureOk() (*string, bool)`

GetAssessmentProcedureOk returns a tuple with the AssessmentProcedure field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssessmentProcedure

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) SetAssessmentProcedure(v string)`

SetAssessmentProcedure sets AssessmentProcedure field to given value.

### HasAssessmentProcedure

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) HasAssessmentProcedure() bool`

HasAssessmentProcedure returns a boolean if a field has been set.

### GetComplianceReason

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) GetComplianceReason() string`

GetComplianceReason returns the ComplianceReason field if non-nil, zero value otherwise.

### GetComplianceReasonOk

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) GetComplianceReasonOk() (*string, bool)`

GetComplianceReasonOk returns a tuple with the ComplianceReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComplianceReason

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) SetComplianceReason(v string)`

SetComplianceReason sets ComplianceReason field to given value.

### HasComplianceReason

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) HasComplianceReason() bool`

HasComplianceReason returns a boolean if a field has been set.

### GetPolicyDeploymentName

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) GetPolicyDeploymentName() string`

GetPolicyDeploymentName returns the PolicyDeploymentName field if non-nil, zero value otherwise.

### GetPolicyDeploymentNameOk

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) GetPolicyDeploymentNameOk() (*string, bool)`

GetPolicyDeploymentNameOk returns a tuple with the PolicyDeploymentName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPolicyDeploymentName

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) SetPolicyDeploymentName(v string)`

SetPolicyDeploymentName sets PolicyDeploymentName field to given value.

### HasPolicyDeploymentName

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) HasPolicyDeploymentName() bool`

HasPolicyDeploymentName returns a boolean if a field has been set.

### GetPolicyDeploymentVersion

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) GetPolicyDeploymentVersion() string`

GetPolicyDeploymentVersion returns the PolicyDeploymentVersion field if non-nil, zero value otherwise.

### GetPolicyDeploymentVersionOk

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) GetPolicyDeploymentVersionOk() (*string, bool)`

GetPolicyDeploymentVersionOk returns a tuple with the PolicyDeploymentVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPolicyDeploymentVersion

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) SetPolicyDeploymentVersion(v string)`

SetPolicyDeploymentVersion sets PolicyDeploymentVersion field to given value.

### HasPolicyDeploymentVersion

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) HasPolicyDeploymentVersion() bool`

HasPolicyDeploymentVersion returns a boolean if a field has been set.

### GetSeverity

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) GetSeverity() string`

GetSeverity returns the Severity field if non-nil, zero value otherwise.

### GetSeverityOk

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) GetSeverityOk() (*string, bool)`

GetSeverityOk returns a tuple with the Severity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeverity

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) SetSeverity(v string)`

SetSeverity sets Severity field to given value.

### HasSeverity

`func (o *CloudResourcesRequestPostBodyItemComplianceResultsInner) HasSeverity() bool`

HasSeverity returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


