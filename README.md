# Hyve Apps API

A simple API for managing applications with auto-incremented IDs, names, and unique domains.

## Features

- **Application Management**: Create, read, update, and delete applications
- **Auto-incremented IDs**: Each app gets a unique auto-incremented identifier
- **Unique Domains**: Each app has a unique domain associated with it
- **RESTful API**: Clean HTTP endpoints for all operations
- **Database**: MySQL with SQLC for type-safe database operations
- **Migrations**: Database schema versioning with golang-migrate

## Getting Started

### Prerequisites

1. [Install Go](https://go.dev/doc/install) (version 1.24.2 or later)
2. [Install Task](https://taskfile.dev/installation)
3. [Install SQLC](https://docs.sqlc.dev/en/latest/overview/install.html)
4. [Install golang-migrate](https://github.com/golang-migrate/migrate/tree/master/cmd/migrate)
5. [Install Docker](https://docs.docker.com/get-docker/) and Docker Compose

### Installation

1. Clone the repository
2. Install dependencies: `task install`
3. Initialize the project: `task init`

### Development

```bash
# Start development services (MySQL)
task dev-services

# Run the application in development mode
task dev

# Or run just the application
task run

# Build the application
task build

# Run tests
task test

# Run tests with coverage
task test-coverage
```

### Database

```bash
# Generate code from SQL
task db-gen

# Create a new migration
task db-migration-create NAME=migration_name

# Run migrations
task db-migration

# Verify SQL queries
task db-vet
```

### Code Quality

```bash
# Format code
task format

# Lint code
task lint
```

## API Endpoints

### Applications

- `GET /api/v1/apps` - List all applications
- `GET /api/v1/apps/{id}` - Get application by ID
- `POST /api/v1/apps` - Create a new application
- `PUT /api/v1/apps/{id}` - Update an application
- `DELETE /api/v1/apps/{id}` - Delete an application

### Application Model

```json
{
  "id": 1,
  "name": "My App",
  "domain": "myapp.example.com",
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

## Configuration

The application uses environment variables and configuration files. See `cmd/config.default.yml` for default values.

## Docker

```bash
# Build and start services
docker compose up --build

# Build the application image
task docker-build

# Start the application
task docker-start
```

## Project Structure

```
.
├── app/
│   ├── adapters/          # External service adapters
│   ├── config/            # Configuration management
│   ├── drivers/           # Database and external service drivers
│   ├── service/           # Business logic services
│   └── transports/        # HTTP/gRPC transport layers
├── cmd/
│   └── server/            # Application entry point
├── app/drivers/db/
│   ├── migrations/        # Database migrations
│   ├── queries/           # SQL queries
│   └── gen/               # Generated SQLC code
└── volume/                # Docker volumes
```

## Contributing

1. Follow Go coding standards
2. Write tests for new features
3. Use `task format` before committing
4. Use `task lint` to check code quality
