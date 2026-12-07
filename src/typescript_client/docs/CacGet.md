# CacGet


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**systemId** | **number** | [Required] Unique eMASS system identifier. | [optional] [default to undefined]
**controlAcronym** | **string** | [Required] System acronym name. | [optional] [default to undefined]
**complianceStatus** | **string** | [Read-only] Compliance status of the control. | [optional] [default to undefined]
**currentStageName** | **string** | [Read-Only] Role in current stage. | [optional] [default to undefined]
**currentStage** | **number** | [Read-Only] Current step in the Control Approval Chain. | [optional] [default to undefined]
**totalStages** | **number** | [Read-Only] Total number of steps in Control Approval Chain. | [optional] [default to undefined]
**comments** | **string** | [Conditional] Control Approval Chain comments - 2000 Characters. | [optional] [default to undefined]

## Example

```typescript
import { CacGet } from '@mitre/emass_client';

const instance: CacGet = {
    systemId,
    controlAcronym,
    complianceStatus,
    currentStageName,
    currentStage,
    totalStages,
    comments,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
