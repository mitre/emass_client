# PacRequestPostBodyItem


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**workflow** | **string** | [Required] The PAC workflow | [default to undefined]
**name** | **string** | [Required] Package name. 100 Characters. | [default to undefined]
**comments** | **string** | [Required] Character Limit &#x3D; 4,000. | [default to undefined]

## Example

```typescript
import { PacRequestPostBodyItem } from '@mitre/emass_client';

const instance: PacRequestPostBodyItem = {
    workflow,
    name,
    comments,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
