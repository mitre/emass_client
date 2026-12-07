# ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**rule_id** | **str** | [Required] Identifier for the compliance result, vulnerability, etc. the result is for | 
**status** | **str** | [Required] Benchmark result status | 
**last_seen** | **int** | Date last seen, Unix date format | 
**message** | **str** | [Optional] Comments for the result | [optional] 

## Example

```python
from emass_client.models.container_scan_request_post_body_item_benchmarks_inner_results_inner import ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner

# TODO update the JSON string below
json = "{}"
# create an instance of ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner from a JSON string
container_scan_request_post_body_item_benchmarks_inner_results_inner_instance = ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner.from_json(json)
# print the JSON string representation of the object
print(ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner.to_json())

# convert the object into a dict
container_scan_request_post_body_item_benchmarks_inner_results_inner_dict = container_scan_request_post_body_item_benchmarks_inner_results_inner_instance.to_dict()
# create an instance of ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner from a dict
container_scan_request_post_body_item_benchmarks_inner_results_inner_from_dict = ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner.from_dict(container_scan_request_post_body_item_benchmarks_inner_results_inner_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


