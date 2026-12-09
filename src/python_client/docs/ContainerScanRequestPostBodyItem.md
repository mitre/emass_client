# ContainerScanRequestPostBodyItem


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**container_id** | **str** | [Required] Unique identifier of the container | 
**container_name** | **str** | [Required] Friendly name of the container | 
**time** | **int** | [Required] Datetime of scan/result. Unix date format | 
**pod_name** | **str** | [Optional] Name of pod (e.g. Kubernetes pod) | [optional] 
**pod_ip** | **str** | [Optional] IP address of pod | [optional] 
**namespace** | **str** | [Optional] Namespace of container in container orchestration (e.g. Kubernetes namespace) | [optional] 
**tags** | [**CloudResourcesRequestPostBodyItemTags**](CloudResourcesRequestPostBodyItemTags.md) |  | [optional] 
**benchmarks** | [**List[ContainerScanRequestPostBodyItemBenchmarksInner]**](ContainerScanRequestPostBodyItemBenchmarksInner.md) |  | [optional] 

## Example

```python
from emass_client.models.container_scan_request_post_body_item import ContainerScanRequestPostBodyItem

# TODO update the JSON string below
json = "{}"
# create an instance of ContainerScanRequestPostBodyItem from a JSON string
container_scan_request_post_body_item_instance = ContainerScanRequestPostBodyItem.from_json(json)
# print the JSON string representation of the object
print(ContainerScanRequestPostBodyItem.to_json())

# convert the object into a dict
container_scan_request_post_body_item_dict = container_scan_request_post_body_item_instance.to_dict()
# create an instance of ContainerScanRequestPostBodyItem from a dict
container_scan_request_post_body_item_from_dict = ContainerScanRequestPostBodyItem.from_dict(container_scan_request_post_body_item_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


