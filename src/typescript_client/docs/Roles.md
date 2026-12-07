# Roles


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**roleCategory** | **string** | [Required] System role categories | [optional] [default to undefined]
**role** | **string** | [Required] System role description | [optional] [default to undefined]
**users** | [**Array&lt;Users&gt;**](Users.md) |  | [optional] [default to undefined]

## Example

```typescript
import { Roles } from '@mitre/emass_client';

const instance: Roles = {
    roleCategory,
    role,
    users,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
