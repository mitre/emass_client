# TestResultsPost


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**cci** | **string** | CCI associated with test result. | [optional] [default to undefined]
**success** | **boolean** | Indicates if operations result (success/fail) | [optional] [default to undefined]
**systemId** | **number** | The system identifier for the system being updated. | [optional] [default to undefined]
**errors** | **Array&lt;any&gt;** |  | [optional] [default to undefined]

## Example

```typescript
import { TestResultsPost } from '@mitre/emass_client';

const instance: TestResultsPost = {
    cci,
    success,
    systemId,
    errors,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
