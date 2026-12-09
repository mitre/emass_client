# WorkflowDefinitionGet


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**workflowUid** | **string** | [Read-Only] Unique workflow definition identifier. | [optional] [default to undefined]
**workflow** | **string** | [Read-Only] The workflow type. | [optional] [default to undefined]
**version** | **string** | [Read-Only] Version of the workflow definition. | [optional] [default to undefined]
**description** | **string** | [Read-Only] Description of the workflow or the stage transition. | [optional] [default to undefined]
**isActive** | **boolean** | [Read-Only] Returns true if the workflow is available to the site. | [optional] [default to undefined]
**stages** | [**Array&lt;Stage&gt;**](Stage.md) |  | [optional] [default to undefined]

## Example

```typescript
import { WorkflowDefinitionGet } from '@mitre/emass_client';

const instance: WorkflowDefinitionGet = {
    workflowUid,
    workflow,
    version,
    description,
    isActive,
    stages,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
