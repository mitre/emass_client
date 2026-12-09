# HwBaselineConditionalFields


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**publicFacingFqdn** | **string** | [Conditional] Public facing FQDN. Only applicable if Public Facing is set to true. | [optional] [default to undefined]
**publicFacingIpAddress** | **string** | [Conditional] Public facing IP address. Only applicable if Public Facing is set to true. | [optional] [default to undefined]
**publicFacingUrls** | **string** | [Conditional] Public facing URLs. Only applicable if Public Facing is set to true. | [optional] [default to undefined]

## Example

```typescript
import { HwBaselineConditionalFields } from '@mitre/emass_client';

const instance: HwBaselineConditionalFields = {
    publicFacingFqdn,
    publicFacingIpAddress,
    publicFacingUrls,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
