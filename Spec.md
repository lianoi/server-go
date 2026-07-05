# Specification

***Rule of Thumb: Please ask me for permission in case of any write operation in this project even if I ask you to do so!***

## Router

- This project is a golang project, a go module should be initiated, whose root path should be the remote repository `https://github.com/lianoi/server-go.git`
- There should be a server written in golang which have the following endpoints:
| endpoint | method | handler | business logic |
| --- | --- | --- | --- |
| /healthz | GET | healthCheckHandlerFunc | based on [Health Handler](#healthhandler) |
| /items | GET | getItemsHandlerFunc | refer to [GetItems Handler](#getitemshandler) |
| /item | POST | createItemHandlerFunc | refer to [CreateItem Handler](#createitemhandler) |

- There should be a separate router module to define those route and the corresponding handler function.

## Data Structure

### DataStructure-GetItemResponse

```Go
type GetItemResponse struct {
    Success bool `json:"success"`
    Items []Item `json:"items"`
}
```

The `Item` field definition refers to [Item](#datastructure-item)

### DataStructure-Item

```Go
type Item struct {
    ItemID string `json:"itemId"`
    Name string `json:"name"`
    Price float64 `json:"price"`
    Available bool `json:"available"`
    Description string `json:"description,omitempty"`
}
```

### DataStructure-CreateItemRequest

```Go
type CreateItemRequest struct {
    Name *string `json:"name"`
    Price *float64 `json:"price"`
    Available *bool `json:"available"`
    Description string `json:"description,omitempty"`
}
```

The required fields `Name`, `Price` and `Available` are pointers so that an absent
key in the request body (`nil`) can be distinguished from a zero value such as
`0`, `false` or `""`. The optional `Description` field remains a plain string.

### DataStructure-CreateItemResponse

```Go
type CreateItemResponse struct {
    Success bool `json:"success"`
    ItemId string `json:"itemId"`
}
```

### DataStructure-HealthCheckResponse

```Go
type HealthCheckResponse struct {
    Status string `json:"status,omitempty"`
}
```

## Handlers

### HealthHandler

- There should be a data structure for the response [HealthCheckResponse](#datastructure-healthcheckresponse)
- If this endpoint is called, it should return the status `OK` with a http status code `200`.

### GetItemsHandler

#### Response

There should be a data structure for the response: [GetItemResponse](#datastructure-getitemresponse).
The both fields of the response should be present in each successful call, there is no optional field.

#### Business logic

- When this endpoint is called, all items should be retrieved and returned as response field `Items` in [GetItemResponse](#datastructure-getitemresponse).
- Items are stored in a file whose location is given by the environment variable `STORAGE_FILE_NAME`.
- If the file is empty or not created, the business logic shouldn't panic, but returns an empty `Items` field in [GetItemResponse](#datastructure-getitemresponse).
- All errors of the retrieving progress should be logged.
- All errors should not cause panic.
- In case of error, the server should return the [GetItemResponse](#datastructure-getitemresponse) with `Success` field equal to `false`.

### CreateItemHandler

#### CreateItemHandler DataStorage

- In this stage, we are going to store the data into local csv file.
- The file name should be configurable by environment variable `STORAGE_FILE_NAME`. By default, it should be located in the folder `project_root/file_store/item_objects.csv`.
- The content of each line in the file corresponds to the data structure [Item](#datastructure-item).
- The field description is optional field.

#### CreateItemHandler Request

- The request body should follow the data structure [CreateItemRequest](#datastructure-createitemrequest).
- The field `Description` is optional.
- The `Price` must be non-negative value.
- The `Name` must not be empty string.

#### CreateItemHandler Response

- The response body should follow the data structure [CreateItemResponse](#datastructure-createitemresponse).

#### Business Logic

- When this endpoint is called, the server should validate the request body to make sure that all non-optional fields are present in the request body.
- If the validation is successful, the server should create an unique `uuid`.
- The server should create an [item](#datastructure-item) with the created `uuid` and the given [request body](#datastructure-createitemrequest).
- The created item should be stored into the corresponding csv file, refer to [CreateItemHandler DataStorage](#createitemhandler-datastorage).