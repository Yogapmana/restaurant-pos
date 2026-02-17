# Dapur Bunda Bahagia - Restaurant POS System

A comprehensive Point of Sale (POS) system for restaurant management, built with modern web technologies featuring real-time updates, inventory management, and financial reporting.

![Version](https://img.shields.io/badge/version-1.0.0-blue.svg)
![Vue.js](https://img.shields.io/badge/Vue.js-3.4-green.svg)
![Go](https://img.shields.io/badge/Go-1.21-blue.svg)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-14+-blue.svg)

## Features

### Core Functionality
- **Order Management**: Real-time order processing with cart functionality
- **Payment Processing**: Support for Cash and Card payments (Debit/Credit)
- **Inventory Management**: Automatic stock tracking with low-stock alerts
- **Menu Management**: CRUD operations for products and categories
- **Financial Reporting**: Sales reports with export to Excel/PDF
- **Multi-role Access**: Admin, Cashier, and Customer roles
- **Real-time Updates**: WebSocket integration for instant synchronization across devices

### Product Categories
- Makanan Utama (Main Course)
- Appetizer
- Minuman (Beverages)

## Tech Stack

### Frontend
| Technology | Purpose | Version |
|------------|---------|---------|
| Vue.js 3 | Frontend Framework | ^3.4.0 |
| Vue Router | Client-side Routing | ^4.2.0 |
| Pinia | State Management | ^2.1.0 |
| Axios | HTTP Client | ^1.6.0 |
| Tailwind CSS | Styling Framework | ^3.4.0 |
| Vite | Build Tool | ^5.0.0 |
| SheetJS (xlsx) | Excel Export | ^0.18.5 |

### Backend
| Technology | Purpose | Version |
|------------|---------|---------|
| Go | Programming Language | 1.21 |
| Gin | Web Framework | v1.9.1 |
| GORM | ORM | v1.25.5 |
| PostgreSQL | Database | 14+ |
| JWT | Authentication | v5.2.0 |
| Gorilla WebSocket | Real-time Communication | v1.5.1 |

### Infrastructure
- **Containerization**: Docker (planned)
- **Reverse Proxy**: Nginx (planned)
- **CI/CD**: GitHub Actions (planned)

## Architecture

### Backend Architecture (Clean/Layered)
```
backend/
├── cmd/           # Application entry point
├── config/        # Configuration management
├── domain/        # Entity models
├── dto/           # Data Transfer Objects
├── handler/       # HTTP handlers (Controllers)
├── service/       # Business logic layer
├── repository/    # Data access layer
├── middleware/    # Authentication & CORS
├── routes/        # Route definitions
├── websocket/     # WebSocket hub & clients
└── bin/           # Compiled binaries
```

### Communication Flow
```
Frontend (Vue.js) ←→ REST API (Gin) ←→ Service Layer ←→ Repository (GORM) ←→ PostgreSQL
         ↑                            ↓
         └──────── WebSocket ←────────┘
```

## Prerequisites

Before running this project, ensure you have:
- **Go** 1.21 or higher
- **Node.js** 18 or higher
- **npm** or **yarn**
- **PostgreSQL** 14 or higher
- **Git**

## Installation

### 1. Clone Repository
```bash
git clone <repository-url>
cd restoran_pos
```

### 2. Database Setup

Create PostgreSQL database:
```bash
# Login to PostgreSQL
sudo -u postgres psql

# Create database
CREATE DATABASE restoran_pos;

# Create user (optional, or use existing)
CREATE USER pos_user WITH PASSWORD 'your_password';
GRANT ALL PRIVILEGES ON DATABASE restoran_pos TO pos_user;

# Exit
\q
```

### 3. Backend Configuration

Navigate to backend and configure environment:
```bash
cd backend
```

Update database configuration in `config/config.go`:
```go
// Update these values according to your PostgreSQL setup
host     = "localhost"
user     = "postgres"     // or your PostgreSQL user
password = "your_password" // your PostgreSQL password
dbname   = "restoran_pos"
port     = "5432"
```

Install dependencies:
```bash
go mod download
```

### 4. Frontend Configuration

Navigate to frontend and install dependencies:
```bash
cd ../frontend
npm install
```

## Running the Application

### Method 1: Development Mode (Recommended)

Open two terminal windows:

**Terminal 1 - Backend:**
```bash
cd backend
go run cmd/main.go
```
Server will start on `http://localhost:8080`

**Terminal 2 - Frontend:**
```bash
cd frontend
npm run dev
```
Frontend will start on `http://localhost:3000`

### Method 2: Using Binary (Production)

Build and run backend binary:
```bash
cd backend
go build -o bin/server cmd/main.go
./bin/server
```

### Accessing the Application

1. Open browser: `http://localhost:3000`
2. Login with default credentials:
   - **Admin**: `admin` / `admin123`
   - **Cashier**: `kasir` / `kasir123`

## API Documentation

### Base URL
```
http://localhost:8080/api/v1
```

### Authentication

**Login**
```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "username": "admin",
  "password": "admin123"
}
```

**Get Current User**
```http
GET /api/v1/auth/me
Authorization: Bearer <token>
```

### Categories

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/categories` | Get all categories | Yes |
| GET | `/categories/:id` | Get category by ID | Yes |
| POST | `/categories` | Create new category | Yes |
| PUT | `/categories/:id` | Update category | Yes |
| DELETE | `/categories/:id` | Delete category | Yes |

### Products

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/products` | Get all products | Yes |
| GET | `/products/:id` | Get product by ID | Yes |
| GET | `/products/low-stock` | Get low stock products | Yes |
| GET | `/products/category/:id` | Get products by category | Yes |
| POST | `/products` | Create new product | Yes |
| PUT | `/products/:id` | Update product | Yes |
| PATCH | `/products/:id/stock` | Update stock | Yes |
| POST | `/products/:id/restock` | Add stock | Yes |
| DELETE | `/products/:id` | Delete product | Yes |

### Orders

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/orders` | Get all orders | Yes |
| GET | `/orders/pending` | Get pending orders | Yes |
| GET | `/orders/:id` | Get order by ID | Yes |
| GET | `/orders/invoice/:invoiceId` | Get order by invoice | Yes |
| POST | `/orders` | Create new order | Yes/Public |
| POST | `/orders/:id/pay` | Process payment | Yes |
| PATCH | `/orders/:id/cancel` | Cancel order | Yes |

### Reports (Admin Only)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/reports/dashboard` | Get dashboard summary |
| GET | `/reports/sales` | Get sales report |
| GET | `/reports/products` | Get product report |
| GET | `/reports/stock` | Get stock report |

### WebSocket

**Endpoint:** `ws://localhost:8080/ws`

Connect to WebSocket for real-time updates:
```javascript
const ws = new WebSocket('ws://localhost:8080/ws');

ws.onopen = () => {
  console.log('Connected to WebSocket');
};

ws.onmessage = (event) => {
  const message = JSON.parse(event.data);
  console.log('Received:', message);
};
```

## Testing WebSocket

### 1. Backend Health Check
```bash
curl http://localhost:8080/health
```

### 2. Browser Console Test
Open browser DevTools (F12) → Console and run:
```javascript
const ws = new WebSocket('ws://localhost:8080/ws');
ws.onopen = () => console.log('✓ Connected');
ws.onmessage = (e) => console.log('✓ Message:', e.data);
ws.onerror = (e) => console.error('✗ Error:', e);
ws.onclose = () => console.log('✗ Closed');
```

### 3. Real-time Feature Test
1. Open app in **2 browser windows**
2. Login to both
3. Create an order in Window 1
4. Verify Window 2 receives notification

## Project Structure

```
restoran_pos/
├── backend/
│   ├── cmd/
│   │   └── main.go              # Application entry point
│   ├── config/
│   │   └── config.go            # Database & app config
│   ├── domain/
│   │   ├── category.go          # Category entity
│   │   ├── order.go             # Order entity
│   │   ├── order_item.go        # OrderItem entity
│   │   ├── product.go           # Product entity
│   │   └── user.go              # User entity
│   ├── dto/                     # Data Transfer Objects
│   ├── handler/
│   │   ├── auth_handler.go      # Auth HTTP handlers
│   │   ├── category_handler.go  # Category handlers
│   │   ├── order_handler.go     # Order handlers
│   │   ├── product_handler.go   # Product handlers
│   │   ├── report_handler.go    # Report handlers
│   │   └── websocket_handler.go # WebSocket handlers
│   ├── middleware/
│   │   ├── auth.go              # JWT middleware
│   │   └── middleware.go        # CORS & logging
│   ├── repository/
│   │   ├── category_repository.go
│   │   ├── order_repository.go
│   │   ├── order_item_repository.go
│   │   ├── product_repository.go
│   │   └── user_repository.go
│   ├── routes/
│   │   └── routes.go            # Route definitions
│   ├── service/
│   │   ├── auth_service.go      # Auth business logic
│   │   ├── category_service.go
│   │   ├── order_service.go
│   │   ├── product_service.go
│   │   └── report_service.go
│   ├── websocket/
│   │   ├── client.go            # WebSocket client
│   │   └── hub.go               # WebSocket hub
│   ├── go.mod                   # Go dependencies
│   └── go.sum                   # Go checksums
│
├── frontend/
│   ├── src/
│   │   ├── components/          # Vue components
│   │   │   ├── AppHeader.vue
│   │   │   ├── CartSidebar.vue
│   │   │   ├── PaymentModal.vue
│   │   │   ├── ProductCard.vue
│   │   │   └── ...
│   │   ├── services/
│   │   │   └── api.js           # Axios configuration
│   │   ├── stores/              # Pinia stores
│   │   │   ├── authStore.js
│   │   │   ├── cartStore.js
│   │   │   ├── productStore.js
│   │   │   └── websocketStore.js
│   │   ├── views/               # Page components
│   │   │   ├── AdminView.vue
│   │   │   ├── LoginView.vue
│   │   │   ├── OrdersView.vue
│   │   │   └── PosView.vue
│   │   ├── App.vue              # Root component
│   │   └── main.js              # Entry point
│   ├── package.json             # Node dependencies
│   └── vite.config.js           # Vite configuration
│
├── PRD.md                       # Product Requirement Document
└── README.md                    # This file
```

## Database Schema

### Tables

**Categories**
- `id` (PK)
- `name` (Enum: "Makanan Utama", "Appetizer", "Minuman")

**Products**
- `id` (PK)
- `category_id` (FK)
- `name`
- `price` (Decimal)
- `stock` (Integer)
- `image_url`

**Orders**
- `id` (PK)
- `customer_name`
- `total_amount` (Decimal)
- `payment_method` (Enum: "CASH", "DEBIT", "CREDIT")
- `status` (Enum: "PENDING", "PAID", "CANCELLED")
- `created_at` (Timestamp)

**OrderItems**
- `id` (PK)
- `order_id` (FK)
- `product_id` (FK)
- `quantity`
- `subtotal` (Decimal)

**Users**
- `id` (PK)
- `username`
- `password` (hashed)
- `role` (Enum: "ADMIN", "CASHIER")

## Troubleshooting

### Common Issues

**1. Database Connection Failed**
```bash
# Check PostgreSQL service
sudo systemctl status postgresql

# Start PostgreSQL
sudo systemctl start postgresql

# Verify database exists
sudo -u postgres psql -l | grep restoran_pos
```

**2. WebSocket Connection Failed**
- Ensure backend is running on port 8080
- Check firewall settings
- Verify `vite.config.js` proxy configuration

**3. CORS Errors**
- Backend already includes CORS middleware
- Check if frontend and backend ports match configuration

**4. Port Already in Use**
```bash
# Find process using port 8080
lsof -i :8080

# Kill process
kill -9 <PID>
```

## Development

### Adding New Features

1. **Backend:**
   - Define entity in `domain/`
   - Create repository in `repository/`
   - Add business logic in `service/`
   - Create handler in `handler/`
   - Register route in `routes/routes.go`

2. **Frontend:**
   - Create component in `src/components/`
   - Add view in `src/views/` (if needed)
   - Update store in `src/stores/` (if needed)
   - Add route in `src/router/index.js`

### Code Style

- **Backend**: Follow Go conventions (gofmt, go vet)
- **Frontend**: Follow Vue 3 style guide with Composition API

## Deployment

### Docker (Planned)
```bash
# Build images
docker-compose build

# Run containers
docker-compose up -d
```

### Manual Deployment
1. Build frontend: `npm run build`
2. Build backend: `go build -o server cmd/main.go`
3. Configure Nginx as reverse proxy
4. Set up PostgreSQL production database
5. Run backend binary with production environment variables


---
