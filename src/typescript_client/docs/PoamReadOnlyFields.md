# PoamReadOnlyFields


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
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
import { PoamReadOnlyFields } from '@mitre/emass_client';

const instance: PoamReadOnlyFields = {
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
