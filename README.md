# 🏗️ Falcon Fencing PoC

> **A comprehensive fencing project management system built for learning and experimentation**

This repository contains a **Proof of Concept (PoC)** for a modern fencing project management platform. Originally started as a simple cron job, it has evolved into a full-featured microservices architecture showcasing modern development practices and technologies.

## 🎯 Purpose & Learning Objectives

This project serves as a **hands-on learning platform** for exploring:

- **Modern Go Development**: Clean architecture, dependency injection, and best practices
- **API Design**: RESTful services with comprehensive OpenAPI/Swagger documentation
- **Microservices Architecture**: Service decomposition and inter-service communication
- **Database Integration**: PostgreSQL with migration management and connection pooling
- **Testing Strategies**: Unit tests, integration tests, and end-to-end testing
- **DevOps Practices**: Docker containerization, CI/CD pipelines, and environment management
- **Real-time Communication**: gRPC services for high-performance data exchange
- **Message Queuing**: Kafka integration for asynchronous processing (coming soon)

## 🛠️ Technology Stack

| Category | Technology | Purpose |
|----------|------------|---------|
| **Backend** | Go (Gin Framework) | High-performance REST API server |
| **Database** | PostgreSQL (AlloyDB) | Project data persistence |
| **API Docs** | OpenAPI 3.0 + Swagger UI | Interactive API documentation |
| **Communication** | gRPC | Inter-service communication |
| **Containerization** | Docker + Docker Compose | Development environment |
| **Message Queue** | Apache Kafka | Event streaming (planned) |
| **Testing** | Go testing + Testify | Comprehensive test coverage |



## 🏗️ Architecture Overview

The Falcon Fencing platform follows a clean microservices architecture with clear separation of concerns:

```
┌─────────────────────────────────────────────────────────────────┐
│                     Frontend Layer (TODO)                       │
├─────────────────┬─────────────────┬─────────────────────────────┤
│    Web UI       │   Mobile App    │     Admin Portal            │
│   (React)       │   (React Native)│    (Management)             │
└─────────────────┴─────────────────┴─────────────────────────────┘
                              │
                              │ HTTP/REST API Calls
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                 Falcon Fencing REST API                         │
│                     (Go + Gin Framework)                        │
├─────────────────────────────────────────────────────────────────┤
│  ┌─────────────┐ ┌─────────────┐ ┌──────────────┐             │
│  │   Project   │ │  Materials  │ │   Health     │             │
│  │  Management │ │  Sourcing   │ │  Monitoring  │             │
│  └─────────────┘ └─────────────┘ └──────────────┘             │
└─────────────────────────────────────────────────────────────────┘
                              │
           ┌──────────────────┼──────────────────┐
           │                  │                  │
           ▼                  ▼                  ▼
┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐
│   PostgreSQL    │  │    gRPC Service │  │  External APIs  │
│    (AlloyDB)    │  │                 │  │                 │
├─────────────────┤  ├─────────────────┤  ├─────────────────┤
│ • Projects      │  │ • Cost Calc     │  │ • Home Depot    │
│ • Materials     │  │ • Estimates     │  │ • Lowe's        │
│ • Estimates     │  │ • Bid Gen       │  │ • Material APIs │
│ • Customer Data │  │ • Price Engine  │  │ • Pricing Data  │
└─────────────────┘  └─────────────────┘  └─────────────────┘
                              
                              
                     ┌─────────────────┐
                     │ Future: Kafka   │
                     │ Message Queue   │
                     ├─────────────────┤
                     │ Producer:       │
                     │ • Create Project│
                     │ • Update Status │
                     │                 │
                     │ Consumer:       │ 
                     │ • Save to DB    │
                     │ • Send Alerts   │
                     └─────────────────┘
                              │
                              ▼
                     ┌─────────────────┐
                     │  Event Store    │
                     │   (AlloyDB)     │
                     ├─────────────────┤
                     │ • Event Log     │
                     │ • Audit Trail   │
                     │ • Notifications │
                     └─────────────────┘
```

### 🔧 Key Components

- **🌐 REST API Server**: Go-based HTTP server with Gin framework
- **📊 PostgreSQL Database**: Project and material data persistence
- **🔄 gRPC Service**: High-performance cost calculation engine  
- **🛒 External Integrations**: Home Depot & Lowe's material pricing
- **📚 OpenAPI Documentation**: Interactive Swagger UI for API exploration
- **🧪 Testing Suite**: Comprehensive unit and integration tests


## 🚀 Quick Start

### Prerequisites

- **Go 1.21+** - [Install Go](https://golang.org/doc/install)
- **Docker & Docker Compose** - [Install Docker](https://docs.docker.com/get-docker/)
- **Make** - For running build commands

### 📋 Environment Setup

1. **Configure environment variables**
   ```bash
   # Database Configuration
   ALLOY_DB_NAME=falcon
   ALLOY_DB_USERNAME=postgres  
   ALLOY_DB_PASSWORD=postgres
   SSL_MODE=disable

   # Service URLs
   FACLON_FENCING_POC_URL=http://localhost:8000
   GRPC_SERVER_ADDRESS=localhost:50051
   ```

### 🐳 Infrastructure Setup

**Start the development environment:**
```bash
make docker-compose
```

This will spin up:
- 🗄️ **PostgreSQL Database** (port 5430)
- 📊 **Database Admin UI** (port 8080) 
- 🔄 **Message Queue** (Kafka - planned)

### 🛠️ Development Workflow

1. **Generate API code from Swagger**
   ```bash
   make swagger-code-gen
   ```

2. **Run the application**
   ```bash
   make run
   ```

3. **Access the services**
   - 🌐 **API Server**: http://localhost:8000
   - 📖 **Swagger UI**: http://localhost:8000/swaggerui

## 🧪 Testing

### Unit & Integration Tests

**Run all tests with coverage:**
```bash
make test
```

**Run integration tests:**
```bash
make int_test
```

## 🤝 Contributing

This is a learning project! Contributions and suggestions are welcome:

1. **Fork the repository**
2. **Create a feature branch**: `git checkout -b feature/amazing-feature`
3. **Make your changes** and add tests
4. **Run tests**: `make test && make int_test`  
5. **Commit changes**: `git commit -m 'Add amazing feature'`
6. **Push to branch**: `git push origin feature/amazing-feature`
7. **Open a Pull Request**

## 📚 Learning Resources

- **Go Best Practices**: [Effective Go](https://golang.org/doc/effective_go.html)
- **API Design**: [OpenAPI Specification](https://swagger.io/specification/)
- **Testing in Go**: [Go Testing Package](https://golang.org/pkg/testing/)
- **Docker**: [Docker Best Practices](https://docs.docker.com/develop/best-practices/)
- **gRPC**: [gRPC Go Tutorial](https://grpc.io/docs/languages/go/)

---

**🎯 Built for Learning | 🚀 Powered by Go | 💡 Inspired by Real-World Challenges**
