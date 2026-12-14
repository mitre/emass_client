# PoamRequestPutBodyItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**SystemId** | Pointer to **int64** | [Required] Unique eMASS system identifier. | [optional] 
**PoamId** | Pointer to **int64** | [Required] Unique item identifier | [optional] 
**DisplayPoamId** | Pointer to **int64** | [Required] Globally unique identifier for individual POA&amp;M Items, seen on the front-end as ID. | [optional] 
**Status** | Pointer to **string** | [Required] The POA&amp;M status | [optional] 
**VulnerabilityDescription** | Pointer to **string** | [Required] Provide a description of the POA&amp;M Item. 2000 Characters. | [optional] 
**SourceIdentifyingVulnerability** | Pointer to **string** | [Required] Include Source Identifying Vulnerability text. 2000 Characters. | [optional] 
**PocOrganization** | Pointer to **string** | [Required] Organization/Office represented. 100 Characters. | [optional] 
**Resources** | Pointer to **string** | [Required] List of resources used. 250 Characters. | [optional] 
**IdentifiedInCFOAuditOrOtherReview** | Pointer to **bool** | [Required] If not specified, this field will be set to false because it does not accept a null value. VA only | [optional] 
**PocFirstName** | Pointer to **string** | [Conditional] First name of POC. 100 Characters. | [optional] 
**PocLastName** | Pointer to **string** | [Conditional] Last name of POC. 100 Characters. | [optional] 
**PocEmail** | Pointer to **string** | [Conditional] Email address of POC. 100 Characters. | [optional] 
**PocPhoneNumber** | Pointer to **string** | [Conditional] Phone number of POC (area code) ***-**** format. 100 Characters. | [optional] 
**Severity** | Pointer to **string** | [Conditional] Required for approved items. Values include the following options: (Very Low, Low, Moderate,High,Very High) | [optional] 
**ScheduledCompletionDate** | Pointer to **NullableInt64** | [Conditional] Required for ongoing and completed POA&amp;M items. Unix time format. | [optional] 
**CompletionDate** | Pointer to **int64** | [Conditional] Field is required for completed POA&amp;M items. Unix time format. | [optional] 
**Comments** | Pointer to **string** | [Conditional] Field is required for completed and risk accepted POA&amp;M items. 2000 Characters | [optional] 
**PersonnelResourcesFundedBaseHours** | Pointer to **NullableFloat32** | [Conditional] At least one of the following is required and must be completed for each POA&amp;M Item:   Personnel Resources-&gt; Funded Base Hours   Personnel Resources-&gt; Unfunded Base Hours   Non-Personnel Resources-&gt; Funded Amount   Non-Personnel Resources-&gt; Unfunded Amount Displays numbers to the second decimal point (e.g., 100.00). VA only.  | [optional] 
**PersonnelResourcesCostCode** | Pointer to **NullableString** | [Conditional] Required if Personnel Resources: Funded Base Hours is populated. Only accepts values present in the field&#39;s lookup table (modifiable by eMASS System Admins). VA only.  | [optional] 
**PersonnelResourcesUnfundedBaseHours** | Pointer to **NullableFloat32** | [Conditional] At least one of the following is required and must be completed for each POA&amp;M Item:   Personnel Resources-&gt; Funded Base Hours   Personnel Resources-&gt; Unfunded Base Hours   Non-Personnel Resources-&gt; Funded Amount   Non-Personnel Resources-&gt; Unfunded Amount Displays numbers to the second decimal point (e.g., 100.00). VA only.  | [optional] 
**PersonnelResourcesNonfundingObstacle** | Pointer to **NullableString** | [Conditional] Required if Personnel Resources: Unfunded Base Hours is populated. Only accepts values present in the field&#39;s lookup table (modifiable by eMASS System Admins). VA only.  | [optional] 
**PersonnelResourcesNonfundingObstacleOtherReason** | Pointer to **NullableString** | [Conditional] Required if the value \&quot;Other\&quot; is populated for the field Personnel Resources: Non-Funding Obstacle. VA only. | [optional] 
**NonPersonnelResourcesFundedAmount** | Pointer to **NullableFloat32** | [Conditional] At least one of the following is required and must be completed for each POA&amp;M Item:   Personnel Resources-&gt; Funded Base Hours   Personnel Resources-&gt; Unfunded Base Hours   Non-Personnel Resources-&gt; Funded Amount   Non-Personnel Resources-&gt; Unfunded Amount Displays numbers to the second decimal point (e.g., 100.00). VA only.  | [optional] 
**NonPersonnelResourcesCostCode** | Pointer to **NullableString** | [Conditional] Required if Non-Personnel Resources: Funded Amount is populated. Only accepts values present in the field&#39;s lookup table (modifiable by eMASS System Admins). VA only.  | [optional] 
**NonPersonnelResourcesUnfundedAmount** | Pointer to **NullableFloat32** | [Conditional] At least one of the following is required and must be completed for each POA&amp;M Item:   Personnel Resources-&gt; Funded Base Hours   Personnel Resources-&gt; Unfunded Base Hours   Non-Personnel Resources-&gt; Funded Amount   Non-Personnel Resources-&gt; Unfunded Amount Displays numbers to the second decimal point (e.g., 100.00). VA only.  | [optional] 
**NonPersonnelResourcesNonfundingObstacle** | Pointer to **NullableString** | [Conditional] Required if Non-Personnel Resources: Unfunded Amount is populated. Only accepts values present in the field&#39;s lookup table (modifiable by eMASS System Admins). VA only.  | [optional] 
**NonPersonnelResourcesNonfundingObstacleOtherReason** | Pointer to **NullableString** | [Conditional] Required if the value \&quot;Other\&quot; is populated for the field Non-Personnel Resources: Non-Funding Obstacle. VA only. | [optional] 
**ExternalUid** | Pointer to **string** | [Optional] Unique identifier external to the eMASS application for use with associating POA&amp;Ms. 100 Characters. | [optional] 
**ControlAcronym** | Pointer to **string** | [Optional] Control acronym associated with the POA&amp;M Item. NIST SP 800-53 Revision 4 defined. | [optional] 
**AssessmentProcedure** | Pointer to **string** | [Optional] The Security Control Assessment Procedure being associated with the POA&amp;M Item. | [optional] 
**SecurityChecks** | Pointer to **string** | [Optional] Security Checks that are associated with the POA&amp;M. | [optional] 
**RawSeverity** | Pointer to **string** | [Optional] Scan vulnerability ratting Values include the following options: (Very Low, Low, Moderate,High,Very High) | [optional] 
**RelevanceOfThreat** | Pointer to **string** | [Optional] Values include the following options (Very Low, Low, Moderate,High,Very High) | [optional] 
**Likelihood** | Pointer to **string** | [Optional] Values include the following options (Very Low, Low, Moderate,High,Very High) | [optional] 
**Impact** | Pointer to **string** | [Optional] Values include the following options (Very Low, Low, Moderate,High,Very High) | [optional] 
**ImpactDescription** | Pointer to **string** | [Optional] Include description of Security Control&#39;s impact. | [optional] 
**ResidualRiskLevel** | Pointer to **string** | [Optional] Values include the following options (Very Low, Low, Moderate,High,Very High) | [optional] 
**Recommendations** | Pointer to **string** | [Optional] Include recommendations. Character Limit &#x3D; 2,000. | [optional] 
**Mitigations** | Pointer to **string** | [Optional] Include mitigation explanation. 2000 Characters. | [optional] 
**ResultingResidualRiskLevelAfterProposedMitigations** | Pointer to **NullableString** | [Optional] Indicate the risk level expected after any proposed mitigations are implemented. Proposed mitigations should be appropriately documented as POA&amp;M milestones. Navy only. | [optional] 
**PredisposingConditions** | Pointer to **NullableString** | [Optional] A predisposing condition is a condition existing within an organization, a mission or business process, enterprise architecture, information system/PIT, or environment of operation, which affects (i.e., increases or decreases) the likelihood that threat events, once initiated, result in adverse impacts. Navy only. | [optional] 
**ThreatDescription** | Pointer to **NullableString** | [Optional] Describe the identified threat(s) and relevance to the information system. Navy only. | [optional] 
**DevicesAffected** | Pointer to **NullableString** | [Optional] List any affected devices by hostname. If all devices in the information system are affected, state &#39;system&#39; or &#39;all&#39;. Navy only | [optional] 
**Milestones** | Pointer to [**[]MilestonesRequiredPutMilestonesInner**](MilestonesRequiredPutMilestonesInner.md) |  | [optional] 

## Methods

### NewPoamRequestPutBodyItem

`func NewPoamRequestPutBodyItem() *PoamRequestPutBodyItem`

NewPoamRequestPutBodyItem instantiates a new PoamRequestPutBodyItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPoamRequestPutBodyItemWithDefaults

`func NewPoamRequestPutBodyItemWithDefaults() *PoamRequestPutBodyItem`

NewPoamRequestPutBodyItemWithDefaults instantiates a new PoamRequestPutBodyItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSystemId

`func (o *PoamRequestPutBodyItem) GetSystemId() int64`

GetSystemId returns the SystemId field if non-nil, zero value otherwise.

### GetSystemIdOk

`func (o *PoamRequestPutBodyItem) GetSystemIdOk() (*int64, bool)`

GetSystemIdOk returns a tuple with the SystemId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSystemId

`func (o *PoamRequestPutBodyItem) SetSystemId(v int64)`

SetSystemId sets SystemId field to given value.

### HasSystemId

`func (o *PoamRequestPutBodyItem) HasSystemId() bool`

HasSystemId returns a boolean if a field has been set.

### GetPoamId

`func (o *PoamRequestPutBodyItem) GetPoamId() int64`

GetPoamId returns the PoamId field if non-nil, zero value otherwise.

### GetPoamIdOk

`func (o *PoamRequestPutBodyItem) GetPoamIdOk() (*int64, bool)`

GetPoamIdOk returns a tuple with the PoamId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoamId

`func (o *PoamRequestPutBodyItem) SetPoamId(v int64)`

SetPoamId sets PoamId field to given value.

### HasPoamId

`func (o *PoamRequestPutBodyItem) HasPoamId() bool`

HasPoamId returns a boolean if a field has been set.

### GetDisplayPoamId

`func (o *PoamRequestPutBodyItem) GetDisplayPoamId() int64`

GetDisplayPoamId returns the DisplayPoamId field if non-nil, zero value otherwise.

### GetDisplayPoamIdOk

`func (o *PoamRequestPutBodyItem) GetDisplayPoamIdOk() (*int64, bool)`

GetDisplayPoamIdOk returns a tuple with the DisplayPoamId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayPoamId

`func (o *PoamRequestPutBodyItem) SetDisplayPoamId(v int64)`

SetDisplayPoamId sets DisplayPoamId field to given value.

### HasDisplayPoamId

`func (o *PoamRequestPutBodyItem) HasDisplayPoamId() bool`

HasDisplayPoamId returns a boolean if a field has been set.

### GetStatus

`func (o *PoamRequestPutBodyItem) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *PoamRequestPutBodyItem) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *PoamRequestPutBodyItem) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *PoamRequestPutBodyItem) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetVulnerabilityDescription

`func (o *PoamRequestPutBodyItem) GetVulnerabilityDescription() string`

GetVulnerabilityDescription returns the VulnerabilityDescription field if non-nil, zero value otherwise.

### GetVulnerabilityDescriptionOk

`func (o *PoamRequestPutBodyItem) GetVulnerabilityDescriptionOk() (*string, bool)`

GetVulnerabilityDescriptionOk returns a tuple with the VulnerabilityDescription field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVulnerabilityDescription

`func (o *PoamRequestPutBodyItem) SetVulnerabilityDescription(v string)`

SetVulnerabilityDescription sets VulnerabilityDescription field to given value.

### HasVulnerabilityDescription

`func (o *PoamRequestPutBodyItem) HasVulnerabilityDescription() bool`

HasVulnerabilityDescription returns a boolean if a field has been set.

### GetSourceIdentifyingVulnerability

`func (o *PoamRequestPutBodyItem) GetSourceIdentifyingVulnerability() string`

GetSourceIdentifyingVulnerability returns the SourceIdentifyingVulnerability field if non-nil, zero value otherwise.

### GetSourceIdentifyingVulnerabilityOk

`func (o *PoamRequestPutBodyItem) GetSourceIdentifyingVulnerabilityOk() (*string, bool)`

GetSourceIdentifyingVulnerabilityOk returns a tuple with the SourceIdentifyingVulnerability field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceIdentifyingVulnerability

`func (o *PoamRequestPutBodyItem) SetSourceIdentifyingVulnerability(v string)`

SetSourceIdentifyingVulnerability sets SourceIdentifyingVulnerability field to given value.

### HasSourceIdentifyingVulnerability

`func (o *PoamRequestPutBodyItem) HasSourceIdentifyingVulnerability() bool`

HasSourceIdentifyingVulnerability returns a boolean if a field has been set.

### GetPocOrganization

`func (o *PoamRequestPutBodyItem) GetPocOrganization() string`

GetPocOrganization returns the PocOrganization field if non-nil, zero value otherwise.

### GetPocOrganizationOk

`func (o *PoamRequestPutBodyItem) GetPocOrganizationOk() (*string, bool)`

GetPocOrganizationOk returns a tuple with the PocOrganization field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPocOrganization

`func (o *PoamRequestPutBodyItem) SetPocOrganization(v string)`

SetPocOrganization sets PocOrganization field to given value.

### HasPocOrganization

`func (o *PoamRequestPutBodyItem) HasPocOrganization() bool`

HasPocOrganization returns a boolean if a field has been set.

### GetResources

`func (o *PoamRequestPutBodyItem) GetResources() string`

GetResources returns the Resources field if non-nil, zero value otherwise.

### GetResourcesOk

`func (o *PoamRequestPutBodyItem) GetResourcesOk() (*string, bool)`

GetResourcesOk returns a tuple with the Resources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResources

`func (o *PoamRequestPutBodyItem) SetResources(v string)`

SetResources sets Resources field to given value.

### HasResources

`func (o *PoamRequestPutBodyItem) HasResources() bool`

HasResources returns a boolean if a field has been set.

### GetIdentifiedInCFOAuditOrOtherReview

`func (o *PoamRequestPutBodyItem) GetIdentifiedInCFOAuditOrOtherReview() bool`

GetIdentifiedInCFOAuditOrOtherReview returns the IdentifiedInCFOAuditOrOtherReview field if non-nil, zero value otherwise.

### GetIdentifiedInCFOAuditOrOtherReviewOk

`func (o *PoamRequestPutBodyItem) GetIdentifiedInCFOAuditOrOtherReviewOk() (*bool, bool)`

GetIdentifiedInCFOAuditOrOtherReviewOk returns a tuple with the IdentifiedInCFOAuditOrOtherReview field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifiedInCFOAuditOrOtherReview

`func (o *PoamRequestPutBodyItem) SetIdentifiedInCFOAuditOrOtherReview(v bool)`

SetIdentifiedInCFOAuditOrOtherReview sets IdentifiedInCFOAuditOrOtherReview field to given value.

### HasIdentifiedInCFOAuditOrOtherReview

`func (o *PoamRequestPutBodyItem) HasIdentifiedInCFOAuditOrOtherReview() bool`

HasIdentifiedInCFOAuditOrOtherReview returns a boolean if a field has been set.

### GetPocFirstName

`func (o *PoamRequestPutBodyItem) GetPocFirstName() string`

GetPocFirstName returns the PocFirstName field if non-nil, zero value otherwise.

### GetPocFirstNameOk

`func (o *PoamRequestPutBodyItem) GetPocFirstNameOk() (*string, bool)`

GetPocFirstNameOk returns a tuple with the PocFirstName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPocFirstName

`func (o *PoamRequestPutBodyItem) SetPocFirstName(v string)`

SetPocFirstName sets PocFirstName field to given value.

### HasPocFirstName

`func (o *PoamRequestPutBodyItem) HasPocFirstName() bool`

HasPocFirstName returns a boolean if a field has been set.

### GetPocLastName

`func (o *PoamRequestPutBodyItem) GetPocLastName() string`

GetPocLastName returns the PocLastName field if non-nil, zero value otherwise.

### GetPocLastNameOk

`func (o *PoamRequestPutBodyItem) GetPocLastNameOk() (*string, bool)`

GetPocLastNameOk returns a tuple with the PocLastName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPocLastName

`func (o *PoamRequestPutBodyItem) SetPocLastName(v string)`

SetPocLastName sets PocLastName field to given value.

### HasPocLastName

`func (o *PoamRequestPutBodyItem) HasPocLastName() bool`

HasPocLastName returns a boolean if a field has been set.

### GetPocEmail

`func (o *PoamRequestPutBodyItem) GetPocEmail() string`

GetPocEmail returns the PocEmail field if non-nil, zero value otherwise.

### GetPocEmailOk

`func (o *PoamRequestPutBodyItem) GetPocEmailOk() (*string, bool)`

GetPocEmailOk returns a tuple with the PocEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPocEmail

`func (o *PoamRequestPutBodyItem) SetPocEmail(v string)`

SetPocEmail sets PocEmail field to given value.

### HasPocEmail

`func (o *PoamRequestPutBodyItem) HasPocEmail() bool`

HasPocEmail returns a boolean if a field has been set.

### GetPocPhoneNumber

`func (o *PoamRequestPutBodyItem) GetPocPhoneNumber() string`

GetPocPhoneNumber returns the PocPhoneNumber field if non-nil, zero value otherwise.

### GetPocPhoneNumberOk

`func (o *PoamRequestPutBodyItem) GetPocPhoneNumberOk() (*string, bool)`

GetPocPhoneNumberOk returns a tuple with the PocPhoneNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPocPhoneNumber

`func (o *PoamRequestPutBodyItem) SetPocPhoneNumber(v string)`

SetPocPhoneNumber sets PocPhoneNumber field to given value.

### HasPocPhoneNumber

`func (o *PoamRequestPutBodyItem) HasPocPhoneNumber() bool`

HasPocPhoneNumber returns a boolean if a field has been set.

### GetSeverity

`func (o *PoamRequestPutBodyItem) GetSeverity() string`

GetSeverity returns the Severity field if non-nil, zero value otherwise.

### GetSeverityOk

`func (o *PoamRequestPutBodyItem) GetSeverityOk() (*string, bool)`

GetSeverityOk returns a tuple with the Severity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeverity

`func (o *PoamRequestPutBodyItem) SetSeverity(v string)`

SetSeverity sets Severity field to given value.

### HasSeverity

`func (o *PoamRequestPutBodyItem) HasSeverity() bool`

HasSeverity returns a boolean if a field has been set.

### GetScheduledCompletionDate

`func (o *PoamRequestPutBodyItem) GetScheduledCompletionDate() int64`

GetScheduledCompletionDate returns the ScheduledCompletionDate field if non-nil, zero value otherwise.

### GetScheduledCompletionDateOk

`func (o *PoamRequestPutBodyItem) GetScheduledCompletionDateOk() (*int64, bool)`

GetScheduledCompletionDateOk returns a tuple with the ScheduledCompletionDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduledCompletionDate

`func (o *PoamRequestPutBodyItem) SetScheduledCompletionDate(v int64)`

SetScheduledCompletionDate sets ScheduledCompletionDate field to given value.

### HasScheduledCompletionDate

`func (o *PoamRequestPutBodyItem) HasScheduledCompletionDate() bool`

HasScheduledCompletionDate returns a boolean if a field has been set.

### SetScheduledCompletionDateNil

`func (o *PoamRequestPutBodyItem) SetScheduledCompletionDateNil(b bool)`

 SetScheduledCompletionDateNil sets the value for ScheduledCompletionDate to be an explicit nil

### UnsetScheduledCompletionDate
`func (o *PoamRequestPutBodyItem) UnsetScheduledCompletionDate()`

UnsetScheduledCompletionDate ensures that no value is present for ScheduledCompletionDate, not even an explicit nil
### GetCompletionDate

`func (o *PoamRequestPutBodyItem) GetCompletionDate() int64`

GetCompletionDate returns the CompletionDate field if non-nil, zero value otherwise.

### GetCompletionDateOk

`func (o *PoamRequestPutBodyItem) GetCompletionDateOk() (*int64, bool)`

GetCompletionDateOk returns a tuple with the CompletionDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompletionDate

`func (o *PoamRequestPutBodyItem) SetCompletionDate(v int64)`

SetCompletionDate sets CompletionDate field to given value.

### HasCompletionDate

`func (o *PoamRequestPutBodyItem) HasCompletionDate() bool`

HasCompletionDate returns a boolean if a field has been set.

### GetComments

`func (o *PoamRequestPutBodyItem) GetComments() string`

GetComments returns the Comments field if non-nil, zero value otherwise.

### GetCommentsOk

`func (o *PoamRequestPutBodyItem) GetCommentsOk() (*string, bool)`

GetCommentsOk returns a tuple with the Comments field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComments

`func (o *PoamRequestPutBodyItem) SetComments(v string)`

SetComments sets Comments field to given value.

### HasComments

`func (o *PoamRequestPutBodyItem) HasComments() bool`

HasComments returns a boolean if a field has been set.

### GetPersonnelResourcesFundedBaseHours

`func (o *PoamRequestPutBodyItem) GetPersonnelResourcesFundedBaseHours() float32`

GetPersonnelResourcesFundedBaseHours returns the PersonnelResourcesFundedBaseHours field if non-nil, zero value otherwise.

### GetPersonnelResourcesFundedBaseHoursOk

`func (o *PoamRequestPutBodyItem) GetPersonnelResourcesFundedBaseHoursOk() (*float32, bool)`

GetPersonnelResourcesFundedBaseHoursOk returns a tuple with the PersonnelResourcesFundedBaseHours field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPersonnelResourcesFundedBaseHours

`func (o *PoamRequestPutBodyItem) SetPersonnelResourcesFundedBaseHours(v float32)`

SetPersonnelResourcesFundedBaseHours sets PersonnelResourcesFundedBaseHours field to given value.

### HasPersonnelResourcesFundedBaseHours

`func (o *PoamRequestPutBodyItem) HasPersonnelResourcesFundedBaseHours() bool`

HasPersonnelResourcesFundedBaseHours returns a boolean if a field has been set.

### SetPersonnelResourcesFundedBaseHoursNil

`func (o *PoamRequestPutBodyItem) SetPersonnelResourcesFundedBaseHoursNil(b bool)`

 SetPersonnelResourcesFundedBaseHoursNil sets the value for PersonnelResourcesFundedBaseHours to be an explicit nil

### UnsetPersonnelResourcesFundedBaseHours
`func (o *PoamRequestPutBodyItem) UnsetPersonnelResourcesFundedBaseHours()`

UnsetPersonnelResourcesFundedBaseHours ensures that no value is present for PersonnelResourcesFundedBaseHours, not even an explicit nil
### GetPersonnelResourcesCostCode

`func (o *PoamRequestPutBodyItem) GetPersonnelResourcesCostCode() string`

GetPersonnelResourcesCostCode returns the PersonnelResourcesCostCode field if non-nil, zero value otherwise.

### GetPersonnelResourcesCostCodeOk

`func (o *PoamRequestPutBodyItem) GetPersonnelResourcesCostCodeOk() (*string, bool)`

GetPersonnelResourcesCostCodeOk returns a tuple with the PersonnelResourcesCostCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPersonnelResourcesCostCode

`func (o *PoamRequestPutBodyItem) SetPersonnelResourcesCostCode(v string)`

SetPersonnelResourcesCostCode sets PersonnelResourcesCostCode field to given value.

### HasPersonnelResourcesCostCode

`func (o *PoamRequestPutBodyItem) HasPersonnelResourcesCostCode() bool`

HasPersonnelResourcesCostCode returns a boolean if a field has been set.

### SetPersonnelResourcesCostCodeNil

`func (o *PoamRequestPutBodyItem) SetPersonnelResourcesCostCodeNil(b bool)`

 SetPersonnelResourcesCostCodeNil sets the value for PersonnelResourcesCostCode to be an explicit nil

### UnsetPersonnelResourcesCostCode
`func (o *PoamRequestPutBodyItem) UnsetPersonnelResourcesCostCode()`

UnsetPersonnelResourcesCostCode ensures that no value is present for PersonnelResourcesCostCode, not even an explicit nil
### GetPersonnelResourcesUnfundedBaseHours

`func (o *PoamRequestPutBodyItem) GetPersonnelResourcesUnfundedBaseHours() float32`

GetPersonnelResourcesUnfundedBaseHours returns the PersonnelResourcesUnfundedBaseHours field if non-nil, zero value otherwise.

### GetPersonnelResourcesUnfundedBaseHoursOk

`func (o *PoamRequestPutBodyItem) GetPersonnelResourcesUnfundedBaseHoursOk() (*float32, bool)`

GetPersonnelResourcesUnfundedBaseHoursOk returns a tuple with the PersonnelResourcesUnfundedBaseHours field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPersonnelResourcesUnfundedBaseHours

`func (o *PoamRequestPutBodyItem) SetPersonnelResourcesUnfundedBaseHours(v float32)`

SetPersonnelResourcesUnfundedBaseHours sets PersonnelResourcesUnfundedBaseHours field to given value.

### HasPersonnelResourcesUnfundedBaseHours

`func (o *PoamRequestPutBodyItem) HasPersonnelResourcesUnfundedBaseHours() bool`

HasPersonnelResourcesUnfundedBaseHours returns a boolean if a field has been set.

### SetPersonnelResourcesUnfundedBaseHoursNil

`func (o *PoamRequestPutBodyItem) SetPersonnelResourcesUnfundedBaseHoursNil(b bool)`

 SetPersonnelResourcesUnfundedBaseHoursNil sets the value for PersonnelResourcesUnfundedBaseHours to be an explicit nil

### UnsetPersonnelResourcesUnfundedBaseHours
`func (o *PoamRequestPutBodyItem) UnsetPersonnelResourcesUnfundedBaseHours()`

UnsetPersonnelResourcesUnfundedBaseHours ensures that no value is present for PersonnelResourcesUnfundedBaseHours, not even an explicit nil
### GetPersonnelResourcesNonfundingObstacle

`func (o *PoamRequestPutBodyItem) GetPersonnelResourcesNonfundingObstacle() string`

GetPersonnelResourcesNonfundingObstacle returns the PersonnelResourcesNonfundingObstacle field if non-nil, zero value otherwise.

### GetPersonnelResourcesNonfundingObstacleOk

`func (o *PoamRequestPutBodyItem) GetPersonnelResourcesNonfundingObstacleOk() (*string, bool)`

GetPersonnelResourcesNonfundingObstacleOk returns a tuple with the PersonnelResourcesNonfundingObstacle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPersonnelResourcesNonfundingObstacle

`func (o *PoamRequestPutBodyItem) SetPersonnelResourcesNonfundingObstacle(v string)`

SetPersonnelResourcesNonfundingObstacle sets PersonnelResourcesNonfundingObstacle field to given value.

### HasPersonnelResourcesNonfundingObstacle

`func (o *PoamRequestPutBodyItem) HasPersonnelResourcesNonfundingObstacle() bool`

HasPersonnelResourcesNonfundingObstacle returns a boolean if a field has been set.

### SetPersonnelResourcesNonfundingObstacleNil

`func (o *PoamRequestPutBodyItem) SetPersonnelResourcesNonfundingObstacleNil(b bool)`

 SetPersonnelResourcesNonfundingObstacleNil sets the value for PersonnelResourcesNonfundingObstacle to be an explicit nil

### UnsetPersonnelResourcesNonfundingObstacle
`func (o *PoamRequestPutBodyItem) UnsetPersonnelResourcesNonfundingObstacle()`

UnsetPersonnelResourcesNonfundingObstacle ensures that no value is present for PersonnelResourcesNonfundingObstacle, not even an explicit nil
### GetPersonnelResourcesNonfundingObstacleOtherReason

`func (o *PoamRequestPutBodyItem) GetPersonnelResourcesNonfundingObstacleOtherReason() string`

GetPersonnelResourcesNonfundingObstacleOtherReason returns the PersonnelResourcesNonfundingObstacleOtherReason field if non-nil, zero value otherwise.

### GetPersonnelResourcesNonfundingObstacleOtherReasonOk

`func (o *PoamRequestPutBodyItem) GetPersonnelResourcesNonfundingObstacleOtherReasonOk() (*string, bool)`

GetPersonnelResourcesNonfundingObstacleOtherReasonOk returns a tuple with the PersonnelResourcesNonfundingObstacleOtherReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPersonnelResourcesNonfundingObstacleOtherReason

`func (o *PoamRequestPutBodyItem) SetPersonnelResourcesNonfundingObstacleOtherReason(v string)`

SetPersonnelResourcesNonfundingObstacleOtherReason sets PersonnelResourcesNonfundingObstacleOtherReason field to given value.

### HasPersonnelResourcesNonfundingObstacleOtherReason

`func (o *PoamRequestPutBodyItem) HasPersonnelResourcesNonfundingObstacleOtherReason() bool`

HasPersonnelResourcesNonfundingObstacleOtherReason returns a boolean if a field has been set.

### SetPersonnelResourcesNonfundingObstacleOtherReasonNil

`func (o *PoamRequestPutBodyItem) SetPersonnelResourcesNonfundingObstacleOtherReasonNil(b bool)`

 SetPersonnelResourcesNonfundingObstacleOtherReasonNil sets the value for PersonnelResourcesNonfundingObstacleOtherReason to be an explicit nil

### UnsetPersonnelResourcesNonfundingObstacleOtherReason
`func (o *PoamRequestPutBodyItem) UnsetPersonnelResourcesNonfundingObstacleOtherReason()`

UnsetPersonnelResourcesNonfundingObstacleOtherReason ensures that no value is present for PersonnelResourcesNonfundingObstacleOtherReason, not even an explicit nil
### GetNonPersonnelResourcesFundedAmount

`func (o *PoamRequestPutBodyItem) GetNonPersonnelResourcesFundedAmount() float32`

GetNonPersonnelResourcesFundedAmount returns the NonPersonnelResourcesFundedAmount field if non-nil, zero value otherwise.

### GetNonPersonnelResourcesFundedAmountOk

`func (o *PoamRequestPutBodyItem) GetNonPersonnelResourcesFundedAmountOk() (*float32, bool)`

GetNonPersonnelResourcesFundedAmountOk returns a tuple with the NonPersonnelResourcesFundedAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNonPersonnelResourcesFundedAmount

`func (o *PoamRequestPutBodyItem) SetNonPersonnelResourcesFundedAmount(v float32)`

SetNonPersonnelResourcesFundedAmount sets NonPersonnelResourcesFundedAmount field to given value.

### HasNonPersonnelResourcesFundedAmount

`func (o *PoamRequestPutBodyItem) HasNonPersonnelResourcesFundedAmount() bool`

HasNonPersonnelResourcesFundedAmount returns a boolean if a field has been set.

### SetNonPersonnelResourcesFundedAmountNil

`func (o *PoamRequestPutBodyItem) SetNonPersonnelResourcesFundedAmountNil(b bool)`

 SetNonPersonnelResourcesFundedAmountNil sets the value for NonPersonnelResourcesFundedAmount to be an explicit nil

### UnsetNonPersonnelResourcesFundedAmount
`func (o *PoamRequestPutBodyItem) UnsetNonPersonnelResourcesFundedAmount()`

UnsetNonPersonnelResourcesFundedAmount ensures that no value is present for NonPersonnelResourcesFundedAmount, not even an explicit nil
### GetNonPersonnelResourcesCostCode

`func (o *PoamRequestPutBodyItem) GetNonPersonnelResourcesCostCode() string`

GetNonPersonnelResourcesCostCode returns the NonPersonnelResourcesCostCode field if non-nil, zero value otherwise.

### GetNonPersonnelResourcesCostCodeOk

`func (o *PoamRequestPutBodyItem) GetNonPersonnelResourcesCostCodeOk() (*string, bool)`

GetNonPersonnelResourcesCostCodeOk returns a tuple with the NonPersonnelResourcesCostCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNonPersonnelResourcesCostCode

`func (o *PoamRequestPutBodyItem) SetNonPersonnelResourcesCostCode(v string)`

SetNonPersonnelResourcesCostCode sets NonPersonnelResourcesCostCode field to given value.

### HasNonPersonnelResourcesCostCode

`func (o *PoamRequestPutBodyItem) HasNonPersonnelResourcesCostCode() bool`

HasNonPersonnelResourcesCostCode returns a boolean if a field has been set.

### SetNonPersonnelResourcesCostCodeNil

`func (o *PoamRequestPutBodyItem) SetNonPersonnelResourcesCostCodeNil(b bool)`

 SetNonPersonnelResourcesCostCodeNil sets the value for NonPersonnelResourcesCostCode to be an explicit nil

### UnsetNonPersonnelResourcesCostCode
`func (o *PoamRequestPutBodyItem) UnsetNonPersonnelResourcesCostCode()`

UnsetNonPersonnelResourcesCostCode ensures that no value is present for NonPersonnelResourcesCostCode, not even an explicit nil
### GetNonPersonnelResourcesUnfundedAmount

`func (o *PoamRequestPutBodyItem) GetNonPersonnelResourcesUnfundedAmount() float32`

GetNonPersonnelResourcesUnfundedAmount returns the NonPersonnelResourcesUnfundedAmount field if non-nil, zero value otherwise.

### GetNonPersonnelResourcesUnfundedAmountOk

`func (o *PoamRequestPutBodyItem) GetNonPersonnelResourcesUnfundedAmountOk() (*float32, bool)`

GetNonPersonnelResourcesUnfundedAmountOk returns a tuple with the NonPersonnelResourcesUnfundedAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNonPersonnelResourcesUnfundedAmount

`func (o *PoamRequestPutBodyItem) SetNonPersonnelResourcesUnfundedAmount(v float32)`

SetNonPersonnelResourcesUnfundedAmount sets NonPersonnelResourcesUnfundedAmount field to given value.

### HasNonPersonnelResourcesUnfundedAmount

`func (o *PoamRequestPutBodyItem) HasNonPersonnelResourcesUnfundedAmount() bool`

HasNonPersonnelResourcesUnfundedAmount returns a boolean if a field has been set.

### SetNonPersonnelResourcesUnfundedAmountNil

`func (o *PoamRequestPutBodyItem) SetNonPersonnelResourcesUnfundedAmountNil(b bool)`

 SetNonPersonnelResourcesUnfundedAmountNil sets the value for NonPersonnelResourcesUnfundedAmount to be an explicit nil

### UnsetNonPersonnelResourcesUnfundedAmount
`func (o *PoamRequestPutBodyItem) UnsetNonPersonnelResourcesUnfundedAmount()`

UnsetNonPersonnelResourcesUnfundedAmount ensures that no value is present for NonPersonnelResourcesUnfundedAmount, not even an explicit nil
### GetNonPersonnelResourcesNonfundingObstacle

`func (o *PoamRequestPutBodyItem) GetNonPersonnelResourcesNonfundingObstacle() string`

GetNonPersonnelResourcesNonfundingObstacle returns the NonPersonnelResourcesNonfundingObstacle field if non-nil, zero value otherwise.

### GetNonPersonnelResourcesNonfundingObstacleOk

`func (o *PoamRequestPutBodyItem) GetNonPersonnelResourcesNonfundingObstacleOk() (*string, bool)`

GetNonPersonnelResourcesNonfundingObstacleOk returns a tuple with the NonPersonnelResourcesNonfundingObstacle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNonPersonnelResourcesNonfundingObstacle

`func (o *PoamRequestPutBodyItem) SetNonPersonnelResourcesNonfundingObstacle(v string)`

SetNonPersonnelResourcesNonfundingObstacle sets NonPersonnelResourcesNonfundingObstacle field to given value.

### HasNonPersonnelResourcesNonfundingObstacle

`func (o *PoamRequestPutBodyItem) HasNonPersonnelResourcesNonfundingObstacle() bool`

HasNonPersonnelResourcesNonfundingObstacle returns a boolean if a field has been set.

### SetNonPersonnelResourcesNonfundingObstacleNil

`func (o *PoamRequestPutBodyItem) SetNonPersonnelResourcesNonfundingObstacleNil(b bool)`

 SetNonPersonnelResourcesNonfundingObstacleNil sets the value for NonPersonnelResourcesNonfundingObstacle to be an explicit nil

### UnsetNonPersonnelResourcesNonfundingObstacle
`func (o *PoamRequestPutBodyItem) UnsetNonPersonnelResourcesNonfundingObstacle()`

UnsetNonPersonnelResourcesNonfundingObstacle ensures that no value is present for NonPersonnelResourcesNonfundingObstacle, not even an explicit nil
### GetNonPersonnelResourcesNonfundingObstacleOtherReason

`func (o *PoamRequestPutBodyItem) GetNonPersonnelResourcesNonfundingObstacleOtherReason() string`

GetNonPersonnelResourcesNonfundingObstacleOtherReason returns the NonPersonnelResourcesNonfundingObstacleOtherReason field if non-nil, zero value otherwise.

### GetNonPersonnelResourcesNonfundingObstacleOtherReasonOk

`func (o *PoamRequestPutBodyItem) GetNonPersonnelResourcesNonfundingObstacleOtherReasonOk() (*string, bool)`

GetNonPersonnelResourcesNonfundingObstacleOtherReasonOk returns a tuple with the NonPersonnelResourcesNonfundingObstacleOtherReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNonPersonnelResourcesNonfundingObstacleOtherReason

`func (o *PoamRequestPutBodyItem) SetNonPersonnelResourcesNonfundingObstacleOtherReason(v string)`

SetNonPersonnelResourcesNonfundingObstacleOtherReason sets NonPersonnelResourcesNonfundingObstacleOtherReason field to given value.

### HasNonPersonnelResourcesNonfundingObstacleOtherReason

`func (o *PoamRequestPutBodyItem) HasNonPersonnelResourcesNonfundingObstacleOtherReason() bool`

HasNonPersonnelResourcesNonfundingObstacleOtherReason returns a boolean if a field has been set.

### SetNonPersonnelResourcesNonfundingObstacleOtherReasonNil

`func (o *PoamRequestPutBodyItem) SetNonPersonnelResourcesNonfundingObstacleOtherReasonNil(b bool)`

 SetNonPersonnelResourcesNonfundingObstacleOtherReasonNil sets the value for NonPersonnelResourcesNonfundingObstacleOtherReason to be an explicit nil

### UnsetNonPersonnelResourcesNonfundingObstacleOtherReason
`func (o *PoamRequestPutBodyItem) UnsetNonPersonnelResourcesNonfundingObstacleOtherReason()`

UnsetNonPersonnelResourcesNonfundingObstacleOtherReason ensures that no value is present for NonPersonnelResourcesNonfundingObstacleOtherReason, not even an explicit nil
### GetExternalUid

`func (o *PoamRequestPutBodyItem) GetExternalUid() string`

GetExternalUid returns the ExternalUid field if non-nil, zero value otherwise.

### GetExternalUidOk

`func (o *PoamRequestPutBodyItem) GetExternalUidOk() (*string, bool)`

GetExternalUidOk returns a tuple with the ExternalUid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalUid

`func (o *PoamRequestPutBodyItem) SetExternalUid(v string)`

SetExternalUid sets ExternalUid field to given value.

### HasExternalUid

`func (o *PoamRequestPutBodyItem) HasExternalUid() bool`

HasExternalUid returns a boolean if a field has been set.

### GetControlAcronym

`func (o *PoamRequestPutBodyItem) GetControlAcronym() string`

GetControlAcronym returns the ControlAcronym field if non-nil, zero value otherwise.

### GetControlAcronymOk

`func (o *PoamRequestPutBodyItem) GetControlAcronymOk() (*string, bool)`

GetControlAcronymOk returns a tuple with the ControlAcronym field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetControlAcronym

`func (o *PoamRequestPutBodyItem) SetControlAcronym(v string)`

SetControlAcronym sets ControlAcronym field to given value.

### HasControlAcronym

`func (o *PoamRequestPutBodyItem) HasControlAcronym() bool`

HasControlAcronym returns a boolean if a field has been set.

### GetAssessmentProcedure

`func (o *PoamRequestPutBodyItem) GetAssessmentProcedure() string`

GetAssessmentProcedure returns the AssessmentProcedure field if non-nil, zero value otherwise.

### GetAssessmentProcedureOk

`func (o *PoamRequestPutBodyItem) GetAssessmentProcedureOk() (*string, bool)`

GetAssessmentProcedureOk returns a tuple with the AssessmentProcedure field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssessmentProcedure

`func (o *PoamRequestPutBodyItem) SetAssessmentProcedure(v string)`

SetAssessmentProcedure sets AssessmentProcedure field to given value.

### HasAssessmentProcedure

`func (o *PoamRequestPutBodyItem) HasAssessmentProcedure() bool`

HasAssessmentProcedure returns a boolean if a field has been set.

### GetSecurityChecks

`func (o *PoamRequestPutBodyItem) GetSecurityChecks() string`

GetSecurityChecks returns the SecurityChecks field if non-nil, zero value otherwise.

### GetSecurityChecksOk

`func (o *PoamRequestPutBodyItem) GetSecurityChecksOk() (*string, bool)`

GetSecurityChecksOk returns a tuple with the SecurityChecks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecurityChecks

`func (o *PoamRequestPutBodyItem) SetSecurityChecks(v string)`

SetSecurityChecks sets SecurityChecks field to given value.

### HasSecurityChecks

`func (o *PoamRequestPutBodyItem) HasSecurityChecks() bool`

HasSecurityChecks returns a boolean if a field has been set.

### GetRawSeverity

`func (o *PoamRequestPutBodyItem) GetRawSeverity() string`

GetRawSeverity returns the RawSeverity field if non-nil, zero value otherwise.

### GetRawSeverityOk

`func (o *PoamRequestPutBodyItem) GetRawSeverityOk() (*string, bool)`

GetRawSeverityOk returns a tuple with the RawSeverity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRawSeverity

`func (o *PoamRequestPutBodyItem) SetRawSeverity(v string)`

SetRawSeverity sets RawSeverity field to given value.

### HasRawSeverity

`func (o *PoamRequestPutBodyItem) HasRawSeverity() bool`

HasRawSeverity returns a boolean if a field has been set.

### GetRelevanceOfThreat

`func (o *PoamRequestPutBodyItem) GetRelevanceOfThreat() string`

GetRelevanceOfThreat returns the RelevanceOfThreat field if non-nil, zero value otherwise.

### GetRelevanceOfThreatOk

`func (o *PoamRequestPutBodyItem) GetRelevanceOfThreatOk() (*string, bool)`

GetRelevanceOfThreatOk returns a tuple with the RelevanceOfThreat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelevanceOfThreat

`func (o *PoamRequestPutBodyItem) SetRelevanceOfThreat(v string)`

SetRelevanceOfThreat sets RelevanceOfThreat field to given value.

### HasRelevanceOfThreat

`func (o *PoamRequestPutBodyItem) HasRelevanceOfThreat() bool`

HasRelevanceOfThreat returns a boolean if a field has been set.

### GetLikelihood

`func (o *PoamRequestPutBodyItem) GetLikelihood() string`

GetLikelihood returns the Likelihood field if non-nil, zero value otherwise.

### GetLikelihoodOk

`func (o *PoamRequestPutBodyItem) GetLikelihoodOk() (*string, bool)`

GetLikelihoodOk returns a tuple with the Likelihood field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLikelihood

`func (o *PoamRequestPutBodyItem) SetLikelihood(v string)`

SetLikelihood sets Likelihood field to given value.

### HasLikelihood

`func (o *PoamRequestPutBodyItem) HasLikelihood() bool`

HasLikelihood returns a boolean if a field has been set.

### GetImpact

`func (o *PoamRequestPutBodyItem) GetImpact() string`

GetImpact returns the Impact field if non-nil, zero value otherwise.

### GetImpactOk

`func (o *PoamRequestPutBodyItem) GetImpactOk() (*string, bool)`

GetImpactOk returns a tuple with the Impact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImpact

`func (o *PoamRequestPutBodyItem) SetImpact(v string)`

SetImpact sets Impact field to given value.

### HasImpact

`func (o *PoamRequestPutBodyItem) HasImpact() bool`

HasImpact returns a boolean if a field has been set.

### GetImpactDescription

`func (o *PoamRequestPutBodyItem) GetImpactDescription() string`

GetImpactDescription returns the ImpactDescription field if non-nil, zero value otherwise.

### GetImpactDescriptionOk

`func (o *PoamRequestPutBodyItem) GetImpactDescriptionOk() (*string, bool)`

GetImpactDescriptionOk returns a tuple with the ImpactDescription field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImpactDescription

`func (o *PoamRequestPutBodyItem) SetImpactDescription(v string)`

SetImpactDescription sets ImpactDescription field to given value.

### HasImpactDescription

`func (o *PoamRequestPutBodyItem) HasImpactDescription() bool`

HasImpactDescription returns a boolean if a field has been set.

### GetResidualRiskLevel

`func (o *PoamRequestPutBodyItem) GetResidualRiskLevel() string`

GetResidualRiskLevel returns the ResidualRiskLevel field if non-nil, zero value otherwise.

### GetResidualRiskLevelOk

`func (o *PoamRequestPutBodyItem) GetResidualRiskLevelOk() (*string, bool)`

GetResidualRiskLevelOk returns a tuple with the ResidualRiskLevel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResidualRiskLevel

`func (o *PoamRequestPutBodyItem) SetResidualRiskLevel(v string)`

SetResidualRiskLevel sets ResidualRiskLevel field to given value.

### HasResidualRiskLevel

`func (o *PoamRequestPutBodyItem) HasResidualRiskLevel() bool`

HasResidualRiskLevel returns a boolean if a field has been set.

### GetRecommendations

`func (o *PoamRequestPutBodyItem) GetRecommendations() string`

GetRecommendations returns the Recommendations field if non-nil, zero value otherwise.

### GetRecommendationsOk

`func (o *PoamRequestPutBodyItem) GetRecommendationsOk() (*string, bool)`

GetRecommendationsOk returns a tuple with the Recommendations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecommendations

`func (o *PoamRequestPutBodyItem) SetRecommendations(v string)`

SetRecommendations sets Recommendations field to given value.

### HasRecommendations

`func (o *PoamRequestPutBodyItem) HasRecommendations() bool`

HasRecommendations returns a boolean if a field has been set.

### GetMitigations

`func (o *PoamRequestPutBodyItem) GetMitigations() string`

GetMitigations returns the Mitigations field if non-nil, zero value otherwise.

### GetMitigationsOk

`func (o *PoamRequestPutBodyItem) GetMitigationsOk() (*string, bool)`

GetMitigationsOk returns a tuple with the Mitigations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMitigations

`func (o *PoamRequestPutBodyItem) SetMitigations(v string)`

SetMitigations sets Mitigations field to given value.

### HasMitigations

`func (o *PoamRequestPutBodyItem) HasMitigations() bool`

HasMitigations returns a boolean if a field has been set.

### GetResultingResidualRiskLevelAfterProposedMitigations

`func (o *PoamRequestPutBodyItem) GetResultingResidualRiskLevelAfterProposedMitigations() string`

GetResultingResidualRiskLevelAfterProposedMitigations returns the ResultingResidualRiskLevelAfterProposedMitigations field if non-nil, zero value otherwise.

### GetResultingResidualRiskLevelAfterProposedMitigationsOk

`func (o *PoamRequestPutBodyItem) GetResultingResidualRiskLevelAfterProposedMitigationsOk() (*string, bool)`

GetResultingResidualRiskLevelAfterProposedMitigationsOk returns a tuple with the ResultingResidualRiskLevelAfterProposedMitigations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResultingResidualRiskLevelAfterProposedMitigations

`func (o *PoamRequestPutBodyItem) SetResultingResidualRiskLevelAfterProposedMitigations(v string)`

SetResultingResidualRiskLevelAfterProposedMitigations sets ResultingResidualRiskLevelAfterProposedMitigations field to given value.

### HasResultingResidualRiskLevelAfterProposedMitigations

`func (o *PoamRequestPutBodyItem) HasResultingResidualRiskLevelAfterProposedMitigations() bool`

HasResultingResidualRiskLevelAfterProposedMitigations returns a boolean if a field has been set.

### SetResultingResidualRiskLevelAfterProposedMitigationsNil

`func (o *PoamRequestPutBodyItem) SetResultingResidualRiskLevelAfterProposedMitigationsNil(b bool)`

 SetResultingResidualRiskLevelAfterProposedMitigationsNil sets the value for ResultingResidualRiskLevelAfterProposedMitigations to be an explicit nil

### UnsetResultingResidualRiskLevelAfterProposedMitigations
`func (o *PoamRequestPutBodyItem) UnsetResultingResidualRiskLevelAfterProposedMitigations()`

UnsetResultingResidualRiskLevelAfterProposedMitigations ensures that no value is present for ResultingResidualRiskLevelAfterProposedMitigations, not even an explicit nil
### GetPredisposingConditions

`func (o *PoamRequestPutBodyItem) GetPredisposingConditions() string`

GetPredisposingConditions returns the PredisposingConditions field if non-nil, zero value otherwise.

### GetPredisposingConditionsOk

`func (o *PoamRequestPutBodyItem) GetPredisposingConditionsOk() (*string, bool)`

GetPredisposingConditionsOk returns a tuple with the PredisposingConditions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPredisposingConditions

`func (o *PoamRequestPutBodyItem) SetPredisposingConditions(v string)`

SetPredisposingConditions sets PredisposingConditions field to given value.

### HasPredisposingConditions

`func (o *PoamRequestPutBodyItem) HasPredisposingConditions() bool`

HasPredisposingConditions returns a boolean if a field has been set.

### SetPredisposingConditionsNil

`func (o *PoamRequestPutBodyItem) SetPredisposingConditionsNil(b bool)`

 SetPredisposingConditionsNil sets the value for PredisposingConditions to be an explicit nil

### UnsetPredisposingConditions
`func (o *PoamRequestPutBodyItem) UnsetPredisposingConditions()`

UnsetPredisposingConditions ensures that no value is present for PredisposingConditions, not even an explicit nil
### GetThreatDescription

`func (o *PoamRequestPutBodyItem) GetThreatDescription() string`

GetThreatDescription returns the ThreatDescription field if non-nil, zero value otherwise.

### GetThreatDescriptionOk

`func (o *PoamRequestPutBodyItem) GetThreatDescriptionOk() (*string, bool)`

GetThreatDescriptionOk returns a tuple with the ThreatDescription field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThreatDescription

`func (o *PoamRequestPutBodyItem) SetThreatDescription(v string)`

SetThreatDescription sets ThreatDescription field to given value.

### HasThreatDescription

`func (o *PoamRequestPutBodyItem) HasThreatDescription() bool`

HasThreatDescription returns a boolean if a field has been set.

### SetThreatDescriptionNil

`func (o *PoamRequestPutBodyItem) SetThreatDescriptionNil(b bool)`

 SetThreatDescriptionNil sets the value for ThreatDescription to be an explicit nil

### UnsetThreatDescription
`func (o *PoamRequestPutBodyItem) UnsetThreatDescription()`

UnsetThreatDescription ensures that no value is present for ThreatDescription, not even an explicit nil
### GetDevicesAffected

`func (o *PoamRequestPutBodyItem) GetDevicesAffected() string`

GetDevicesAffected returns the DevicesAffected field if non-nil, zero value otherwise.

### GetDevicesAffectedOk

`func (o *PoamRequestPutBodyItem) GetDevicesAffectedOk() (*string, bool)`

GetDevicesAffectedOk returns a tuple with the DevicesAffected field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDevicesAffected

`func (o *PoamRequestPutBodyItem) SetDevicesAffected(v string)`

SetDevicesAffected sets DevicesAffected field to given value.

### HasDevicesAffected

`func (o *PoamRequestPutBodyItem) HasDevicesAffected() bool`

HasDevicesAffected returns a boolean if a field has been set.

### SetDevicesAffectedNil

`func (o *PoamRequestPutBodyItem) SetDevicesAffectedNil(b bool)`

 SetDevicesAffectedNil sets the value for DevicesAffected to be an explicit nil

### UnsetDevicesAffected
`func (o *PoamRequestPutBodyItem) UnsetDevicesAffected()`

UnsetDevicesAffected ensures that no value is present for DevicesAffected, not even an explicit nil
### GetMilestones

`func (o *PoamRequestPutBodyItem) GetMilestones() []MilestonesRequiredPutMilestonesInner`

GetMilestones returns the Milestones field if non-nil, zero value otherwise.

### GetMilestonesOk

`func (o *PoamRequestPutBodyItem) GetMilestonesOk() (*[]MilestonesRequiredPutMilestonesInner, bool)`

GetMilestonesOk returns a tuple with the Milestones field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMilestones

`func (o *PoamRequestPutBodyItem) SetMilestones(v []MilestonesRequiredPutMilestonesInner)`

SetMilestones sets Milestones field to given value.

### HasMilestones

`func (o *PoamRequestPutBodyItem) HasMilestones() bool`

HasMilestones returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


