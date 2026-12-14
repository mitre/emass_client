# PacGet


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**workflow** | **string** | [Required] Values include the following:(Assess and Authorize, Assess Only, Security Plan Approval) | [optional] [default to undefined]
**name** | **string** | [Required] Package name. 100 Characters. | [optional] [default to undefined]
**currentStageName** | **string** | [Read-Only] Name of the current stage in the active workflow. | [optional] [default to undefined]
**currentStage** | **number** | [Read-Only] Number of the current stage in the active workflow. | [optional] [default to undefined]
**totalStages** | **number** | [Read-Only] Total number of stages in the active workflow. | [optional] [default to undefined]
**daysAtCurrentStage** | **number** | [Read-Only] Indicates the number of days at current workflow stage. | [optional] [default to undefined]
**comments** | **string** | [Required]] Comments submitted upon initiation of the indicated workflow. Character Limit &#x3D; 4,000. | [optional] [default to undefined]

## Example

```typescript
import { PacGet } from '@mitre/emass_client';

const instance: PacGet = {
    workflow,
    name,
    currentStageName,
    currentStage,
    totalStages,
    daysAtCurrentStage,
    comments,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
