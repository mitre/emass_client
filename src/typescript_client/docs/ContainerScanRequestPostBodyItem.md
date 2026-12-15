# ContainerScanRequestPostBodyItem


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**containerId** | **string** | [Required] Unique identifier of the container | [default to undefined]
**containerName** | **string** | [Required] Friendly name of the container | [default to undefined]
**time** | **number** | [Required] Datetime of scan/result. Unix date format | [default to undefined]
**podName** | **string** | [Optional] Name of pod (e.g. Kubernetes pod) | [optional] [default to undefined]
**podIp** | **string** | [Optional] IP address of pod | [optional] [default to undefined]
**namespace** | **string** | [Optional] Namespace of container in container orchestration (e.g. Kubernetes namespace) | [optional] [default to undefined]
**tags** | [**CloudResourcesRequestPostBodyItemTags**](CloudResourcesRequestPostBodyItemTags.md) |  | [optional] [default to undefined]
**benchmarks** | [**Array&lt;ContainerScanRequestPostBodyItemBenchmarksInner&gt;**](ContainerScanRequestPostBodyItemBenchmarksInner.md) |  | [optional] [default to undefined]

## Example

```typescript
import { ContainerScanRequestPostBodyItem } from '@mitre/emass_client';

const instance: ContainerScanRequestPostBodyItem = {
    containerId,
    containerName,
    time,
    podName,
    podIp,
    namespace,
    tags,
    benchmarks,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
