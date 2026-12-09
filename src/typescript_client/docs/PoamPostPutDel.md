# PoamPostPutDel


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**systemId** | **number** | The system identifier for the system being updated. | [optional] [default to undefined]
**poamId** | **number** | The newly created POAM identifier | [optional] [default to undefined]
**externalUid** | **string** | The unique identifier external to the eMASS application for use with associating POA&amp;Ms. 100 Characters. | [optional] [default to undefined]
**success** | **boolean** | Indicates if operations result (success/fail) | [optional] [default to undefined]
**errors** | **Array&lt;any&gt;** |  | [optional] [default to undefined]

## Example

```typescript
import { PoamPostPutDel } from '@mitre/emass_client';

const instance: PoamPostPutDel = {
    systemId,
    poamId,
    externalUid,
    success,
    errors,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
