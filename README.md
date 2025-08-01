# Fees API

This project implements a billing system using the Encore framework and Temporal workflows.

## ✨ Features

- Create new bills with line items
- Add new line items to open bills
- Close bills with total calculation
- Query open and closed bills
- Durable and persistent workflows using Temporal
- Stores data using PostgreSQL via GORM
- Supports GEL and USD currencies
- Fully tested Temporal workflows and API endpoints

---

## 🛠️ Technologies

- [Encore.dev](https://encore.dev) – Backend framework
- [Temporal.io](https://temporal.io) – Durable workflows
- [PostgreSQL](https://www.postgresql.org/) – Data storage
- [GORM](https://gorm.io/) – ORM

---

## 🚀 Getting Started

### 1. Clone & Install Dependencies

```bash
git clone https://github.com/tabata22/fees-api.git
cd fees-api
go mod tidy
```

---

## Api Endpoints
- POST ->  /bill
- POST ->  /bill/{id}/item
- POST ->  /bill/{id}/close
- GET ->  /bills
- GET ->  /bill/{id}