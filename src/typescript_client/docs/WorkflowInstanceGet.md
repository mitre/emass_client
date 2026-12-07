# WorkflowInstanceGet


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**workflowUid** | **string** | [Read-Only] Unique workflow definition identifier. | [optional] [default to undefined]
**systemId** | **number** | [Read-only] Unique system record identifier. | [optional] [default to undefined]
**systemName** | **string** | [Read-Only] The system name. | [optional] [default to undefined]
**workflowInstanceId** | **number** | [Read-Only] Unique workflow instance identifier. | [optional] [default to undefined]
**packageName** | **string** | [Read-Only] The package name. | [optional] [default to undefined]
**createdDate** | **number** | [Read-Only] Date the workflow instance or the workflow transition was created. | [optional] [default to undefined]
**lastEditedDate** | **number** | [Read-Only] Date the workflow was last acted on. | [optional] [default to undefined]
**lastEditedBy** | **string** | [Read-Only] User that last acted on the workflow. | [optional] [default to undefined]
**workflow** | **string** | [Read-Only] The workflow type. | [optional] [default to undefined]
**version** | **number** | [Read-Only] Version of the workflow definition. | [optional] [default to undefined]
**currentStage** | **string** | [Read-Only] Name of the current stage. | [optional] [default to undefined]
**transitions** | [**Array&lt;InstanceTransitions&gt;**](InstanceTransitions.md) |  | [optional] [default to undefined]

## Example

```typescript
import { WorkflowInstanceGet } from '@mitre/emass_client';

const instance: WorkflowInstanceGet = {
    workflowUid,
    systemId,
    systemName,
    workflowInstanceId,
    packageName,
    createdDate,
    lastEditedDate,
    lastEditedBy,
    workflow,
    version,
    currentStage,
    transitions,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
