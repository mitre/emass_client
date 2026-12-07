# EmassClient::ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner

## Properties

| Name | Type | Description | Notes |
| ---- | ---- | ----------- | ----- |
| **rule_id** | **String** | [Required] Identifier for the compliance result, vulnerability, etc. the result is for |  |
| **status** | **String** | [Required] Benchmark result status |  |
| **last_seen** | **Integer** | Date last seen, Unix date format |  |
| **message** | **String** | [Optional] Comments for the result | [optional] |

## Example

```ruby
require 'emass_client'

instance = EmassClient::ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner.new(
  rule_id: SV-230221r743913_rule,
  status: Pass,
  last_seen: 1648217219,
  message: test message
)
```

