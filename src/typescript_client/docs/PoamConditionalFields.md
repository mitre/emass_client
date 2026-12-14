# PoamConditionalFields


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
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

## Example

```typescript
import { PoamConditionalFields } from '@mitre/emass_client';

const instance: PoamConditionalFields = {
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
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
