# APIRuleFailedMeta


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**code** | **number** |  | [optional] [default to 490]
**errorMessage** | **string** |  | [optional] [default to 'Request has failed because too much data was requested in a single batch. This error is specific to eMASS']

## Example

```typescript
import { APIRuleFailedMeta } from '@mitre/emass_client';

const instance: APIRuleFailedMeta = {
    code,
    errorMessage,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
