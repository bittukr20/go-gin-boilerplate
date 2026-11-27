FROM golang:1.21.6-alpine as builder

WORKDIR /usr/src/app

# Creates non-root user
ENV USER=appuser
ENV UID=10001
RUN adduser \
    --disabled-password \
    --gecos "" \
    --home "/nonexistent" \
    --shell "/sbin/nologin" \
    --no-create-home \
    --uid "${UID}" \
    "${USER}"

# Copy Go module files separately for caching
COPY go.mod go.sum ./
RUN go mod download

# Copy the entire project directory
COPY . .

# Build the Go application
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o dist


FROM scratch

# Set environment variables
ENV PORT=4444
ENV GIN_MODE=release

# Copy non-root user info
COPY --from=builder /etc/passwd /etc/passwd
COPY --from=builder /etc/group /etc/group

# Copy CA certificates for HTTPS requests
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy the built binary
COPY --from=builder /usr/src/app/dist/ ./dist

# Running as appuser
USER appuser:appuser

# Expose the port and set the entrypoint
EXPOSE ${PORT}
ENTRYPOINT ["/dist"]
