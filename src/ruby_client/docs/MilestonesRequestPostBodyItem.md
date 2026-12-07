# EmassClient::MilestonesRequestPostBodyItem

## Properties

| Name | Type | Description | Notes |
| ---- | ---- | ----------- | ----- |
| **description** | **String** | [Required] Provide a description of the milestone. |  |
| **scheduled_completion_date** | **Integer** | [Required] Unix date format. |  |

## Example

```ruby
require 'emass_client'

instance = EmassClient::MilestonesRequestPostBodyItem.new(
  description: Description text,
  scheduled_completion_date: 1599644800
)
```

