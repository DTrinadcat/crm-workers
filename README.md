# API for human resources management

This project is an API that allows you to hire, view, update, or dismiss employees (in short, it’s a complete CRUD system).

This project was created for skill-building purposes, though you are free to use it for your own objectives as well.

## Technologies
- GO
- Docker
- PostgreSQL

## Installation

1. Clone the repository:
```bash
git clone https://github.com/DTrinadcat/crm-workers.git
cd crm-workers
```
2. Create a `.env.local` file from the example (`.env.example`) with your data

3. Download GO dependencies:
```bash
go mod download
```

## Running the project
1. Run Docker:
```bash
docker compose up -d
```
2. Run the application
```bash
go run ./cmd
```
## Additional Information
### How can I test the project?
You can use `go test ./store` for testing store and `go test ./handler` for testing - who would have thought - a handler.
### How can I test the API?
You can use Postman for this.

https://github.com/user-attachments/assets/938435e6-c61e-460b-a708-e8198fdd8f56

### Where might this project be useful to me?
I don't know - perhaps you might want creating a connection with your frontend? 乁(ツ)ㄏ
