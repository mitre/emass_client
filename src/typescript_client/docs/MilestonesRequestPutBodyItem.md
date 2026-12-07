# MilestonesRequestPutBodyItem


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**milestoneId** | **number** | [Required] Unique milestone identifier. | [default to undefined]
**description** | **string** | [Required] Provide a description of the milestone. | [default to undefined]
**scheduledCompletionDate** | **number** | [Required] Unix date format. | [default to undefined]

## Example

```typescript
import { MilestonesRequestPutBodyItem } from '@mitre/emass_client';

const instance: MilestonesRequestPutBodyItem = {
    milestoneId,
    description,
    scheduledCompletionDate,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
