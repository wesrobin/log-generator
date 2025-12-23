FROM golang:1.25-trixie AS builder

WORKDIR /app

# Copy go.mod and go.sum first to leverage Docker's build cache
COPY go.mod ./

# Copy the rest of the application source code
COPY *.go ./

COPY *.txt ./

COPY *.toml ./

# Build the Go application
# CGO_ENABLED=0 is important for static linking, making the binary self-contained
# GOOS=linux ensures the binary is built for a Linux environment
RUN CGO_ENABLED=0 GOOS=linux go build -o log-generator .

EXPOSE 8080

# Run the app
CMD ["./log-generator"]

