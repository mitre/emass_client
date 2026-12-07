# EmassClient::CacRequestPostBodyItem

## Properties

| Name | Type | Description | Notes |
| ---- | ---- | ----------- | ----- |
| **control_acronym** | **String** | [Required] System acronym name. |  |
| **comments** | **String** | [Conditional] Control Approval Chain comments - 2000 Characters. | [optional] |

## Example

```ruby
require 'emass_client'

instance = EmassClient::CacRequestPostBodyItem.new(
  control_acronym: AC-3,
  comments: Control Approval Chain comments text.
)
```

