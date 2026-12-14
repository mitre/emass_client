# ControlsRequestPutBodyItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Acronym** | Pointer to **string** | [Required] Acronym of the system record. | [optional] 
**ResponsibleEntities** | Pointer to **string** | [Required] Include written description of Responsible Entities that are responsible for the Security Control. Character Limit 2,000. | [optional] 
**ControlDesignation** | Pointer to **string** | [Required] Control designations | [optional] 
**EstimatedCompletionDate** | Pointer to **int64** | [Required] Field is required for Implementation Plan. Unix time format. | [optional] 
**ImplementationNarrative** | Pointer to **string** | [Required] Includes security control comments. Character Limit 2,000. | [optional] 
**CommonControlProvider** | Pointer to **NullableString** | [Conditional] Indicate the type of Common Control Provider for an Inherited Security Control. | [optional] 
**NaJustification** | Pointer to **NullableString** | [Conditional] Provide justification for Security Controls deemed Not Applicable to the system. | [optional] 
**SlcmCriticality** | Pointer to **NullableString** | [Conditional] Criticality of Security Control regarding SLCM. Character Limit &#x3D; 2,000. | [optional] 
**SlcmFrequency** | Pointer to **NullableString** | [Conditional] SLCM frequency | [optional] 
**SlcmMethod** | Pointer to **NullableString** | [Conditional] SLCM method utilized | [optional] 
**SlcmReporting** | Pointer to **NullableString** | [Conditional] Method for reporting Security Control for SLCM. Character Limit &#x3D; 2,000. | [optional] 
**SlcmTracking** | Pointer to **NullableString** | [Conditional] How Non-Compliant Security Controls will be tracked for SLCM. Character Limit &#x3D; 2,000. | [optional] 
**SlcmComments** | Pointer to **NullableString** | [Conditional] Additional comments for Security Control regarding SLCM. Character Limit &#x3D; 4,000. | [optional] 
**ImplementationStatus** | Pointer to **NullableString** | [Optional] Implementation Status of the Security Control for the information system. | [optional] 
**Severity** | Pointer to **NullableString** | [Optional] Values include the following options (Very Low, Low, Moderate,High,Very High) | [optional] 
**VulnerabiltySummary** | Pointer to **NullableString** | [Optional] Include vulnerability summary. Character Limit &#x3D; 2,000. | [optional] 
**Recommendations** | Pointer to **NullableString** | [Optional] Include recommendations. Character Limit &#x3D; 2,000. | [optional] 
**RelevanceOfThreat** | Pointer to **NullableString** | [Optional] Values include the following options (Very Low, Low, Moderate,High,Very High) | [optional] 
**Likelihood** | Pointer to **NullableString** | [Optional] Values include the following options (Very Low, Low, Moderate,High,Very High) | [optional] 
**Impact** | Pointer to **NullableString** | [Optional] Values include the following options (Very Low, Low, Moderate,High,Very High) | [optional] 
**ImpactDescription** | Pointer to **NullableString** | [Optional] Include description of Security Control&#39;s impact. | [optional] 
**ResidualRiskLevel** | Pointer to **NullableString** | [Optional] Values include the following options (Very Low, Low, Moderate,High,Very High) | [optional] 
**TestMethod** | Pointer to **NullableString** | [Optional] Identifies the assessment method / combination that will determine if the security requirements are implemented correctly. | [optional] 
**Mitigations** | Pointer to **NullableString** | [Optional] Identify any mitigations in place for the Non-Compliant Security Control&#39;s vulnerabilities. Character Limit &#x3D; 2,000. | [optional] 
**ApplicationLayer** | Pointer to **NullableString** | [Optional] If the Financial Management (Navy) overlay is applied to the system, this field appears and can be populated. Character Limit &#x3D; 2,000. Navy only. | [optional] 
**DatabaseLayer** | Pointer to **NullableString** | [Optional] If the Financial Management (Navy) overlay is applied to the system, this field appears and can be populated. Navy only. | [optional] 
**OperatingSystemLayer** | Pointer to **NullableString** | [Optional] If the Financial Management (Navy) overlay is applied to the system, this field appears and can be populated. Navy only. | [optional] 
**Name** | Pointer to **NullableString** | [Read-only] Name of the system record. | [optional] 
**Ccis** | Pointer to **NullableString** | [Read-only] Comma separated list of CCIs associated with the control. | [optional] 
**IsInherited** | Pointer to **NullableBool** | [Read-only] Indicates whether a control is inherited. | [optional] 
**ModifiedByOverlays** | Pointer to **NullableString** | [Read-only] List of overlays that affect the control. | [optional] 
**IncludedStatus** | Pointer to **NullableString** | [Read-only] Indicates the manner by which a control was included in the system&#39;s categorization. | [optional] 
**ComplianceStatus** | Pointer to **NullableString** | [Read-only] Compliance of the control. | [optional] 

## Methods

### NewControlsRequestPutBodyItem

`func NewControlsRequestPutBodyItem() *ControlsRequestPutBodyItem`

NewControlsRequestPutBodyItem instantiates a new ControlsRequestPutBodyItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewControlsRequestPutBodyItemWithDefaults

`func NewControlsRequestPutBodyItemWithDefaults() *ControlsRequestPutBodyItem`

NewControlsRequestPutBodyItemWithDefaults instantiates a new ControlsRequestPutBodyItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAcronym

`func (o *ControlsRequestPutBodyItem) GetAcronym() string`

GetAcronym returns the Acronym field if non-nil, zero value otherwise.

### GetAcronymOk

`func (o *ControlsRequestPutBodyItem) GetAcronymOk() (*string, bool)`

GetAcronymOk returns a tuple with the Acronym field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAcronym

`func (o *ControlsRequestPutBodyItem) SetAcronym(v string)`

SetAcronym sets Acronym field to given value.

### HasAcronym

`func (o *ControlsRequestPutBodyItem) HasAcronym() bool`

HasAcronym returns a boolean if a field has been set.

### GetResponsibleEntities

`func (o *ControlsRequestPutBodyItem) GetResponsibleEntities() string`

GetResponsibleEntities returns the ResponsibleEntities field if non-nil, zero value otherwise.

### GetResponsibleEntitiesOk

`func (o *ControlsRequestPutBodyItem) GetResponsibleEntitiesOk() (*string, bool)`

GetResponsibleEntitiesOk returns a tuple with the ResponsibleEntities field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponsibleEntities

`func (o *ControlsRequestPutBodyItem) SetResponsibleEntities(v string)`

SetResponsibleEntities sets ResponsibleEntities field to given value.

### HasResponsibleEntities

`func (o *ControlsRequestPutBodyItem) HasResponsibleEntities() bool`

HasResponsibleEntities returns a boolean if a field has been set.

### GetControlDesignation

`func (o *ControlsRequestPutBodyItem) GetControlDesignation() string`

GetControlDesignation returns the ControlDesignation field if non-nil, zero value otherwise.

### GetControlDesignationOk

`func (o *ControlsRequestPutBodyItem) GetControlDesignationOk() (*string, bool)`

GetControlDesignationOk returns a tuple with the ControlDesignation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetControlDesignation

`func (o *ControlsRequestPutBodyItem) SetControlDesignation(v string)`

SetControlDesignation sets ControlDesignation field to given value.

### HasControlDesignation

`func (o *ControlsRequestPutBodyItem) HasControlDesignation() bool`

HasControlDesignation returns a boolean if a field has been set.

### GetEstimatedCompletionDate

`func (o *ControlsRequestPutBodyItem) GetEstimatedCompletionDate() int64`

GetEstimatedCompletionDate returns the EstimatedCompletionDate field if non-nil, zero value otherwise.

### GetEstimatedCompletionDateOk

`func (o *ControlsRequestPutBodyItem) GetEstimatedCompletionDateOk() (*int64, bool)`

GetEstimatedCompletionDateOk returns a tuple with the EstimatedCompletionDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEstimatedCompletionDate

`func (o *ControlsRequestPutBodyItem) SetEstimatedCompletionDate(v int64)`

SetEstimatedCompletionDate sets EstimatedCompletionDate field to given value.

### HasEstimatedCompletionDate

`func (o *ControlsRequestPutBodyItem) HasEstimatedCompletionDate() bool`

HasEstimatedCompletionDate returns a boolean if a field has been set.

### GetImplementationNarrative

`func (o *ControlsRequestPutBodyItem) GetImplementationNarrative() string`

GetImplementationNarrative returns the ImplementationNarrative field if non-nil, zero value otherwise.

### GetImplementationNarrativeOk

`func (o *ControlsRequestPutBodyItem) GetImplementationNarrativeOk() (*string, bool)`

GetImplementationNarrativeOk returns a tuple with the ImplementationNarrative field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImplementationNarrative

`func (o *ControlsRequestPutBodyItem) SetImplementationNarrative(v string)`

SetImplementationNarrative sets ImplementationNarrative field to given value.

### HasImplementationNarrative

`func (o *ControlsRequestPutBodyItem) HasImplementationNarrative() bool`

HasImplementationNarrative returns a boolean if a field has been set.

### GetCommonControlProvider

`func (o *ControlsRequestPutBodyItem) GetCommonControlProvider() string`

GetCommonControlProvider returns the CommonControlProvider field if non-nil, zero value otherwise.

### GetCommonControlProviderOk

`func (o *ControlsRequestPutBodyItem) GetCommonControlProviderOk() (*string, bool)`

GetCommonControlProviderOk returns a tuple with the CommonControlProvider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommonControlProvider

`func (o *ControlsRequestPutBodyItem) SetCommonControlProvider(v string)`

SetCommonControlProvider sets CommonControlProvider field to given value.

### HasCommonControlProvider

`func (o *ControlsRequestPutBodyItem) HasCommonControlProvider() bool`

HasCommonControlProvider returns a boolean if a field has been set.

### SetCommonControlProviderNil

`func (o *ControlsRequestPutBodyItem) SetCommonControlProviderNil(b bool)`

 SetCommonControlProviderNil sets the value for CommonControlProvider to be an explicit nil

### UnsetCommonControlProvider
`func (o *ControlsRequestPutBodyItem) UnsetCommonControlProvider()`

UnsetCommonControlProvider ensures that no value is present for CommonControlProvider, not even an explicit nil
### GetNaJustification

`func (o *ControlsRequestPutBodyItem) GetNaJustification() string`

GetNaJustification returns the NaJustification field if non-nil, zero value otherwise.

### GetNaJustificationOk

`func (o *ControlsRequestPutBodyItem) GetNaJustificationOk() (*string, bool)`

GetNaJustificationOk returns a tuple with the NaJustification field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNaJustification

`func (o *ControlsRequestPutBodyItem) SetNaJustification(v string)`

SetNaJustification sets NaJustification field to given value.

### HasNaJustification

`func (o *ControlsRequestPutBodyItem) HasNaJustification() bool`

HasNaJustification returns a boolean if a field has been set.

### SetNaJustificationNil

`func (o *ControlsRequestPutBodyItem) SetNaJustificationNil(b bool)`

 SetNaJustificationNil sets the value for NaJustification to be an explicit nil

### UnsetNaJustification
`func (o *ControlsRequestPutBodyItem) UnsetNaJustification()`

UnsetNaJustification ensures that no value is present for NaJustification, not even an explicit nil
### GetSlcmCriticality

`func (o *ControlsRequestPutBodyItem) GetSlcmCriticality() string`

GetSlcmCriticality returns the SlcmCriticality field if non-nil, zero value otherwise.

### GetSlcmCriticalityOk

`func (o *ControlsRequestPutBodyItem) GetSlcmCriticalityOk() (*string, bool)`

GetSlcmCriticalityOk returns a tuple with the SlcmCriticality field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSlcmCriticality

`func (o *ControlsRequestPutBodyItem) SetSlcmCriticality(v string)`

SetSlcmCriticality sets SlcmCriticality field to given value.

### HasSlcmCriticality

`func (o *ControlsRequestPutBodyItem) HasSlcmCriticality() bool`

HasSlcmCriticality returns a boolean if a field has been set.

### SetSlcmCriticalityNil

`func (o *ControlsRequestPutBodyItem) SetSlcmCriticalityNil(b bool)`

 SetSlcmCriticalityNil sets the value for SlcmCriticality to be an explicit nil

### UnsetSlcmCriticality
`func (o *ControlsRequestPutBodyItem) UnsetSlcmCriticality()`

UnsetSlcmCriticality ensures that no value is present for SlcmCriticality, not even an explicit nil
### GetSlcmFrequency

`func (o *ControlsRequestPutBodyItem) GetSlcmFrequency() string`

GetSlcmFrequency returns the SlcmFrequency field if non-nil, zero value otherwise.

### GetSlcmFrequencyOk

`func (o *ControlsRequestPutBodyItem) GetSlcmFrequencyOk() (*string, bool)`

GetSlcmFrequencyOk returns a tuple with the SlcmFrequency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSlcmFrequency

`func (o *ControlsRequestPutBodyItem) SetSlcmFrequency(v string)`

SetSlcmFrequency sets SlcmFrequency field to given value.

### HasSlcmFrequency

`func (o *ControlsRequestPutBodyItem) HasSlcmFrequency() bool`

HasSlcmFrequency returns a boolean if a field has been set.

### SetSlcmFrequencyNil

`func (o *ControlsRequestPutBodyItem) SetSlcmFrequencyNil(b bool)`

 SetSlcmFrequencyNil sets the value for SlcmFrequency to be an explicit nil

### UnsetSlcmFrequency
`func (o *ControlsRequestPutBodyItem) UnsetSlcmFrequency()`

UnsetSlcmFrequency ensures that no value is present for SlcmFrequency, not even an explicit nil
### GetSlcmMethod

`func (o *ControlsRequestPutBodyItem) GetSlcmMethod() string`

GetSlcmMethod returns the SlcmMethod field if non-nil, zero value otherwise.

### GetSlcmMethodOk

`func (o *ControlsRequestPutBodyItem) GetSlcmMethodOk() (*string, bool)`

GetSlcmMethodOk returns a tuple with the SlcmMethod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSlcmMethod

`func (o *ControlsRequestPutBodyItem) SetSlcmMethod(v string)`

SetSlcmMethod sets SlcmMethod field to given value.

### HasSlcmMethod

`func (o *ControlsRequestPutBodyItem) HasSlcmMethod() bool`

HasSlcmMethod returns a boolean if a field has been set.

### SetSlcmMethodNil

`func (o *ControlsRequestPutBodyItem) SetSlcmMethodNil(b bool)`

 SetSlcmMethodNil sets the value for SlcmMethod to be an explicit nil

### UnsetSlcmMethod
`func (o *ControlsRequestPutBodyItem) UnsetSlcmMethod()`

UnsetSlcmMethod ensures that no value is present for SlcmMethod, not even an explicit nil
### GetSlcmReporting

`func (o *ControlsRequestPutBodyItem) GetSlcmReporting() string`

GetSlcmReporting returns the SlcmReporting field if non-nil, zero value otherwise.

### GetSlcmReportingOk

`func (o *ControlsRequestPutBodyItem) GetSlcmReportingOk() (*string, bool)`

GetSlcmReportingOk returns a tuple with the SlcmReporting field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSlcmReporting

`func (o *ControlsRequestPutBodyItem) SetSlcmReporting(v string)`

SetSlcmReporting sets SlcmReporting field to given value.

### HasSlcmReporting

`func (o *ControlsRequestPutBodyItem) HasSlcmReporting() bool`

HasSlcmReporting returns a boolean if a field has been set.

### SetSlcmReportingNil

`func (o *ControlsRequestPutBodyItem) SetSlcmReportingNil(b bool)`

 SetSlcmReportingNil sets the value for SlcmReporting to be an explicit nil

### UnsetSlcmReporting
`func (o *ControlsRequestPutBodyItem) UnsetSlcmReporting()`

UnsetSlcmReporting ensures that no value is present for SlcmReporting, not even an explicit nil
### GetSlcmTracking

`func (o *ControlsRequestPutBodyItem) GetSlcmTracking() string`

GetSlcmTracking returns the SlcmTracking field if non-nil, zero value otherwise.

### GetSlcmTrackingOk

`func (o *ControlsRequestPutBodyItem) GetSlcmTrackingOk() (*string, bool)`

GetSlcmTrackingOk returns a tuple with the SlcmTracking field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSlcmTracking

`func (o *ControlsRequestPutBodyItem) SetSlcmTracking(v string)`

SetSlcmTracking sets SlcmTracking field to given value.

### HasSlcmTracking

`func (o *ControlsRequestPutBodyItem) HasSlcmTracking() bool`

HasSlcmTracking returns a boolean if a field has been set.

### SetSlcmTrackingNil

`func (o *ControlsRequestPutBodyItem) SetSlcmTrackingNil(b bool)`

 SetSlcmTrackingNil sets the value for SlcmTracking to be an explicit nil

### UnsetSlcmTracking
`func (o *ControlsRequestPutBodyItem) UnsetSlcmTracking()`

UnsetSlcmTracking ensures that no value is present for SlcmTracking, not even an explicit nil
### GetSlcmComments

`func (o *ControlsRequestPutBodyItem) GetSlcmComments() string`

GetSlcmComments returns the SlcmComments field if non-nil, zero value otherwise.

### GetSlcmCommentsOk

`func (o *ControlsRequestPutBodyItem) GetSlcmCommentsOk() (*string, bool)`

GetSlcmCommentsOk returns a tuple with the SlcmComments field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSlcmComments

`func (o *ControlsRequestPutBodyItem) SetSlcmComments(v string)`

SetSlcmComments sets SlcmComments field to given value.

### HasSlcmComments

`func (o *ControlsRequestPutBodyItem) HasSlcmComments() bool`

HasSlcmComments returns a boolean if a field has been set.

### SetSlcmCommentsNil

`func (o *ControlsRequestPutBodyItem) SetSlcmCommentsNil(b bool)`

 SetSlcmCommentsNil sets the value for SlcmComments to be an explicit nil

### UnsetSlcmComments
`func (o *ControlsRequestPutBodyItem) UnsetSlcmComments()`

UnsetSlcmComments ensures that no value is present for SlcmComments, not even an explicit nil
### GetImplementationStatus

`func (o *ControlsRequestPutBodyItem) GetImplementationStatus() string`

GetImplementationStatus returns the ImplementationStatus field if non-nil, zero value otherwise.

### GetImplementationStatusOk

`func (o *ControlsRequestPutBodyItem) GetImplementationStatusOk() (*string, bool)`

GetImplementationStatusOk returns a tuple with the ImplementationStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImplementationStatus

`func (o *ControlsRequestPutBodyItem) SetImplementationStatus(v string)`

SetImplementationStatus sets ImplementationStatus field to given value.

### HasImplementationStatus

`func (o *ControlsRequestPutBodyItem) HasImplementationStatus() bool`

HasImplementationStatus returns a boolean if a field has been set.

### SetImplementationStatusNil

`func (o *ControlsRequestPutBodyItem) SetImplementationStatusNil(b bool)`

 SetImplementationStatusNil sets the value for ImplementationStatus to be an explicit nil

### UnsetImplementationStatus
`func (o *ControlsRequestPutBodyItem) UnsetImplementationStatus()`

UnsetImplementationStatus ensures that no value is present for ImplementationStatus, not even an explicit nil
### GetSeverity

`func (o *ControlsRequestPutBodyItem) GetSeverity() string`

GetSeverity returns the Severity field if non-nil, zero value otherwise.

### GetSeverityOk

`func (o *ControlsRequestPutBodyItem) GetSeverityOk() (*string, bool)`

GetSeverityOk returns a tuple with the Severity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeverity

`func (o *ControlsRequestPutBodyItem) SetSeverity(v string)`

SetSeverity sets Severity field to given value.

### HasSeverity

`func (o *ControlsRequestPutBodyItem) HasSeverity() bool`

HasSeverity returns a boolean if a field has been set.

### SetSeverityNil

`func (o *ControlsRequestPutBodyItem) SetSeverityNil(b bool)`

 SetSeverityNil sets the value for Severity to be an explicit nil

### UnsetSeverity
`func (o *ControlsRequestPutBodyItem) UnsetSeverity()`

UnsetSeverity ensures that no value is present for Severity, not even an explicit nil
### GetVulnerabiltySummary

`func (o *ControlsRequestPutBodyItem) GetVulnerabiltySummary() string`

GetVulnerabiltySummary returns the VulnerabiltySummary field if non-nil, zero value otherwise.

### GetVulnerabiltySummaryOk

`func (o *ControlsRequestPutBodyItem) GetVulnerabiltySummaryOk() (*string, bool)`

GetVulnerabiltySummaryOk returns a tuple with the VulnerabiltySummary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVulnerabiltySummary

`func (o *ControlsRequestPutBodyItem) SetVulnerabiltySummary(v string)`

SetVulnerabiltySummary sets VulnerabiltySummary field to given value.

### HasVulnerabiltySummary

`func (o *ControlsRequestPutBodyItem) HasVulnerabiltySummary() bool`

HasVulnerabiltySummary returns a boolean if a field has been set.

### SetVulnerabiltySummaryNil

`func (o *ControlsRequestPutBodyItem) SetVulnerabiltySummaryNil(b bool)`

 SetVulnerabiltySummaryNil sets the value for VulnerabiltySummary to be an explicit nil

### UnsetVulnerabiltySummary
`func (o *ControlsRequestPutBodyItem) UnsetVulnerabiltySummary()`

UnsetVulnerabiltySummary ensures that no value is present for VulnerabiltySummary, not even an explicit nil
### GetRecommendations

`func (o *ControlsRequestPutBodyItem) GetRecommendations() string`

GetRecommendations returns the Recommendations field if non-nil, zero value otherwise.

### GetRecommendationsOk

`func (o *ControlsRequestPutBodyItem) GetRecommendationsOk() (*string, bool)`

GetRecommendationsOk returns a tuple with the Recommendations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecommendations

`func (o *ControlsRequestPutBodyItem) SetRecommendations(v string)`

SetRecommendations sets Recommendations field to given value.

### HasRecommendations

`func (o *ControlsRequestPutBodyItem) HasRecommendations() bool`

HasRecommendations returns a boolean if a field has been set.

### SetRecommendationsNil

`func (o *ControlsRequestPutBodyItem) SetRecommendationsNil(b bool)`

 SetRecommendationsNil sets the value for Recommendations to be an explicit nil

### UnsetRecommendations
`func (o *ControlsRequestPutBodyItem) UnsetRecommendations()`

UnsetRecommendations ensures that no value is present for Recommendations, not even an explicit nil
### GetRelevanceOfThreat

`func (o *ControlsRequestPutBodyItem) GetRelevanceOfThreat() string`

GetRelevanceOfThreat returns the RelevanceOfThreat field if non-nil, zero value otherwise.

### GetRelevanceOfThreatOk

`func (o *ControlsRequestPutBodyItem) GetRelevanceOfThreatOk() (*string, bool)`

GetRelevanceOfThreatOk returns a tuple with the RelevanceOfThreat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelevanceOfThreat

`func (o *ControlsRequestPutBodyItem) SetRelevanceOfThreat(v string)`

SetRelevanceOfThreat sets RelevanceOfThreat field to given value.

### HasRelevanceOfThreat

`func (o *ControlsRequestPutBodyItem) HasRelevanceOfThreat() bool`

HasRelevanceOfThreat returns a boolean if a field has been set.

### SetRelevanceOfThreatNil

`func (o *ControlsRequestPutBodyItem) SetRelevanceOfThreatNil(b bool)`

 SetRelevanceOfThreatNil sets the value for RelevanceOfThreat to be an explicit nil

### UnsetRelevanceOfThreat
`func (o *ControlsRequestPutBodyItem) UnsetRelevanceOfThreat()`

UnsetRelevanceOfThreat ensures that no value is present for RelevanceOfThreat, not even an explicit nil
### GetLikelihood

`func (o *ControlsRequestPutBodyItem) GetLikelihood() string`

GetLikelihood returns the Likelihood field if non-nil, zero value otherwise.

### GetLikelihoodOk

`func (o *ControlsRequestPutBodyItem) GetLikelihoodOk() (*string, bool)`

GetLikelihoodOk returns a tuple with the Likelihood field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLikelihood

`func (o *ControlsRequestPutBodyItem) SetLikelihood(v string)`

SetLikelihood sets Likelihood field to given value.

### HasLikelihood

`func (o *ControlsRequestPutBodyItem) HasLikelihood() bool`

HasLikelihood returns a boolean if a field has been set.

### SetLikelihoodNil

`func (o *ControlsRequestPutBodyItem) SetLikelihoodNil(b bool)`

 SetLikelihoodNil sets the value for Likelihood to be an explicit nil

### UnsetLikelihood
`func (o *ControlsRequestPutBodyItem) UnsetLikelihood()`

UnsetLikelihood ensures that no value is present for Likelihood, not even an explicit nil
### GetImpact

`func (o *ControlsRequestPutBodyItem) GetImpact() string`

GetImpact returns the Impact field if non-nil, zero value otherwise.

### GetImpactOk

`func (o *ControlsRequestPutBodyItem) GetImpactOk() (*string, bool)`

GetImpactOk returns a tuple with the Impact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImpact

`func (o *ControlsRequestPutBodyItem) SetImpact(v string)`

SetImpact sets Impact field to given value.

### HasImpact

`func (o *ControlsRequestPutBodyItem) HasImpact() bool`

HasImpact returns a boolean if a field has been set.

### SetImpactNil

`func (o *ControlsRequestPutBodyItem) SetImpactNil(b bool)`

 SetImpactNil sets the value for Impact to be an explicit nil

### UnsetImpact
`func (o *ControlsRequestPutBodyItem) UnsetImpact()`

UnsetImpact ensures that no value is present for Impact, not even an explicit nil
### GetImpactDescription

`func (o *ControlsRequestPutBodyItem) GetImpactDescription() string`

GetImpactDescription returns the ImpactDescription field if non-nil, zero value otherwise.

### GetImpactDescriptionOk

`func (o *ControlsRequestPutBodyItem) GetImpactDescriptionOk() (*string, bool)`

GetImpactDescriptionOk returns a tuple with the ImpactDescription field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImpactDescription

`func (o *ControlsRequestPutBodyItem) SetImpactDescription(v string)`

SetImpactDescription sets ImpactDescription field to given value.

### HasImpactDescription

`func (o *ControlsRequestPutBodyItem) HasImpactDescription() bool`

HasImpactDescription returns a boolean if a field has been set.

### SetImpactDescriptionNil

`func (o *ControlsRequestPutBodyItem) SetImpactDescriptionNil(b bool)`

 SetImpactDescriptionNil sets the value for ImpactDescription to be an explicit nil

### UnsetImpactDescription
`func (o *ControlsRequestPutBodyItem) UnsetImpactDescription()`

UnsetImpactDescription ensures that no value is present for ImpactDescription, not even an explicit nil
### GetResidualRiskLevel

`func (o *ControlsRequestPutBodyItem) GetResidualRiskLevel() string`

GetResidualRiskLevel returns the ResidualRiskLevel field if non-nil, zero value otherwise.

### GetResidualRiskLevelOk

`func (o *ControlsRequestPutBodyItem) GetResidualRiskLevelOk() (*string, bool)`

GetResidualRiskLevelOk returns a tuple with the ResidualRiskLevel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResidualRiskLevel

`func (o *ControlsRequestPutBodyItem) SetResidualRiskLevel(v string)`

SetResidualRiskLevel sets ResidualRiskLevel field to given value.

### HasResidualRiskLevel

`func (o *ControlsRequestPutBodyItem) HasResidualRiskLevel() bool`

HasResidualRiskLevel returns a boolean if a field has been set.

### SetResidualRiskLevelNil

`func (o *ControlsRequestPutBodyItem) SetResidualRiskLevelNil(b bool)`

 SetResidualRiskLevelNil sets the value for ResidualRiskLevel to be an explicit nil

### UnsetResidualRiskLevel
`func (o *ControlsRequestPutBodyItem) UnsetResidualRiskLevel()`

UnsetResidualRiskLevel ensures that no value is present for ResidualRiskLevel, not even an explicit nil
### GetTestMethod

`func (o *ControlsRequestPutBodyItem) GetTestMethod() string`

GetTestMethod returns the TestMethod field if non-nil, zero value otherwise.

### GetTestMethodOk

`func (o *ControlsRequestPutBodyItem) GetTestMethodOk() (*string, bool)`

GetTestMethodOk returns a tuple with the TestMethod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestMethod

`func (o *ControlsRequestPutBodyItem) SetTestMethod(v string)`

SetTestMethod sets TestMethod field to given value.

### HasTestMethod

`func (o *ControlsRequestPutBodyItem) HasTestMethod() bool`

HasTestMethod returns a boolean if a field has been set.

### SetTestMethodNil

`func (o *ControlsRequestPutBodyItem) SetTestMethodNil(b bool)`

 SetTestMethodNil sets the value for TestMethod to be an explicit nil

### UnsetTestMethod
`func (o *ControlsRequestPutBodyItem) UnsetTestMethod()`

UnsetTestMethod ensures that no value is present for TestMethod, not even an explicit nil
### GetMitigations

`func (o *ControlsRequestPutBodyItem) GetMitigations() string`

GetMitigations returns the Mitigations field if non-nil, zero value otherwise.

### GetMitigationsOk

`func (o *ControlsRequestPutBodyItem) GetMitigationsOk() (*string, bool)`

GetMitigationsOk returns a tuple with the Mitigations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMitigations

`func (o *ControlsRequestPutBodyItem) SetMitigations(v string)`

SetMitigations sets Mitigations field to given value.

### HasMitigations

`func (o *ControlsRequestPutBodyItem) HasMitigations() bool`

HasMitigations returns a boolean if a field has been set.

### SetMitigationsNil

`func (o *ControlsRequestPutBodyItem) SetMitigationsNil(b bool)`

 SetMitigationsNil sets the value for Mitigations to be an explicit nil

### UnsetMitigations
`func (o *ControlsRequestPutBodyItem) UnsetMitigations()`

UnsetMitigations ensures that no value is present for Mitigations, not even an explicit nil
### GetApplicationLayer

`func (o *ControlsRequestPutBodyItem) GetApplicationLayer() string`

GetApplicationLayer returns the ApplicationLayer field if non-nil, zero value otherwise.

### GetApplicationLayerOk

`func (o *ControlsRequestPutBodyItem) GetApplicationLayerOk() (*string, bool)`

GetApplicationLayerOk returns a tuple with the ApplicationLayer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApplicationLayer

`func (o *ControlsRequestPutBodyItem) SetApplicationLayer(v string)`

SetApplicationLayer sets ApplicationLayer field to given value.

### HasApplicationLayer

`func (o *ControlsRequestPutBodyItem) HasApplicationLayer() bool`

HasApplicationLayer returns a boolean if a field has been set.

### SetApplicationLayerNil

`func (o *ControlsRequestPutBodyItem) SetApplicationLayerNil(b bool)`

 SetApplicationLayerNil sets the value for ApplicationLayer to be an explicit nil

### UnsetApplicationLayer
`func (o *ControlsRequestPutBodyItem) UnsetApplicationLayer()`

UnsetApplicationLayer ensures that no value is present for ApplicationLayer, not even an explicit nil
### GetDatabaseLayer

`func (o *ControlsRequestPutBodyItem) GetDatabaseLayer() string`

GetDatabaseLayer returns the DatabaseLayer field if non-nil, zero value otherwise.

### GetDatabaseLayerOk

`func (o *ControlsRequestPutBodyItem) GetDatabaseLayerOk() (*string, bool)`

GetDatabaseLayerOk returns a tuple with the DatabaseLayer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatabaseLayer

`func (o *ControlsRequestPutBodyItem) SetDatabaseLayer(v string)`

SetDatabaseLayer sets DatabaseLayer field to given value.

### HasDatabaseLayer

`func (o *ControlsRequestPutBodyItem) HasDatabaseLayer() bool`

HasDatabaseLayer returns a boolean if a field has been set.

### SetDatabaseLayerNil

`func (o *ControlsRequestPutBodyItem) SetDatabaseLayerNil(b bool)`

 SetDatabaseLayerNil sets the value for DatabaseLayer to be an explicit nil

### UnsetDatabaseLayer
`func (o *ControlsRequestPutBodyItem) UnsetDatabaseLayer()`

UnsetDatabaseLayer ensures that no value is present for DatabaseLayer, not even an explicit nil
### GetOperatingSystemLayer

`func (o *ControlsRequestPutBodyItem) GetOperatingSystemLayer() string`

GetOperatingSystemLayer returns the OperatingSystemLayer field if non-nil, zero value otherwise.

### GetOperatingSystemLayerOk

`func (o *ControlsRequestPutBodyItem) GetOperatingSystemLayerOk() (*string, bool)`

GetOperatingSystemLayerOk returns a tuple with the OperatingSystemLayer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperatingSystemLayer

`func (o *ControlsRequestPutBodyItem) SetOperatingSystemLayer(v string)`

SetOperatingSystemLayer sets OperatingSystemLayer field to given value.

### HasOperatingSystemLayer

`func (o *ControlsRequestPutBodyItem) HasOperatingSystemLayer() bool`

HasOperatingSystemLayer returns a boolean if a field has been set.

### SetOperatingSystemLayerNil

`func (o *ControlsRequestPutBodyItem) SetOperatingSystemLayerNil(b bool)`

 SetOperatingSystemLayerNil sets the value for OperatingSystemLayer to be an explicit nil

### UnsetOperatingSystemLayer
`func (o *ControlsRequestPutBodyItem) UnsetOperatingSystemLayer()`

UnsetOperatingSystemLayer ensures that no value is present for OperatingSystemLayer, not even an explicit nil
### GetName

`func (o *ControlsRequestPutBodyItem) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ControlsRequestPutBodyItem) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ControlsRequestPutBodyItem) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ControlsRequestPutBodyItem) HasName() bool`

HasName returns a boolean if a field has been set.

### SetNameNil

`func (o *ControlsRequestPutBodyItem) SetNameNil(b bool)`

 SetNameNil sets the value for Name to be an explicit nil

### UnsetName
`func (o *ControlsRequestPutBodyItem) UnsetName()`

UnsetName ensures that no value is present for Name, not even an explicit nil
### GetCcis

`func (o *ControlsRequestPutBodyItem) GetCcis() string`

GetCcis returns the Ccis field if non-nil, zero value otherwise.

### GetCcisOk

`func (o *ControlsRequestPutBodyItem) GetCcisOk() (*string, bool)`

GetCcisOk returns a tuple with the Ccis field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCcis

`func (o *ControlsRequestPutBodyItem) SetCcis(v string)`

SetCcis sets Ccis field to given value.

### HasCcis

`func (o *ControlsRequestPutBodyItem) HasCcis() bool`

HasCcis returns a boolean if a field has been set.

### SetCcisNil

`func (o *ControlsRequestPutBodyItem) SetCcisNil(b bool)`

 SetCcisNil sets the value for Ccis to be an explicit nil

### UnsetCcis
`func (o *ControlsRequestPutBodyItem) UnsetCcis()`

UnsetCcis ensures that no value is present for Ccis, not even an explicit nil
### GetIsInherited

`func (o *ControlsRequestPutBodyItem) GetIsInherited() bool`

GetIsInherited returns the IsInherited field if non-nil, zero value otherwise.

### GetIsInheritedOk

`func (o *ControlsRequestPutBodyItem) GetIsInheritedOk() (*bool, bool)`

GetIsInheritedOk returns a tuple with the IsInherited field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsInherited

`func (o *ControlsRequestPutBodyItem) SetIsInherited(v bool)`

SetIsInherited sets IsInherited field to given value.

### HasIsInherited

`func (o *ControlsRequestPutBodyItem) HasIsInherited() bool`

HasIsInherited returns a boolean if a field has been set.

### SetIsInheritedNil

`func (o *ControlsRequestPutBodyItem) SetIsInheritedNil(b bool)`

 SetIsInheritedNil sets the value for IsInherited to be an explicit nil

### UnsetIsInherited
`func (o *ControlsRequestPutBodyItem) UnsetIsInherited()`

UnsetIsInherited ensures that no value is present for IsInherited, not even an explicit nil
### GetModifiedByOverlays

`func (o *ControlsRequestPutBodyItem) GetModifiedByOverlays() string`

GetModifiedByOverlays returns the ModifiedByOverlays field if non-nil, zero value otherwise.

### GetModifiedByOverlaysOk

`func (o *ControlsRequestPutBodyItem) GetModifiedByOverlaysOk() (*string, bool)`

GetModifiedByOverlaysOk returns a tuple with the ModifiedByOverlays field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedByOverlays

`func (o *ControlsRequestPutBodyItem) SetModifiedByOverlays(v string)`

SetModifiedByOverlays sets ModifiedByOverlays field to given value.

### HasModifiedByOverlays

`func (o *ControlsRequestPutBodyItem) HasModifiedByOverlays() bool`

HasModifiedByOverlays returns a boolean if a field has been set.

### SetModifiedByOverlaysNil

`func (o *ControlsRequestPutBodyItem) SetModifiedByOverlaysNil(b bool)`

 SetModifiedByOverlaysNil sets the value for ModifiedByOverlays to be an explicit nil

### UnsetModifiedByOverlays
`func (o *ControlsRequestPutBodyItem) UnsetModifiedByOverlays()`

UnsetModifiedByOverlays ensures that no value is present for ModifiedByOverlays, not even an explicit nil
### GetIncludedStatus

`func (o *ControlsRequestPutBodyItem) GetIncludedStatus() string`

GetIncludedStatus returns the IncludedStatus field if non-nil, zero value otherwise.

### GetIncludedStatusOk

`func (o *ControlsRequestPutBodyItem) GetIncludedStatusOk() (*string, bool)`

GetIncludedStatusOk returns a tuple with the IncludedStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludedStatus

`func (o *ControlsRequestPutBodyItem) SetIncludedStatus(v string)`

SetIncludedStatus sets IncludedStatus field to given value.

### HasIncludedStatus

`func (o *ControlsRequestPutBodyItem) HasIncludedStatus() bool`

HasIncludedStatus returns a boolean if a field has been set.

### SetIncludedStatusNil

`func (o *ControlsRequestPutBodyItem) SetIncludedStatusNil(b bool)`

 SetIncludedStatusNil sets the value for IncludedStatus to be an explicit nil

### UnsetIncludedStatus
`func (o *ControlsRequestPutBodyItem) UnsetIncludedStatus()`

UnsetIncludedStatus ensures that no value is present for IncludedStatus, not even an explicit nil
### GetComplianceStatus

`func (o *ControlsRequestPutBodyItem) GetComplianceStatus() string`

GetComplianceStatus returns the ComplianceStatus field if non-nil, zero value otherwise.

### GetComplianceStatusOk

`func (o *ControlsRequestPutBodyItem) GetComplianceStatusOk() (*string, bool)`

GetComplianceStatusOk returns a tuple with the ComplianceStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComplianceStatus

`func (o *ControlsRequestPutBodyItem) SetComplianceStatus(v string)`

SetComplianceStatus sets ComplianceStatus field to given value.

### HasComplianceStatus

`func (o *ControlsRequestPutBodyItem) HasComplianceStatus() bool`

HasComplianceStatus returns a boolean if a field has been set.

### SetComplianceStatusNil

`func (o *ControlsRequestPutBodyItem) SetComplianceStatusNil(b bool)`

 SetComplianceStatusNil sets the value for ComplianceStatus to be an explicit nil

### UnsetComplianceStatus
`func (o *ControlsRequestPutBodyItem) UnsetComplianceStatus()`

UnsetComplianceStatus ensures that no value is present for ComplianceStatus, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


