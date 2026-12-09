# CloudResourcesRequestPostBodyItemTags

[Optional] Informational tags associated to results for other metadata

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**test** | **str** |  | [optional] 

## Example

```python
from emass_client.models.cloud_resources_request_post_body_item_tags import CloudResourcesRequestPostBodyItemTags

# TODO update the JSON string below
json = "{}"
# create an instance of CloudResourcesRequestPostBodyItemTags from a JSON string
cloud_resources_request_post_body_item_tags_instance = CloudResourcesRequestPostBodyItemTags.from_json(json)
# print the JSON string representation of the object
print(CloudResourcesRequestPostBodyItemTags.to_json())

# convert the object into a dict
cloud_resources_request_post_body_item_tags_dict = cloud_resources_request_post_body_item_tags_instance.to_dict()
# create an instance of CloudResourcesRequestPostBodyItemTags from a dict
cloud_resources_request_post_body_item_tags_from_dict = CloudResourcesRequestPostBodyItemTags.from_dict(cloud_resources_request_post_body_item_tags_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


