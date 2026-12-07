# CacRequestPostBodyItem


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**control_acronym** | **str** | [Required] System acronym name. | 
**comments** | **str** | [Conditional] Control Approval Chain comments - 2000 Characters. | [optional] 

## Example

```python
from emass_client.models.cac_request_post_body_item import CacRequestPostBodyItem

# TODO update the JSON string below
json = "{}"
# create an instance of CacRequestPostBodyItem from a JSON string
cac_request_post_body_item_instance = CacRequestPostBodyItem.from_json(json)
# print the JSON string representation of the object
print(CacRequestPostBodyItem.to_json())

# convert the object into a dict
cac_request_post_body_item_dict = cac_request_post_body_item_instance.to_dict()
# create an instance of CacRequestPostBodyItem from a dict
cac_request_post_body_item_from_dict = CacRequestPostBodyItem.from_dict(cac_request_post_body_item_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


