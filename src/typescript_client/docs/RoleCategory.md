# RoleCategory


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**systemId** | **number** | [Read-only] Unique system record identifier. | [optional] [default to undefined]
**systemName** | **string** | [Read-only] Name of the system record. | [optional] [default to undefined]
**systemAcronym** | **string** | [Read-only] Acronym of the system record. | [optional] [default to undefined]
**roles** | [**Array&lt;Roles&gt;**](Roles.md) |  | [optional] [default to undefined]

## Example

```typescript
import { RoleCategory } from '@mitre/emass_client';

const instance: RoleCategory = {
    systemId,
    systemName,
    systemAcronym,
    roles,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
