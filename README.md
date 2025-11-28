# License Management System - Backend

Go/Gin RESTful API backend for the License Management System.

## Features

- **Authentication**: JWT-based authentication for admin and customers
- **SDK Authentication**: API key-based authentication for SDK clients
- **Customer Management**: CRUD operations for customer management
- **Subscription Pack Management**: Manage subscription plans
- **Subscription Lifecycle**: Request, approve, activate, and deactivate subscriptions
- **Dashboard**: Admin dashboard with statistics

## Project Structure

```
backend/
├── main.go                 # Application entry point
├── go.mod                  # Go module file
├── internal/
│   ├── config/            # Configuration management
│   ├── database/          # Database initialization and migrations
│   ├── models/            # Data models and repositories
│   ├── handlers/          # HTTP request handlers
│   ├── middleware/        # Authentication and authorization middleware
│   ├── router/            # Route setup
│   └── auth/              # Authentication utilities
└── README.md
```

## Setup

1. **Install Go** (version 1.21 or higher)

2. **Install dependencies**:
   ```bash
   cd backend
   go mod download
   ```

3. **Configure environment variables** (optional):
   ```bash
   export SERVER_ADDRESS=:8080
   export DATABASE_PATH=./license_management.db
   export JWT_SECRET=your-secret-key-change-in-production
   ```

4. **Run the server**:
   ```bash
   go run main.go
   ```

The server will start on `http://localhost:8080`

## API Endpoints

### Authentication
- `POST /api/admin/login` - Admin login
- `POST /api/customer/login` - Customer login
- `POST /api/customer/signup` - Customer registration
- `POST /sdk/auth/login` - SDK authentication (returns API key)

### Admin Endpoints (JWT Required)
- `GET /api/v1/admin/dashboard` - Dashboard statistics
- `GET /api/v1/admin/customers` - List customers
- `POST /api/v1/admin/customers` - Create customer
- `GET /api/v1/admin/customers/{id}` - Get customer
- `PUT /api/v1/admin/customers/{id}` - Update customer
- `DELETE /api/v1/admin/customers/{id}` - Delete customer
- `GET /api/v1/admin/subscription-packs` - List subscription packs
- `POST /api/v1/admin/subscription-packs` - Create subscription pack
- `PUT /api/v1/admin/subscription-packs/{id}` - Update subscription pack
- `DELETE /api/v1/admin/subscription-packs/{id}` - Delete subscription pack
- `GET /api/v1/admin/subscriptions` - List all subscriptions
- `POST /api/v1/admin/subscriptions/{id}/approve` - Approve subscription
- `POST /api/v1/admin/customers/{id}/assign-subscription` - Assign subscription
- `DELETE /api/v1/admin/customers/{id}/subscription/{sub_id}` - Unassign subscription

### Customer Endpoints (JWT Required)
- `GET /api/v1/customer/subscription` - Get current subscription
- `POST /api/v1/customer/subscription` - Request subscription
- `DELETE /api/v1/customer/subscription` - Deactivate subscription
- `GET /api/v1/customer/subscription-history` - Get subscription history

### SDK Endpoints (API Key Required)
- `GET /sdk/v1/subscription` - Get current subscription
- `POST /sdk/v1/subscription` - Request subscription
- `DELETE /sdk/v1/subscription` - Deactivate subscription
- `GET /sdk/v1/subscription-history` - Get subscription history

## Database

The application uses SQLite by default. The database file is created automatically on first run.

### Schema

- **users**: User authentication (admin/customer)
- **customers**: Customer profile information
- **subscription_packs**: Available subscription plans
- **subscriptions**: Subscription assignments and lifecycle

## Configuration

Default configuration:
- Server Address: `:8080`
- Database Path: `./license_management.db`
- JWT Secret: `your-secret-key-change-in-production` (change in production!)
- JWT Expiration: 24 hours

## Development

### Running Tests
```bash
go test ./...
```

### Building
```bash
go build -o license-management-server
```

### Running with Docker
See `Dockerfile` for containerized deployment.

## Security Notes

- Change `JWT_SECRET` in production
- Use HTTPS in production
- Implement rate limiting
- Add input validation and sanitization
- Use environment variables for sensitive configuration
