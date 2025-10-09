# API Testing Guide for koskuy Application

This guide provides instructions on how to test the koskuy API endpoints using Postman.

## Base URL
All API endpoints are under: `http://localhost:8080/api`

## Authentication Flow

### 1. Register a New User
- **Method**: POST
- **Endpoint**: `http://localhost:8080/api/auth/register`
- **Content-Type**: application/json
- **Body**:
  ```json
  {
    "username": "testuser",
    "password": "testpassword123"
  }
  ```
- **Response**:
  ```json
  {
    "message": "Registration successful"
  }
  ```

### 2. Login to Get JWT Token
- **Method**: POST
- **Endpoint**: `http://localhost:8080/api/auth/login`
- **Content-Type**: application/json
- **Body**:
  ```json
  {
    "username": "testuser",
    "password": "testpassword123"
  }
  ```
- **Response**:
  ```json
  {
    "token": "your_jwt_token_here"
  }
  ```

## Protected Endpoints (Require Authentication)

For all endpoints below, you must include the JWT token in the Authorization header:
- **Key**: `Authorization`
- **Value**: `Bearer your_jwt_token_here`

### Categories API

#### Create Category
- **Method**: POST
- **Endpoint**: `http://localhost:8080/api/kategori/`
- **Headers**:
  - `Authorization: Bearer your_jwt_token_here`
  - `Content-Type: application/json`
- **Body**:
  ```json
  {
    "nama": "Food",
    "jenis": "pengeluaran"
  }
  ```

#### Get All Categories
- **Method**: GET
- **Endpoint**: `http://localhost:8080/api/kategori/`
- **Headers**:
  - `Authorization: Bearer your_jwt_token_here`

#### Update Category
- **Method**: PUT
- **Endpoint**: `http://localhost:8080/api/kategori/:id`
- **Headers**:
  - `Authorization: Bearer your_jwt_token_here`
  - `Content-Type: application/json`
- **Body**:
  ```json
  {
    "nama": "Food Updated",
    "jenis": "pengeluaran"
  }
  ```

#### Delete Category
- **Method**: DELETE
- **Endpoint**: `http://localhost:8080/api/kategori/:id`
- **Headers**:
  - `Authorization: Bearer your_jwt_token_here`

### Transactions API

#### Create Transaction
- **Method**: POST
- **Endpoint**: `http://localhost:8080/api/transaksi/`
- **Headers**:
  - `Authorization: Bearer your_jwt_token_here`
  - `Content-Type: application/json`
- **Body**:
  ```json
  {
    "kategori_id": 1,
    "jumlah": 100000,
    "deskripsi": "Bought groceries",
    "tanggal": "2024-11-01T00:00:00Z"
  }
  ```

#### Get All Transactions
- **Method**: GET
- **Endpoint**: `http://localhost:8080/api/transaksi/`
- **Headers**:
  - `Authorization: Bearer your_jwt_token_here`

#### Update Transaction
- **Method**: PUT
- **Endpoint**: `http://localhost:8080/api/transaksi/:id`
- **Headers**:
  - `Authorization: Bearer your_jwt_token_here`
  - `Content-Type: application/json`
- **Body**:
  ```json
  {
    "kategori_id": 1,
    "jumlah": 150000,
    "deskripsi": "Updated groceries purchase",
    "tanggal": "2024-11-01T00:00:00Z"
  }
  ```

#### Delete Transaction
- **Method**: DELETE
- **Endpoint**: `http://localhost:8080/api/transaksi/:id`
- **Headers**:
  - `Authorization: Bearer your_jwt_token_here`

### Reports API

#### Get Summary Report
- **Method**: GET
- **Endpoint**: `http://localhost:8080/api/laporan/ringkas`
- **Headers**:
  - `Authorization: Bearer your_jwt_token_here`

#### Get Monthly Report
- **Method**: GET
- **Endpoint**: `http://localhost:8080/api/laporan/bulanan?bulan=1&tahun=2024`
- **Headers**:
  - `Authorization: Bearer your_jwt_token_here`
- **Query Parameters**:
  - `bulan`: Month (1-12)
  - `tahun`: Year (e.g., 2024)

## Postman Collection Setup

### Step 1: Create a new Postman Collection
1. Open Postman
2. Click "New" → "Collection"
3. Name it "koskuy API"

### Step 2: Set up environment variables
1. Click the gear icon → "Manage Environments"
2. Create new environment named "koskuy"
3. Add these variables:
   - `base_url`: `http://localhost:8080/api`
   - `jwt_token`: (leave empty for now)

### Step 3: Create requests in the collection

#### Request 1: Register User
1. Create new request → "Register User"
2. Method: POST
3. URL: `{{base_url}}/auth/register`
4. Body: raw JSON with username and password

#### Request 2: Login User
1. Create new request → "Login User" 
2. Method: POST
3. URL: `{{base_url}}/auth/login`
4. Body: raw JSON with username and password
5. In Tests tab, add:
   ```javascript
   var responseJson = pm.response.json();
   pm.environment.set("jwt_token", responseJson.token);
   ```

#### Request 3: Create Category
1. Create new request → "Create Category"
2. Method: POST
3. URL: `{{base_url}}/kategori/`
4. Headers: `Authorization: Bearer {{jwt_token}}`
5. Body: raw JSON with category data

### Step 4: Run requests in order
1. Run "Register User"
2. Run "Login User" (this will save the token to environment)
3. Run other requests (they will automatically use the stored token)

## Common Response Status Codes
- 200: Success (GET, PUT)
- 201: Created (POST)
- 400: Bad Request (validation errors)
- 401: Unauthorized (invalid credentials or expired token)
- 404: Not Found
- 500: Internal Server Error