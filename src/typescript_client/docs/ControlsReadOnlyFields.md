# ControlsReadOnlyFields


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**name** | **string** | [Read-only] Name of the system record. | [optional] [default to undefined]
**ccis** | **string** | [Read-only] Comma separated list of CCIs associated with the control. | [optional] [default to undefined]
**isInherited** | **boolean** | [Read-only] Indicates whether a control is inherited. | [optional] [default to undefined]
**modifiedByOverlays** | **string** | [Read-only] List of overlays that affect the control. | [optional] [default to undefined]
**includedStatus** | **string** | [Read-only] Indicates the manner by which a control was included in the system\&#39;s categorization. | [optional] [default to undefined]
**complianceStatus** | **string** | [Read-only] Compliance of the control. | [optional] [default to undefined]

## Example

```typescript
import { ControlsReadOnlyFields } from '@mitre/emass_client';

const instance: ControlsReadOnlyFields = {
    name,
    ccis,
    isInherited,
    modifiedByOverlays,
    includedStatus,
    complianceStatus,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
