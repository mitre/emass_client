# WorkflowInstancesResponseGet


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**meta** | [**Response200**](Response200.md) |  | [optional] [default to undefined]
**data** | [**Array&lt;WorkflowInstanceGet&gt;**](WorkflowInstanceGet.md) |  | [optional] [default to undefined]
**pagination** | [**WorkflowInstancesResponseGetPagination**](WorkflowInstancesResponseGetPagination.md) |  | [optional] [default to undefined]

## Example

```typescript
import { WorkflowInstancesResponseGet } from '@mitre/emass_client';

const instance: WorkflowInstancesResponseGet = {
    meta,
    data,
    pagination,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
