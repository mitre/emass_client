# DeviceScanResultsResponsePostDataInner


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**filename** | **string** | [Required] single binary file. Specific file extensions are expected depending upon the scanType parameter. | [optional] [default to undefined]
**assetsImported** | **number** | Number of assets imported from the scan file. | [optional] [default to undefined]
**success** | **boolean** |  | [optional] [default to undefined]
**systemId** | **number** |  | [optional] [default to undefined]
**errors** | **Array&lt;any&gt;** |  | [optional] [default to undefined]

## Example

```typescript
import { DeviceScanResultsResponsePostDataInner } from '@mitre/emass_client';

const instance: DeviceScanResultsResponsePostDataInner = {
    filename,
    assetsImported,
    success,
    systemId,
    errors,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
