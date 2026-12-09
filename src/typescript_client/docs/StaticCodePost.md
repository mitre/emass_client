# StaticCodePost


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**applicationName** | **string** | [Required] Name of the software application that was assessed. | [optional] [default to undefined]
**version** | **string** | [Required] The version of the application. | [optional] [default to undefined]
**success** | **boolean** |  | [optional] [default to undefined]
**systemId** | **number** |  | [optional] [default to undefined]
**errors** | **Array&lt;any&gt;** |  | [optional] [default to undefined]

## Example

```typescript
import { StaticCodePost } from '@mitre/emass_client';

const instance: StaticCodePost = {
    applicationName,
    version,
    success,
    systemId,
    errors,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
