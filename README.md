# User Management API

A RESTful API for user management with MongoDB backend. This service provides endpoints for creating, retrieving,
updating, and deleting user profiles with JWT-based authentication and role-based access control.

## Features

- User registration and profile management
- JWT authentication for secure API access
- Role-based access control (user, moderator, admin roles)
- Password hashing for secure storage
- CRUD operations with REST API
- User reputation voting system with upvotes and downvotes
- MongoDB as the database backend
- Redis for caching user ratings and optimizing performance
- Pagination for user listings
- Comprehensive test coverage
- Docker and docker-compose setup
- Interactive Swagger UI documentation
- gRPC service for high-performance communication

## Prerequisites

- Go 1.24 or later
- MongoDB 7.0 or later (or Docker for containerized setup)
- Redis 7.0 or later (or Docker for containerized setup)
- Docker and docker-compose (for containerized setup)
- Make (optional, for simplified commands)

## System Architecture

The application implements a multi-tier architecture:

- REST API layer with JWT authentication
- Service layer with business logic
- Repository layer for data persistence
- Cache layer using Redis for performance optimization
- MongoDB for primary data storage

### Caching Strategy

The application uses Redis to cache frequently accessed data:

- User ratings are cached with a TTL of 1 minute
- Cache is automatically invalidated when user data changes
- Cache-aside pattern with read-through caching
- Graceful fallback to database on cache misses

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
make setup-env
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

| Method | Endpoint                 | Description              | Auth Required |
|--------|--------------------------|--------------------------|---------------|
| POST   | /api/auth/login          | Log in and get JWT token | No            |
| GET    | /api/users               | List users (paginated)   | No            |
| POST   | /api/users               | Create a new user        | No            |
| GET    | /api/users/{id}          | Get user by ID           | No            |
| PUT    | /api/users/{id}          | Update user              | JWT           |
| DELETE | /api/users/{id}          | Delete user              | JWT           |
| PUT    | /api/users/{id}/password | Change password          | JWT           |
| PUT    | /api/users/{id}/role     | Update user role         | JWT (Admin)   |
| POST   | /api/users/{id}/vote     | Vote for a user          | JWT           |
| DELETE | /api/users/{id}/vote     | Withdraw a vote          | JWT           |
| GET    | /api/users/{id}/rating   | Get user's rating        | No            |

## Authentication

The API uses JWT (JSON Web Token) authentication. To access protected endpoints:

1. Obtain a JWT token by sending a POST request to `/api/auth/login` with valid credentials
2. Include the token in the Authorization header of subsequent requests:
   ```
   Authorization: Bearer <your_token>
   ```

## User Roles

The system supports three user roles with different permission levels:

- **User**: Basic access to own resources
- **Moderator**: Elevated permissions for user management
- **Admin**: Full system access, including role management

## Voting System

The API includes a reputation-based voting system with the following features:

### Key Features

- **Bidirectional Voting**: Users can upvote (+1) or downvote (-1) other users
- **Anti-abuse Mechanisms**:
   - Rate limiting: users can only vote once per minute for the same target
   - Self-voting prevention: users cannot vote for themselves
- **Vote Management**: Users can withdraw their votes
- **Real-time Rating**: User reputation scores are calculated in real-time

### Vote Endpoints

#### Vote for a User

```
POST /api/users/{id}/vote
```

Request body:  1 for upvote, -1 for downvote

```json
{
   "vote": 1
}
```

Authentication required. Returns 200 OK on success.

#### Withdraw a Vote

```
DELETE /api/users/{id}/vote
```

Authentication required. Returns 200 OK on success.

#### Get User Rating

```
GET /api/users/{id}/rating
```

Returns the current rating (sum of all votes) for the specified user.

## gRPC Service

In addition to the REST API, this application exposes a gRPC service for user management operations. This enables
high-performance, language-agnostic communication for microservices or clients that prefer gRPC over REST.

### Features

- Bidirectional streaming API
- Protocol Buffers for efficient serialization
- Language-agnostic client generation
- Reuses existing business logic via adapter pattern
- Secure communication with TLS support

### Available gRPC Methods

| Method         | Description                | Input                 | Output                 |
|----------------|----------------------------|-----------------------|------------------------|
| CreateUser     | Create a new user          | CreateUserRequest     | CreateUserResponse     |
| GetUserByID    | Retrieve user by ID        | GetUserByIDRequest    | GetUserByIDResponse    |
| GetUserByEmail | Retrieve user by email     | GetUserByEmailRequest | GetUserByEmailResponse |
| GetUsers       | List users with pagination | GetUsersRequest       | GetUsersResponse       |
| UpdateUser     | Update user information    | UpdateUserRequest     | UpdateUserResponse     |

### Using the gRPC Service

1. **Connection Details**:
    - gRPC server runs on port 9080 by default
    - Configurable via the `GRPC_PORT` environment variable

2. **Client Generation**:
    - Protocol definitions are available in the `github.com/Kiraberos/grpc/user-grpc-lib` package
    - Generate clients in your preferred language using the protocol definitions

3. **Configuration**:
    - You can configure it using Postman or any gRPC client library
    - The gRPC server can be run with or without TLS

4. **Example Client (Go)**:

```go
import (
"context"
"log"

pb "github.com/Kiraberos/grpc/user-grpc-lib/proto/user/v1"
"google.golang.org/grpc"
)

func main() {
conn, err := grpc.Dial("localhost:9080", grpc.WithInsecure())
if err != nil {
log.Fatalf("Failed to connect: %v", err)
}
defer conn.Close()

client := pb.NewUserServiceClient(conn)

// Example: Get user by ID
resp, err := client.GetUserByID(context.Background(), &pb.GetUserByIDRequest{Id: "user_id_here"})
if err != nil {
log.Fatalf("Could not get user: %v", err)
}

log.Printf("User: %s %s", resp.User.FirstName, resp.User.LastName)
}

```

### Protocol Buffers

The service uses Protocol Buffers for message serialization. The message definitions are maintained in the
`github.com/Kiraberos/grpc/user-grpc-lib` package, which contains:

- Protocol definitions (`.proto` files)
- Generated client and server code
- Helper utilities for gRPC communication

### Environment Variables

| Variable      | Description                  | Default |
|---------------|------------------------------|---------|
| GRPC_PORT     | gRPC server port             | 9080    |
| GRPC_TLS_CERT | Path to TLS certificate file | ""      |
| GRPC_TLS_KEY  | Path to TLS key file         | ""      |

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
| JWT_SECRET             | Secret key for JWT signing               | your-secret-key                     |
| JWT_TTL                | JWT token time-to-live duration          | 24h                                 |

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
