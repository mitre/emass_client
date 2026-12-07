# ArtifactsRequiredFields


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**filename** | **string** | [Required] File name should match exactly one file within the provided zip file. 1000 Characters. or Application/zip file. Max 30MB per artifact.  | [optional] [default to undefined]
**isTemplate** | **boolean** | [Required] Indicates whether an artifact template. | [optional] [default to undefined]
**type** | **string** | [Required] Artifact type options | [optional] [default to undefined]
**category** | **string** | [Required] Artifact category options | [optional] [default to undefined]

## Example

```typescript
import { ArtifactsRequiredFields } from '@mitre/emass_client';

const instance: ArtifactsRequiredFields = {
    filename,
    isTemplate,
    type,
    category,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
