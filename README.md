# Server Golang

This is a repository built by spec-driven vibe coding.
We are using [spec file](./Spec.md) to write requirement and feed it to AI for implementation. 
The goal is to try to not write any single line of code manually, but using AI to generate them. 
If there is any business failure, the first thing to do is to review and correct the spec file. Therefore the spec file is our architecture/design documentation and can be used for implementation tracing purpose.

## Run

```bash
go run .
```

The server listens on `:8080` by default. Override with the `PORT` environment variable.

## Endpoints

| Endpoint | Method | Description |
| --- | --- | --- |
| `/healthz` | GET | Health check, returns `{"status":"OK"}` |
| `/items` | GET | List all items from CSV storage |
| `/item` | POST | Create a new item |

## Configuration

| Variable | Default | Description |
| --- | --- | --- |
| `STORAGE_FILE_NAME` | `file_store/item_objects.csv` | Path to the CSV file for item storage |
| `PORT` | `8080` | HTTP server port |
