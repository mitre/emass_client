# MilestonesGet


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**systemId** | **number** | [Required] Unique eMASS system identifier. | [optional] [default to undefined]
**milestoneId** | **number** | [Required] Unique item identifier. | [optional] [default to undefined]
**poamId** | **number** | [Required] Unique item identifier. | [optional] [default to undefined]
**description** | **string** | [Required] Include milestone description. | [optional] [default to undefined]
**scheduledCompletionDate** | **number** | [Required] Required for ongoing and completed POA&amp;M items. Unix time format. | [optional] [default to undefined]
**reviewStatus** | **string** | [Read-Only] Values include the following options: (Not Approved,Under Review,Approved). | [optional] [default to undefined]
**createdBy** | **string** | [Read-Only] Last, first name of the user that created the milestone. | [optional] [default to undefined]
**createdDate** | **number** | [Read-Only] Timestamp representing when the milestone was entered into the database. | [optional] [default to undefined]

## Example

```typescript
import { MilestonesGet } from '@mitre/emass_client';

const instance: MilestonesGet = {
    systemId,
    milestoneId,
    poamId,
    description,
    scheduledCompletionDate,
    reviewStatus,
    createdBy,
    createdDate,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
