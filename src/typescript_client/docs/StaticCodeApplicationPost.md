# StaticCodeApplicationPost


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**rawSeverity** | **string** | [Optional] Scan vulnerability ratting | [optional] [default to undefined]
**codeCheckName** | **string** | [Required] Name of the software vulnerability or weakness. | [optional] [default to undefined]
**count** | **number** | [Required] Number of instances observed for a specified finding. | [optional] [default to undefined]
**scanDate** | **number** | [Required] The date of the scan. Unix date format. | [optional] [default to undefined]
**cweId** | **string** | [Required] The Common Weakness Enumerator (CWE) identifier. | [optional] [default to undefined]
**clearFindings** | **boolean** | [Optional] When used by itself, can clear out all application findings for a single application/version pairing. | [optional] [default to undefined]

## Example

```typescript
import { StaticCodeApplicationPost } from '@mitre/emass_client';

const instance: StaticCodeApplicationPost = {
    rawSeverity,
    codeCheckName,
    count,
    scanDate,
    cweId,
    clearFindings,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
