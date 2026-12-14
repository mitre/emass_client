# PoamIds


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**systemId** | **number** | [Required] Unique eMASS system identifier. | [optional] [default to undefined]
**poamId** | **number** | [Required] Unique item identifier | [optional] [default to undefined]
**displayPoamId** | **number** | [Required] Globally unique identifier for individual POA&amp;M Items, seen on the front-end as ID. | [optional] [default to undefined]

## Example

```typescript
import { PoamIds } from '@mitre/emass_client';

const instance: PoamIds = {
    systemId,
    poamId,
    displayPoamId,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
