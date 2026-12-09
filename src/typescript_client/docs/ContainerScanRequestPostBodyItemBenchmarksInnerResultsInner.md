# ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ruleId** | **string** | [Required] Identifier for the compliance result, vulnerability, etc. the result is for | [default to undefined]
**status** | **string** | [Required] Benchmark result status | [default to undefined]
**lastSeen** | **number** | Date last seen, Unix date format | [default to undefined]
**message** | **string** | [Optional] Comments for the result | [optional] [default to undefined]

## Example

```typescript
import { ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner } from '@mitre/emass_client';

const instance: ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner = {
    ruleId,
    status,
    lastSeen,
    message,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
