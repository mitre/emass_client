# PoamResponseGetSystemsDataInner


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**systemId** | **number** | [Required] Unique eMASS system identifier. | [optional] [default to undefined]
**poamId** | **number** | [Required] Unique item identifier | [optional] [default to undefined]
**displayPoamId** | **number** | [Required] Globally unique identifier for individual POA&amp;M Items, seen on the front-end as ID. | [optional] [default to undefined]
**status** | **string** | [Required] The POA&amp;M status | [optional] [default to undefined]
**vulnerabilityDescription** | **string** | [Required] Provide a description of the POA&amp;M Item. 2000 Characters. | [optional] [default to undefined]
**sourceIdentifyingVulnerability** | **string** | [Required] Include Source Identifying Vulnerability text. 2000 Characters. | [optional] [default to undefined]
**pocOrganization** | **string** | [Required] Organization/Office represented. 100 Characters. | [optional] [default to undefined]
**resources** | **string** | [Required] List of resources used. 250 Characters. | [optional] [default to undefined]
**identifiedInCFOAuditOrOtherReview** | **boolean** | [Required] If not specified, this field will be set to false because it does not accept a null value. VA only | [optional] [default to undefined]
**pocFirstName** | **string** | [Conditional] First name of POC. 100 Characters. | [optional] [default to undefined]
**pocLastName** | **string** | [Conditional] Last name of POC. 100 Characters. | [optional] [default to undefined]
**pocEmail** | **string** | [Conditional] Email address of POC. 100 Characters. | [optional] [default to undefined]
**pocPhoneNumber** | **string** | [Conditional] Phone number of POC (area code) ***-**** format. 100 Characters. | [optional] [default to undefined]
**severity** | **string** | [Conditional] Required for approved items. Values include the following options: (Very Low, Low, Moderate,High,Very High) | [optional] [default to undefined]
**scheduledCompletionDate** | **number** | [Conditional] Required for ongoing and completed POA&amp;M items. Unix time format. | [optional] [default to undefined]
**completionDate** | **number** | [Conditional] Field is required for completed POA&amp;M items. Unix time format. | [optional] [default to undefined]
**comments** | **string** | [Conditional] Field is required for completed and risk accepted POA&amp;M items. 2000 Characters | [optional] [default to undefined]
**personnelResourcesFundedBaseHours** | **number** | [Conditional] At least one of the following is required and must be completed for each POA&amp;M Item:   Personnel Resources-&gt; Funded Base Hours   Personnel Resources-&gt; Unfunded Base Hours   Non-Personnel Resources-&gt; Funded Amount   Non-Personnel Resources-&gt; Unfunded Amount Displays numbers to the second decimal point (e.g., 100.00). VA only.  | [optional] [default to undefined]
**personnelResourcesCostCode** | **string** | [Conditional] Required if Personnel Resources: Funded Base Hours is populated. Only accepts values present in the field\&#39;s lookup table (modifiable by eMASS System Admins). VA only.  | [optional] [default to undefined]
**personnelResourcesUnfundedBaseHours** | **number** | [Conditional] At least one of the following is required and must be completed for each POA&amp;M Item:   Personnel Resources-&gt; Funded Base Hours   Personnel Resources-&gt; Unfunded Base Hours   Non-Personnel Resources-&gt; Funded Amount   Non-Personnel Resources-&gt; Unfunded Amount Displays numbers to the second decimal point (e.g., 100.00). VA only.  | [optional] [default to undefined]
**personnelResourcesNonfundingObstacle** | **string** | [Conditional] Required if Personnel Resources: Unfunded Base Hours is populated. Only accepts values present in the field\&#39;s lookup table (modifiable by eMASS System Admins). VA only.  | [optional] [default to undefined]
**personnelResourcesNonfundingObstacleOtherReason** | **string** | [Conditional] Required if the value \&quot;Other\&quot; is populated for the field Personnel Resources: Non-Funding Obstacle. VA only. | [optional] [default to undefined]
**nonPersonnelResourcesFundedAmount** | **number** | [Conditional] At least one of the following is required and must be completed for each POA&amp;M Item:   Personnel Resources-&gt; Funded Base Hours   Personnel Resources-&gt; Unfunded Base Hours   Non-Personnel Resources-&gt; Funded Amount   Non-Personnel Resources-&gt; Unfunded Amount Displays numbers to the second decimal point (e.g., 100.00). VA only.  | [optional] [default to undefined]
**nonPersonnelResourcesCostCode** | **string** | [Conditional] Required if Non-Personnel Resources: Funded Amount is populated. Only accepts values present in the field\&#39;s lookup table (modifiable by eMASS System Admins). VA only.  | [optional] [default to undefined]
**nonPersonnelResourcesUnfundedAmount** | **number** | [Conditional] At least one of the following is required and must be completed for each POA&amp;M Item:   Personnel Resources-&gt; Funded Base Hours   Personnel Resources-&gt; Unfunded Base Hours   Non-Personnel Resources-&gt; Funded Amount   Non-Personnel Resources-&gt; Unfunded Amount Displays numbers to the second decimal point (e.g., 100.00). VA only.  | [optional] [default to undefined]
**nonPersonnelResourcesNonfundingObstacle** | **string** | [Conditional] Required if Non-Personnel Resources: Unfunded Amount is populated. Only accepts values present in the field\&#39;s lookup table (modifiable by eMASS System Admins). VA only.  | [optional] [default to undefined]
**nonPersonnelResourcesNonfundingObstacleOtherReason** | **string** | [Conditional] Required if the value \&quot;Other\&quot; is populated for the field Non-Personnel Resources: Non-Funding Obstacle. VA only. | [optional] [default to undefined]
**milestones** | [**Array&lt;MilestonesGet&gt;**](MilestonesGet.md) |  | [optional] [default to undefined]
**externalUid** | **string** | [Optional] Unique identifier external to the eMASS application for use with associating POA&amp;Ms. 100 Characters. | [optional] [default to undefined]
**controlAcronym** | **string** | [Optional] Control acronym associated with the POA&amp;M Item. NIST SP 800-53 Revision 4 defined. | [optional] [default to undefined]
**assessmentProcedure** | **string** | [Optional] The Security Control Assessment Procedure being associated with the POA&amp;M Item. | [optional] [default to undefined]
**securityChecks** | **string** | [Optional] Security Checks that are associated with the POA&amp;M. | [optional] [default to undefined]
**rawSeverity** | **string** | [Optional] Scan vulnerability ratting Values include the following options: (Very Low, Low, Moderate,High,Very High) | [optional] [default to undefined]
**relevanceOfThreat** | **string** | [Optional] Values include the following options (Very Low, Low, Moderate,High,Very High) | [optional] [default to undefined]
**likelihood** | **string** | [Optional] Values include the following options (Very Low, Low, Moderate,High,Very High) | [optional] [default to undefined]
**impact** | **string** | [Optional] Values include the following options (Very Low, Low, Moderate,High,Very High) | [optional] [default to undefined]
**impactDescription** | **string** | [Optional] Include description of Security Control\&#39;s impact. | [optional] [default to undefined]
**residualRiskLevel** | **string** | [Optional] Values include the following options (Very Low, Low, Moderate,High,Very High) | [optional] [default to undefined]
**recommendations** | **string** | [Optional] Include recommendations. Character Limit &#x3D; 2,000. | [optional] [default to undefined]
**mitigations** | **string** | [Optional] Include mitigation explanation. 2000 Characters. | [optional] [default to undefined]
**resultingResidualRiskLevelAfterProposedMitigations** | **string** | [Optional] Indicate the risk level expected after any proposed mitigations are implemented. Proposed mitigations should be appropriately documented as POA&amp;M milestones. Navy only. | [optional] [default to undefined]
**predisposingConditions** | **string** | [Optional] A predisposing condition is a condition existing within an organization, a mission or business process, enterprise architecture, information system/PIT, or environment of operation, which affects (i.e., increases or decreases) the likelihood that threat events, once initiated, result in adverse impacts. Navy only. | [optional] [default to undefined]
**threatDescription** | **string** | [Optional] Describe the identified threat(s) and relevance to the information system. Navy only. | [optional] [default to undefined]
**devicesAffected** | **string** | [Optional] List any affected devices by hostname. If all devices in the information system are affected, state \&#39;system\&#39; or \&#39;all\&#39;. Navy only | [optional] [default to undefined]
**conditionId** | **string** | [Read-Only] Unique identifier of the authorization term/condition linked to the POA&amp;M Item. | [optional] [default to undefined]
**isInherited** | **boolean** | [Read-only] Indicates whether a test result is inherited. | [optional] [default to undefined]
**cci** | **string** | [Read-Only] CCI associated with POA&amp;M Item. | [optional] [default to undefined]
**reviewStatus** | **string** | [Read-Only] Values include the following options: (Not Approved,Under Review,Approved) | [optional] [default to undefined]
**createdDate** | **number** | [Read-Only] Timestamp representing when the POA&amp;M Item was entered into the database. | [optional] [default to undefined]
**extensionDate** | **number** | [Read-Only] Value returned for a POA&amp;M Item with review status \&quot;Approved\&quot; and has a milestone with a scheduled completion date that extends beyond the POA&amp;M Item\&#39;s scheduled completion date.  | [optional] [default to undefined]
**pendingExtensionDate** | **number** | [Read-Only] Value returned for a POA&amp;M Item with a review status of \&quot;Approved\&quot; and an unapproved milestone with a scheduled completion date that extends beyond the POA&amp;M Item\&#39;s scheduled completion date.  | [optional] [default to undefined]
**artifacts** | **string** | [Read-Only] Lists the filenames of any artifact files attached to the POA&amp;M Item. Multiple values are separated by “; ”. | [optional] [default to undefined]

## Example

```typescript
import { PoamResponseGetSystemsDataInner } from '@mitre/emass_client';

const instance: PoamResponseGetSystemsDataInner = {
    systemId,
    poamId,
    displayPoamId,
    status,
    vulnerabilityDescription,
    sourceIdentifyingVulnerability,
    pocOrganization,
    resources,
    identifiedInCFOAuditOrOtherReview,
    pocFirstName,
    pocLastName,
    pocEmail,
    pocPhoneNumber,
    severity,
    scheduledCompletionDate,
    completionDate,
    comments,
    personnelResourcesFundedBaseHours,
    personnelResourcesCostCode,
    personnelResourcesUnfundedBaseHours,
    personnelResourcesNonfundingObstacle,
    personnelResourcesNonfundingObstacleOtherReason,
    nonPersonnelResourcesFundedAmount,
    nonPersonnelResourcesCostCode,
    nonPersonnelResourcesUnfundedAmount,
    nonPersonnelResourcesNonfundingObstacle,
    nonPersonnelResourcesNonfundingObstacleOtherReason,
    milestones,
    externalUid,
    controlAcronym,
    assessmentProcedure,
    securityChecks,
    rawSeverity,
    relevanceOfThreat,
    likelihood,
    impact,
    impactDescription,
    residualRiskLevel,
    recommendations,
    mitigations,
    resultingResidualRiskLevelAfterProposedMitigations,
    predisposingConditions,
    threatDescription,
    devicesAffected,
    conditionId,
    isInherited,
    cci,
    reviewStatus,
    createdDate,
    extensionDate,
    pendingExtensionDate,
    artifacts,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
