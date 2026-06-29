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

# Define GOARCH with default as amd64
ARG GOARCH=amd64

# Cache Go dependencies
COPY backend/go.mod backend/go.sum* ./
# Suppress error if go.sum does not exist yet
RUN go mod download || true

# Copy the rest of the backend code
COPY backend/ ./

# Copy the compiled frontend for //go:embed
# Depends on where SvelteKit outputs the build (usually build/)
COPY --from=frontend-builder /frontend/build ./frontend/build

# Compile the Single Binary (Cross-compilation ready)
RUN CGO_ENABLED=0 GOOS=linux GOARCH=${GOARCH} go build -o asterisk-diallog-${GOARCH}-app .
RUN cp asterisk-diallog-${GOARCH}-app asterisk-diallog-app

# --- STAGE 3: Final Lightweight Image ---
FROM alpine:latest
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /root/
# Copy the executable binary from the builder stage
COPY --from=backend-builder /app/asterisk-diallog-app .

# Expose the application port (assuming default 8080 or based on config)
EXPOSE 8080

CMD ["./asterisk-diallog-app"]
