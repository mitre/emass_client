# EmassClient::ContainerScanRequestPostBodyItemBenchmarksInner

## Properties

| Name | Type | Description | Notes |
| ---- | ---- | ----------- | ----- |
| **benchmark** | **String** | [Required] Identifier of the benchmark/grouping of compliance results. (e.g. for STIG results, provide the benchmark id for the STIG technology) |  |
| **is_baseline** | **Boolean** | [Optional] True/false flag for providing results as baseline. If true, all existing compliance results for the provided benchmark within the container will be replaced by results in the current call | [optional] |
| **version** | **Integer** | [Optional] The benchmark version. | [optional] |
| **release** | **Integer** | [Optional] The benchmark release. | [optional] |
| **results** | [**Array&lt;ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner&gt;**](ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner.md) |  | [optional] |

## Example

```ruby
require 'emass_client'

instance = EmassClient::ContainerScanRequestPostBodyItemBenchmarksInner.new(
  benchmark: RHEL_8_STIG,
  is_baseline: false,
  version: 2,
  release: 4,
  results: null
)
```

