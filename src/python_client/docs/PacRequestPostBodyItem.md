# PacRequestPostBodyItem


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**workflow** | **str** | [Required] The PAC workflow | 
**name** | **str** | [Required] Package name. 100 Characters. | 
**comments** | **str** | [Required] Character Limit &#x3D; 4,000. | 

## Example

```python
from emass_client.models.pac_request_post_body_item import PacRequestPostBodyItem

# TODO update the JSON string below
json = "{}"
# create an instance of PacRequestPostBodyItem from a JSON string
pac_request_post_body_item_instance = PacRequestPostBodyItem.from_json(json)
# print the JSON string representation of the object
print(PacRequestPostBodyItem.to_json())

# convert the object into a dict
pac_request_post_body_item_dict = pac_request_post_body_item_instance.to_dict()
# create an instance of PacRequestPostBodyItem from a dict
pac_request_post_body_item_from_dict = PacRequestPostBodyItem.from_dict(pac_request_post_body_item_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


