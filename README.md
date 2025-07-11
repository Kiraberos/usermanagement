# User Management API

A RESTful API for user management with MongoDB backend. This service provides endpoints for creating, retrieving,
updating, and deleting user profiles.

## Features

- User registration and profile management
- Password hashing for secure storage
- CRUD operations with REST API
- Basic Auth protection for sensitive operations
- MongoDB as the database backend
- Pagination for user listings
- Comprehensive test coverage
- Docker and docker-compose setup
- Interactive Swagger UI documentation

## Prerequisites

- Go 1.24 or later
- MongoDB 7.0 or later (or Docker for containerized setup)
- Docker and docker-compose (for containerized setup)
- Make (optional, for simplified commands)

## Getting Started

Clone this repository and navigate to the project directory:

```bash
git clone https://github.com/yourusername/user-management-api.git
cd user-management-api
```

### Using Docker (Recommended)

The easiest way to run the application is using Docker:

```bash
make docker-build  # Build the Docker image
make docker-run    # Start the application and MongoDB containers
```

### Manual Setup

1. Copy `.env.example` to `.env` and adjust values as needed:

```bash
cp .env.example .env
```

2. Build and run the application:

```bash
make build
make run
```

## API Documentation

API documentation is available through Swagger UI at `/swagger/index.html` when the application is running.

For example, if running locally on port 8080:

```
http://localhost:8080/swagger/index.html
```

This interactive documentation allows you to:

- Browse all API endpoints
- See required parameters and response formats
- Test API calls directly from your browser
- Understand authentication requirements

## API Endpoints

| Method | Endpoint                 | Description            | Auth       |
|--------|--------------------------|------------------------|------------|
| GET    | /api/users               | List users (paginated) | No         |
| POST   | /api/users               | Create a new user      | No         |
| GET    | /api/users/{id}          | Get user by ID         | No         |
| PUT    | /api/users/{id}          | Update user            | Basic Auth |
| DELETE | /api/users/{id}          | Delete user            | Basic Auth |
| PUT    | /api/users/{id}/password | Change password        | Basic Auth |

## Authentication

Protected endpoints use Basic Authentication. Use your email and password to authenticate.

## Environment Variables

| Variable               | Description                              | Default                             |
|------------------------|------------------------------------------|-------------------------------------|
| SERVER_PORT            | Server port                              | 8080                                |
| SERVER_READ_TIMEOUT    | HTTP read timeout                        | 10s                                 |
| SERVER_WRITE_TIMEOUT   | HTTP write timeout                       | 10s                                 |
| MONGO_URI              | MongoDB connection URI                   | mongodb://root:root@localhost:27017 |
| MONGO_DB_NAME          | MongoDB database name                    | user_management                     |
| MONGO_COLLECTION_USERS | MongoDB users collection                 | users                               |
| LOG_LEVEL              | Logging level (debug, info, warn, error) | info                                |

## Available Make Commands

- `make build` - Build the application
- `make run` - Run the application locally
- `make test` - Run tests
- `make test-coverage` - Run tests with coverage report
- `make lint` - Run linter (if golangci-lint is installed)
- `make docker-build` - Build Docker image
- `make docker-run` - Run with Docker Compose
- `make docker-down` - Stop Docker Compose services
- `make setup-env` - Copy .env.example to .env
- `make clean` - Clean build artifacts

## Testing

To run the tests:

```bash
make test
```

To generate a test coverage report:

```bash
make test-coverage
```

## License

This project is licensed under the MIT License - see the LICENSE file for details.
