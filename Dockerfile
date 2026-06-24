# --- STAGE 1: Build Frontend ---
FROM node:22-alpine AS frontend-builder
WORKDIR /frontend
COPY frontend/package*.json ./
RUN npm install
COPY frontend/ ./
RUN npm run build

# --- STAGE 2: Build Backend ---
FROM golang:1.26-alpine AS backend-builder
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app

# Cache Go dependencies
COPY backend/go.mod backend/go.sum* ./
# Suppress error if go.sum does not exist yet
RUN go mod download || true

# Copy the rest of the backend code
COPY backend/ ./

# Copy the compiled frontend for //go:embed
# Depends on where SvelteKit outputs the build (usually build/)
COPY --from=frontend-builder /frontend/build ./frontend/build

# Compile the Single Binary
RUN CGO_ENABLED=0 GOOS=linux go build -o asterisk-diallog-app .
