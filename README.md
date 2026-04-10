# 🦁 Lion Product Testing API

A simple **Product Management API** built with:

* Golang (Gin)
* MySQL
* Redis (caching)
* Docker

---

# 🚀 Features

* Create product
* Get product list
* Search by:

    * Name (LIKE)
    * ID (=)
* Filter by:

    * Product type (multi)
    * Price range
    * Date range
* Sorting:

    * Price
    * Name
    * Date
* Redis caching (1 minute TTL)

---

# 🏗️ Architecture

Handler → Usecase → Repository → Database

* **Domain**: validation & core logic
* **Usecase**: business flow + caching
* **Repository**: SQL query
* **Server**: HTTP layer

---

# 📦 API Endpoint

## GET Product List

GET /product/list

---

## Query Parameters

| Param      | Description                                 |
| ---------- | ------------------------------------------- |
| name       | search by name (LIKE)                       |
| id         | search by id                                |
| type       | filter (comma separated, e.g: buah,sayuran) |
| min_price  | minimum price                               |
| max_price  | maximum price                               |
| start_date | filter start date (YYYY-MM-DD)              |
| end_date   | filter end date (YYYY-MM-DD)                |
| sort_by    | nama / harga / tanggal                      |
| sort_dir   | asc / desc                                  |

---

## Example Request

GET /product/list?name=ap&type=buah,sayuran&sort_by=harga&sort_dir=asc

---

## Example Response

```json
{
  "code": 200,
  "message": "Success",
  "data": [
    {
      "id": 1,
      "name": "Apel",
      "type": "buah",
      "price": 10000
    }
  ]
}
```

---

# 🛠️ HOW TO RUN (LOCAL)

## 1. Requirements

* Go 1.22+
* MySQL
* Redis

---

## 2. Create Database

```sql
CREATE DATABASE product_db;
```

---

## 3. Set Environment Variables

```bash
export DB_HOST=localhost
export DB_PORT=3306
export DB_USER=user
export DB_PASSWORD=password
export DB_NAME=product_db

export REDIS_HOST=localhost
export REDIS_PORT=6379
```

---

## 4. Run Application

```bash
go mod tidy
go run main.go
```

---

## 5. Access API

http://localhost:8080/product/list

---

# 🐳 HOW TO RUN (DOCKER)

## 1. Run All Services

```bash
docker compose up --build
```

---

## 2. Services

| Service | Port |
| ------- | ---- |
| API     | 8080 |
| MySQL   | 3306 |
| Redis   | 6379 |

---

## 3. Access API

http://localhost:8080/product/list

---

# 🗄️ Database Schema

```sql
CREATE TABLE products (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  name VARCHAR(255) NOT NULL,
  type ENUM('sayuran','protein','buah','snack') NOT NULL,
  price DECIMAL(10,2) NOT NULL,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

  INDEX idx_name (name),
  INDEX idx_type (type),
  INDEX idx_price (price),
  INDEX idx_created_at (created_at)
);
```

---

# ⚡ Performance Notes

* Uses **indexing** for faster queries
* Uses **Redis caching** to reduce DB load
* Filtering handled in SQL (not in memory)
* Uses connection pooling for database efficiency

---

# 🧠 Technical Highlights

* Clean Architecture (Handler → Usecase → Repository)
* Dynamic SQL filtering
* Redis cache with key-based strategy
* Dockerized environment (MySQL + Redis + App)
* Safe startup using DB & Redis readiness checks

---

# 🧪 Postman Collection

You can test the API easily using Postman.

---

## 1. Import Manual

Create a new request:

### 🔹 GET Product List

* Method: **GET**
* URL:

```
http://localhost:8080/product/list
```

---

## 2. Example Queries

### 🔍 Search by Name

```
http://localhost:8080/product/list?name=ap
```

### 🔍 Filter by Type

```
http://localhost:8080/product/list?type=buah,sayuran
```

### 🔍 Filter by Price

```
http://localhost:8080/product/list?min_price=5000&max_price=20000
```

### 🔍 Sorting

```
http://localhost:8080/product/list?sort_by=harga&sort_dir=asc
```

### 🔥 Combine All

```
http://localhost:8080/product/list?name=ap&type=buah&min_price=5000&sort_by=harga&sort_dir=asc
```

---

## 3. (Optional) Import JSON Collection

You can also create a Postman collection JSON like below:

```json
{
  "info": {
    "name": "Lion Product API",
    "_postman_id": "12345",
    "description": "Product API Collection",
    "schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"
  },
  "item": [
    {
      "name": "Get Products",
      "request": {
        "method": "GET",
        "url": {
          "raw": "http://localhost:8080/product/list",
          "protocol": "http",
          "host": ["localhost"],
          "port": "8080",
          "path": ["product","list"]
        }
      }
    }
  ]
}
```

---

# 👨‍💻 Author

Built for technical assessment.
