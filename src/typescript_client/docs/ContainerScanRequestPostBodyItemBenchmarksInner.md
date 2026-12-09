# ContainerScanRequestPostBodyItemBenchmarksInner


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**benchmark** | **string** | [Required] Identifier of the benchmark/grouping of compliance results. (e.g. for STIG results, provide the benchmark id for the STIG technology) | [default to undefined]
**isBaseline** | **boolean** | [Optional] True/false flag for providing results as baseline. If true, all existing compliance results for the provided benchmark within the container will be replaced by results in the current call | [optional] [default to undefined]
**version** | **number** | [Optional] The benchmark version. | [optional] [default to undefined]
**release** | **number** | [Optional] The benchmark release. | [optional] [default to undefined]
**results** | [**Array&lt;ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner&gt;**](ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner.md) |  | [optional] [default to undefined]

## Example

```typescript
import { ContainerScanRequestPostBodyItemBenchmarksInner } from '@mitre/emass_client';

const instance: ContainerScanRequestPostBodyItemBenchmarksInner = {
    benchmark,
    isBaseline,
    version,
    release,
    results,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
