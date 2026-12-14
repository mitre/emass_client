# MilestonesRequiredPutMilestonesInner


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**description** | **string** | [Required] Include milestone description. | [default to undefined]
**scheduledCompletionDate** | **number** | [Required] Required for ongoing and completed POA&amp;M items. Unix time format. | [default to undefined]
**isActive** | **boolean** | [Conditional] Optionally used in PUT to delete milestones when updating a POA&amp;M. | [default to undefined]

## Example

```typescript
import { MilestonesRequiredPutMilestonesInner } from '@mitre/emass_client';

const instance: MilestonesRequiredPutMilestonesInner = {
    description,
    scheduledCompletionDate,
    isActive,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
