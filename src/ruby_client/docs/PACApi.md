# EmassClient::PACApi

All URIs are relative to *http://localhost:4010*

| Method | HTTP request | Description |
| ------ | ------------ | ----------- |
| [**add_system_pac**](PACApi.md#add_system_pac) | **POST** /api/systems/{systemId}/approval/pac | Initiate system workflow for review |
| [**get_system_pac**](PACApi.md#get_system_pac) | **GET** /api/systems/{systemId}/approval/pac | Get status of active workflows in a system |


## add_system_pac

> <PacResponsePost> add_system_pac(system_id, pac_request_post_body_item)

Initiate system workflow for review

Adds a Package Approval Chain (PAC) for given `systemId` path parameter  **Request Body Required Fields** - `workflow` - `name` - `comments`

### Examples

```ruby
require 'time'
require 'emass_client'
# setup authorization
EmassClient.configure do |config|
  # Configure API key authorization: apiKey
  config.api_key['api-key'] = 'YOUR API KEY'
  # Uncomment the following line to set a prefix for the API key, e.g. 'Bearer' (defaults to nil)
  # config.api_key_prefix['api-key'] = 'Bearer'

  # Configure API key authorization: mockType
  config.api_key['Prefer'] = 'YOUR API KEY'
  # Uncomment the following line to set a prefix for the API key, e.g. 'Bearer' (defaults to nil)
  # config.api_key_prefix['Prefer'] = 'Bearer'

  # Configure API key authorization: userId
  config.api_key['user-uid'] = 'YOUR API KEY'
  # Uncomment the following line to set a prefix for the API key, e.g. 'Bearer' (defaults to nil)
  # config.api_key_prefix['user-uid'] = 'Bearer'
end

api_instance = EmassClient::PACApi.new
system_id = 35 # Integer | **System Id**: The unique system record identifier.
pac_request_post_body_item = [EmassClient::PacRequestPostBodyItem.new({workflow: 'Assess and Authorize', name: 'Package name text', comments: 'Comments text.'})] # Array<PacRequestPostBodyItem> | Example request body for adding system package to PAC for review

begin
  # Initiate system workflow for review
  result = api_instance.add_system_pac(system_id, pac_request_post_body_item)
  p result
rescue EmassClient::ApiError => e
  puts "Error when calling PACApi->add_system_pac: #{e}"
end
```

#### Using the add_system_pac_with_http_info variant

This returns an Array which contains the response data, status code and headers.

> <Array(<PacResponsePost>, Integer, Hash)> add_system_pac_with_http_info(system_id, pac_request_post_body_item)

```ruby
begin
  # Initiate system workflow for review
  data, status_code, headers = api_instance.add_system_pac_with_http_info(system_id, pac_request_post_body_item)
  p status_code # => 2xx
  p headers # => { ... }
  p data # => <PacResponsePost>
rescue EmassClient::ApiError => e
  puts "Error when calling PACApi->add_system_pac_with_http_info: #{e}"
end
```

### Parameters

| Name | Type | Description | Notes |
| ---- | ---- | ----------- | ----- |
| **system_id** | **Integer** | **System Id**: The unique system record identifier. |  |
| **pac_request_post_body_item** | [**Array&lt;PacRequestPostBodyItem&gt;**](PacRequestPostBodyItem.md) | Example request body for adding system package to PAC for review |  |

### Return type

[**PacResponsePost**](PacResponsePost.md)

### Authorization

[apiKey](../README.md#apiKey), [mockType](../README.md#mockType), [userId](../README.md#userId)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## get_system_pac

> <PacResponseGet> get_system_pac(system_id)

Get status of active workflows in a system

Returns the location of a system's package in the Package Approval Chain (PAC) for matching `systemId` path parameter  **NOTES:** - If the indicated system has any active workflows, the response will include information   such as the workflow type and the current stage of each workflow. - If there are no active workflows, then a null data member will be returned.

### Examples

```ruby
require 'time'
require 'emass_client'
# setup authorization
EmassClient.configure do |config|
  # Configure API key authorization: apiKey
  config.api_key['api-key'] = 'YOUR API KEY'
  # Uncomment the following line to set a prefix for the API key, e.g. 'Bearer' (defaults to nil)
  # config.api_key_prefix['api-key'] = 'Bearer'

  # Configure API key authorization: mockType
  config.api_key['Prefer'] = 'YOUR API KEY'
  # Uncomment the following line to set a prefix for the API key, e.g. 'Bearer' (defaults to nil)
  # config.api_key_prefix['Prefer'] = 'Bearer'

  # Configure API key authorization: userId
  config.api_key['user-uid'] = 'YOUR API KEY'
  # Uncomment the following line to set a prefix for the API key, e.g. 'Bearer' (defaults to nil)
  # config.api_key_prefix['user-uid'] = 'Bearer'
end

api_instance = EmassClient::PACApi.new
system_id = 35 # Integer | **System Id**: The unique system record identifier.

begin
  # Get status of active workflows in a system
  result = api_instance.get_system_pac(system_id)
  p result
rescue EmassClient::ApiError => e
  puts "Error when calling PACApi->get_system_pac: #{e}"
end
```

#### Using the get_system_pac_with_http_info variant

This returns an Array which contains the response data, status code and headers.

> <Array(<PacResponseGet>, Integer, Hash)> get_system_pac_with_http_info(system_id)

```ruby
begin
  # Get status of active workflows in a system
  data, status_code, headers = api_instance.get_system_pac_with_http_info(system_id)
  p status_code # => 2xx
  p headers # => { ... }
  p data # => <PacResponseGet>
rescue EmassClient::ApiError => e
  puts "Error when calling PACApi->get_system_pac_with_http_info: #{e}"
end
```

### Parameters

| Name | Type | Description | Notes |
| ---- | ---- | ----------- | ----- |
| **system_id** | **Integer** | **System Id**: The unique system record identifier. |  |

### Return type

[**PacResponseGet**](PacResponseGet.md)

### Authorization

[apiKey](../README.md#apiKey), [mockType](../README.md#mockType), [userId](../README.md#userId)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

