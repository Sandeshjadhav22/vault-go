# 🔐 API Key Vault (Go)

A secure backend service to store and manage API keys using encryption at rest.

## 🚀 Features
- JWT-based authentication
- Project-based API key organization
- AES-256-GCM encryption for secrets
- On-demand decryption (owner only)
- MongoDB Atlas integration
- Clean, production-grade Go project structure

## 🛠 Tech Stack
- Go
- MongoDB
- JWT
- AES-256-GCM
- Gorilla Mux

## 📦 API Endpoints
- POST /auth/signup
- POST /auth/login
- POST /projects
- GET /projects
- POST /projects/{projectId}/apikeys
- GET /projects/{projectId}/apikeys/{keyName}/decrypt
- DELETE /projects/{projectId}/apikeys/{keyName}
- DELETE /projects/{projectId}

## ⚙️ Setup
```bash
cp .env.example .env
go run cmd/server/main.go
```

## 🔒 Security Notes

- API keys are encrypted before storing in database
- Plaintext secrets are never returned in list APIs
- Decryption is allowed only on explicit request by the owner

 ## 📌 Author
Sandesh Jadhav 
