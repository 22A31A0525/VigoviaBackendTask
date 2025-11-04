# Vigovia Itinerary Builder

A comprehensive REST API service for creating, managing, and generating professional travel itineraries. Built with Go, this application provides a complete backend solution for travel planning with user authentication, itinerary management, and PDF generation capabilities.

## 🚀 Features

- **User Authentication**: Secure JWT-based authentication system
- **Itinerary Management**: Full CRUD operations for travel itineraries
- **Comprehensive Planning**: Support for hotels, flights, activities, transfers, and payments
- **PDF Generation**: Professional itinerary documents with tables and formatting
- **RESTful API**: Clean, well-documented API endpoints
- **In-Memory Storage**: Fast development storage (easily replaceable with databases)
- **Logging**: Comprehensive request/response logging throughout the application

## 🏗️ Architecture

This application follows a clean architecture pattern with clear separation of concerns:

```
Vigovia-Itinerary/
├── main/                    # Application entry point
│   ├── main.go             # Server startup
|── output/                 # stores all the pdf files
├── internal/
│   ├── handlers/           # HTTP request handlers
│   │   ├── auth_handler.go     # Authentication endpoints
│   │   └── itinerary_handler.go # Itinerary CRUD and PDF generation
│   ├── services/           # Business logic layer
│   │   ├── auth_service.go     # User registration/login logic
│   │   └── itinerary_service.go # Itinerary management and PDF creation
│   ├── models/             # Data structures and types
│   │   ├── itinerary.go        # Itinerary, hotel, flight, etc. models
│   │   └── user.go             # User authentication models
│   ├── storage/            # Data persistence layer
│   │   ├── itinerary_data.go   # Itinerary storage operations
│   │   └── user_data.go        # User storage operations
│   ├── routers/            # Route definitions
│   │   └── router.go           # API route configuration
│   └── utils/              # Utility functions
│       └── jwt_utils.go        # JWT token verification and extraction
├── examples/               # Sample request/response payloads
├── arial-unicode-ms.ttf    # Unicode font for PDF generation
├── go.mod                  # Go module dependencies
├── go.sum                  # Dependency checksums
├── README.md               # Project documentation
```

### Layer Responsibilities

- **Handlers**: HTTP request/response handling, JSON serialization
- **Services**: Business logic, data validation, PDF generation
- **Models**: Data structures, input/output types
- **Storage**: Data persistence (currently in-memory)
- **Routers**: Route configuration and middleware
- **Utils**: Shared utilities like JWT handling

## 🛠️ Technologies Used

- **Go 1.25.3**: Core programming language
- **Gorilla Mux**: HTTP router and URL matcher
- **JWT**: JSON Web Tokens for authentication
- **gofpdf**: PDF generation library
- **bcrypt**: Password hashing
- **UUID**: Unique identifier generation
- **sync**: Concurrent data access management

## 📋 API Endpoints

### Authentication
```
POST /api/auth/register     # User registration
POST /api/auth/login        # User login (returns JWT token)
```

### Itineraries (Protected Routes)
```
POST   /api/itineraries                           # Create new itinerary
GET    /api/itineraries                           # Get all user itineraries
PUT    /api/itineraries/{id}                      # Update specific itinerary
DELETE /api/itineraries/{id}                      # Delete specific itinerary
POST   /api/itineraries/{id}/generate-pdf         # Generate PDF for itinerary
GET    /output-pdfs/{filename}                    # Access generated PDFs
```

All itinerary routes require JWT authentication via `Authorization: Bearer <token>` header.

## 🚀 Getting Started

### Prerequisites

- Go 1.25.3 or higher
- Git

### Installation


1. **Install dependencies**
   ```bash
   go mod tidy
   ```

2. **Run the application**
   ```bash
   go run main/main.go
   ```

The server will start on `http://localhost:8080`

### Testing the API

#### 1. User Registration
**Endpoint:** `POST /api/auth/register`

**Request:**
```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d @examples/register_request.json
```

**Response:**
```json
{
  "email": "john@example.com",
  "status": "Account Created"
}
```

#### 2. User Login
**Endpoint:** `POST /api/auth/login`

**Request:**
```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d @examples/login_request.json
```

**Response:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

#### 3. Create Itinerary
**Endpoint:** `POST /api/itineraries`

**Request:**
```bash
curl -X POST http://localhost:8080/api/itineraries \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d @examples/create_itinerary_request.json
```

**Response:** See `examples/create_itinerary_response.json`

#### 4. Get All Itineraries
**Endpoint:** `GET /api/itineraries`

**Request:**
```bash
curl -X GET http://localhost:8080/api/itineraries \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

**Response:** See `examples/get_itineraries_response.json`

#### 5. Update Itinerary
**Endpoint:** `PUT /api/itineraries/{id}`

**Request:**
```bash
curl -X PUT http://localhost:8080/api/itineraries/e2c1ddea-bf83-47e2-b3ca-c1e1a5e56072 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d @examples/update_itinerary_request.json
```

**Response:** See `examples/update_itinerary_response.json`

#### 6. Delete Itinerary
**Endpoint:** `DELETE /api/itineraries/{id}`

**Request:**
```bash
curl -X DELETE http://localhost:8080/api/itineraries/e2c1ddea-bf83-47e2-b3ca-c1e1a5e56072 \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

**Response:**
```json
{
  "message": "Itinerary deleted successfully"
}
```

#### 7. Generate PDF
**Endpoint:** `POST /api/itineraries/{id}/generate-pdf`

**Request:**
```bash
curl -X POST http://localhost:8080/api/itineraries/e2c1ddea-bf83-47e2-b3ca-c1e1a5e56072/generate-pdf \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

**Response:**
```json
{
  "message": "PDF generated successfully",
  "pdf_url": "http://localhost:8080/output-pdfs/itinerary_e2c1ddea-bf83-47e2-b3ca-c1e1a5e56072.pdf"
}
```

#### 8. Access Generated PDF
**Endpoint:** `GET /output-pdfs/{filename}`

**Request:**
```bash
curl -X GET http://localhost:8080/output-pdfs/itinerary_e2c1ddea-bf83-47e2-b3ca-c1e1a5e56072.pdf
```

**Response:** PDF file download


## 🔧 Development

### Project Structure Best Practices

This project demonstrates real-world Go application patterns:

1. **Package Organization**: Clear separation by responsibility
2. **Dependency Injection**: Services receive dependencies explicitly
3. **Error Handling**: Comprehensive error handling with logging
4. **Security**: JWT authentication, password hashing
5. **Concurrency Safety**: Mutex-protected shared data structures
6. **Clean Code**: Single responsibility principle, meaningful names

### Adding New Features

1. **New Models**: Add to `internal/models/`
2. **Business Logic**: Implement in `internal/services/`
3. **API Endpoints**: Add handlers in `internal/handlers/` and routes in `internal/routers/`
4. **Data Storage**: Extend `internal/storage/` layer

### Running Tests

To run the application and test the endpoints:

1. Start the server:
   ```bash
   go run main/main.go
   ```

2. Use the provided example JSON files in the `examples/` directory for testing with curl or Postman.

3. Generated PDFs can be accessed via the `/output-pdfs/` endpoint.

### Logging

The application includes comprehensive logging throughout all layers:
- Request/response logging in handlers
- Business logic logging in services
- Data access logging in storage

Logs are output to the console and include timestamps, log levels, and relevant context information.


