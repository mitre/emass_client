# EmassClient::MilestonesRequestPutBodyItem

## Properties

| Name | Type | Description | Notes |
| ---- | ---- | ----------- | ----- |
| **milestone_id** | **Integer** | [Required] Unique milestone identifier. |  |
| **description** | **String** | [Required] Provide a description of the milestone. |  |
| **scheduled_completion_date** | **Integer** | [Required] Unix date format. |  |

## Example

```ruby
require 'emass_client'

instance = EmassClient::MilestonesRequestPutBodyItem.new(
  milestone_id: 19,
  description: Description text,
  scheduled_completion_date: 1599644800
)
```

