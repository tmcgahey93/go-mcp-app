# ---- build stage ----
    FROM golang:1.22-alpine AS builder

    WORKDIR /src
    
    # Install certs for HTTPS calls during build (e.g., go mod download via https)
    RUN apk add --no-cache ca-certificates
    
    # Copy go mod files first to leverage Docker layer cache
    COPY go.mod go.sum ./
    RUN go mod download
    
    # Copy the rest of the source
    COPY . .
    
    # Build a static binary
    RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/app ./
    
    
    # ---- run stage ----
    FROM gcr.io/distroless/static:nonroot
    
    WORKDIR /
    
    # Copy the binary from builder
    COPY --from=builder /out/app /app
    
    # (Optional) If your app makes outbound HTTPS requests, distroless already includes certs
    # If you choose a different runtime base later, you may need CA certs.
    
    # If your server listens on 8080, document it (optional but nice)
    EXPOSE 8080
    
    # Run as non-root
    USER nonroot:nonroot
    
    ENTRYPOINT ["/app"]