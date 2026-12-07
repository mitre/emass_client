# HwBaselineResponseGetDataInner


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**systemId** | **number** | [Required] Unique eMASS system identifier. | [optional] [default to undefined]
**hardwareId** | **string** | [Read-Only] GUID identifying the specific hardware asset. Required for a PUT call. | [optional] [default to undefined]
**assetName** | **string** | [Required] Name of the hardware asset. | [optional] [default to undefined]
**componentType** | **string** | [Optional] Type of the hardware asset. | [optional] [default to undefined]
**nickname** | **string** | [Optional] Nickname of the hardware asset. | [optional] [default to undefined]
**assetIpAddress** | **string** | [Optional] IP address of the hardware asset. | [optional] [default to undefined]
**publicFacing** | **boolean** | [Optional] Public facing is defined as any asset that is accessible from a commercial connection. | [optional] [default to undefined]
**virtualAsset** | **boolean** | [Optional] Determine if this is a virtual hardware asset. | [optional] [default to undefined]
**manufacturer** | **string** | [Optional] Manufacturer of the hardware asset. Populated with \&quot;Virtual\&quot; by default if Virtual Asset is true, however this can be overridden. | [optional] [default to undefined]
**modelNumber** | **string** | [Optional] Model number of the hardware asset. Populated with \&quot;Virtual\&quot; by default if Virtual Asset is true, however this can be overridden | [optional] [default to undefined]
**serialNumber** | **string** | [Optional] Serial number of the hardware asset. Populated with \&quot;Virtual\&quot; by default if Virtual Asset is true, however this can be overridden. | [optional] [default to undefined]
**OsIosFwVersion** | **string** | [Optional] Operating System, IOS, or Firmware version of the hardware asset. | [optional] [default to undefined]
**memorySizeType** | **string** | [Optional] Memory size / type of the hardware asset. | [optional] [default to undefined]
**location** | **string** | [Optional] Location of the hardware asset. | [optional] [default to undefined]
**approvalStatus** | **string** | [Optional] Approval status of the hardware asset. | [optional] [default to undefined]
**criticalAsset** | **boolean** | [Optional] Indicates whether the asset is a critical information system asset. | [optional] [default to undefined]
**publicFacingFqdn** | **string** | [Conditional] Public facing FQDN. Only applicable if Public Facing is set to true. | [optional] [default to undefined]
**publicFacingIpAddress** | **string** | [Conditional] Public facing IP address. Only applicable if Public Facing is set to true. | [optional] [default to undefined]
**publicFacingUrls** | **string** | [Conditional] Public facing URLs. Only applicable if Public Facing is set to true. | [optional] [default to undefined]

## Example

```typescript
import { HwBaselineResponseGetDataInner } from '@mitre/emass_client';

const instance: HwBaselineResponseGetDataInner = {
    systemId,
    hardwareId,
    assetName,
    componentType,
    nickname,
    assetIpAddress,
    publicFacing,
    virtualAsset,
    manufacturer,
    modelNumber,
    serialNumber,
    OsIosFwVersion,
    memorySizeType,
    location,
    approvalStatus,
    criticalAsset,
    publicFacingFqdn,
    publicFacingIpAddress,
    publicFacingUrls,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
