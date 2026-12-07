# ArtifactsReadOnlyFields


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**isInherited** | **boolean** | [Read-only] Indicates whether an artifact is inherited. | [optional] [default to undefined]
**ccis** | **string** | [Read-Only] CCI mapping for Assessment Procedures associated with the artifact. | [optional] [default to undefined]
**mimeContentType** | **string** | [Read-Only] Standard MIME content type derived from file extension. | [optional] [default to undefined]
**fileSize** | **string** | [Read-Only] File size of attached artifact. | [optional] [default to undefined]

## Example

```typescript
import { ArtifactsReadOnlyFields } from '@mitre/emass_client';

const instance: ArtifactsReadOnlyFields = {
    isInherited,
    ccis,
    mimeContentType,
    fileSize,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
