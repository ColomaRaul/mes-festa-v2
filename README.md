# Mes Festa API - Gin REST API

## Prerequisites
- Docker and Docker Compose
- Go 1.26 or later

## Database Setup
To start the PostgreSQL database, run:
```bash
docker-compose up -d
```

## Configuration
Environment variables are managed in the `.env` file. A default `.env` is provided.

## Running the Project
```bash
go run main.go
```

The server will be available at `http://localhost:8080`.
The project is configured with [GORM](https://gorm.io/) and connects to the PostgreSQL database on startup.