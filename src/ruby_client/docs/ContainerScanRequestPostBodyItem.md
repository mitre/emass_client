# EmassClient::ContainerScanRequestPostBodyItem

## Properties

| Name | Type | Description | Notes |
| ---- | ---- | ----------- | ----- |
| **container_id** | **String** | [Required] Unique identifier of the container |  |
| **container_name** | **String** | [Required] Friendly name of the container |  |
| **time** | **Integer** | [Required] Datetime of scan/result. Unix date format |  |
| **pod_name** | **String** | [Optional] Name of pod (e.g. Kubernetes pod) | [optional] |
| **pod_ip** | **String** | [Optional] IP address of pod | [optional] |
| **namespace** | **String** | [Optional] Namespace of container in container orchestration (e.g. Kubernetes namespace) | [optional] |
| **tags** | [**CloudResourcesRequestPostBodyItemTags**](CloudResourcesRequestPostBodyItemTags.md) |  | [optional] |
| **benchmarks** | [**Array&lt;ContainerScanRequestPostBodyItemBenchmarksInner&gt;**](ContainerScanRequestPostBodyItemBenchmarksInner.md) |  | [optional] |

## Example

```ruby
require 'emass_client'

instance = EmassClient::ContainerScanRequestPostBodyItem.new(
  container_id: 157ac21c-49b4-4faf-a4ac-bfefd869ba3b,
  container_name: command-control,
  time: 1648217219,
  pod_name: command-control-955596ffc,
  pod_ip: 1.1.1.101,
  namespace: command-control,
  tags: null,
  benchmarks: null
)
```

