# InstanceTransitions


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**comments** | **string** | [Read-Only] Comments entered by the user when performing the transition. | [optional] [default to undefined]
**createdBy** | **string** | [Read-Only] User that performed the workflow transition. | [optional] [default to undefined]
**createdDate** | **number** | [Read-Only] Date the workflow instance or the workflow transition was created. | [optional] [default to undefined]
**description** | **string** | [Read-Only] Description of the stage transition. This matches the action dropdown that appears for PAC users. | [optional] [default to undefined]
**endStage** | **string** | [Read-Only] The landing stage that is active after performing a transition. | [optional] [default to undefined]
**startStage** | **string** | [Read-Only] The beginning stage that is active before performing a transition. | [optional] [default to undefined]

## Example

```typescript
import { InstanceTransitions } from '@mitre/emass_client';

const instance: InstanceTransitions = {
    comments,
    createdBy,
    createdDate,
    description,
    endStage,
    startStage,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
