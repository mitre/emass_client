# ControlsConditionalFields


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**commonControlProvider** | **string** | [Conditional] Indicate the type of Common Control Provider for an Inherited Security Control. | [optional] [default to undefined]
**naJustification** | **string** | [Conditional] Provide justification for Security Controls deemed Not Applicable to the system. | [optional] [default to undefined]
**slcmCriticality** | **string** | [Conditional] Criticality of Security Control regarding SLCM. Character Limit &#x3D; 2,000. | [optional] [default to undefined]
**slcmFrequency** | **string** | [Conditional] SLCM frequency | [optional] [default to undefined]
**slcmMethod** | **string** | [Conditional] SLCM method utilized | [optional] [default to undefined]
**slcmReporting** | **string** | [Conditional] Method for reporting Security Control for SLCM. Character Limit &#x3D; 2,000. | [optional] [default to undefined]
**slcmTracking** | **string** | [Conditional] How Non-Compliant Security Controls will be tracked for SLCM. Character Limit &#x3D; 2,000. | [optional] [default to undefined]
**slcmComments** | **string** | [Conditional] Additional comments for Security Control regarding SLCM. Character Limit &#x3D; 4,000. | [optional] [default to undefined]

## Example

```typescript
import { ControlsConditionalFields } from '@mitre/emass_client';

const instance: ControlsConditionalFields = {
    commonControlProvider,
    naJustification,
    slcmCriticality,
    slcmFrequency,
    slcmMethod,
    slcmReporting,
    slcmTracking,
    slcmComments,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
