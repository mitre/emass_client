# EmassClient::PacRequestPostBodyItem

## Properties

| Name | Type | Description | Notes |
| ---- | ---- | ----------- | ----- |
| **workflow** | **String** | [Required] The PAC workflow |  |
| **name** | **String** | [Required] Package name. 100 Characters. |  |
| **comments** | **String** | [Required] Character Limit &#x3D; 4,000. |  |

## Example

```ruby
require 'emass_client'

instance = EmassClient::PacRequestPostBodyItem.new(
  workflow: Assess and Authorize,
  name: Package name text,
  comments: Comments text.
)
```

