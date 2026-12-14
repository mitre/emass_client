# Stage


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**name** | **string** | [Read-Only] Name of the stage. For older workflows, this will match the user assigned to the stage. | [optional] [default to undefined]
**transitions** | [**Array&lt;DefinitionTransitions&gt;**](DefinitionTransitions.md) |  | [optional] [default to undefined]

## Example

```typescript
import { Stage } from '@mitre/emass_client';

const instance: Stage = {
    name,
    transitions,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
