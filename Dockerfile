FROM golang:1.26-alpine AS builder

RUN apk add --no-cache git make protobuf protobuf-dev

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN export PATH="$PATH:$(go env GOPATH)/bin" && \
    go install google.golang.org/protobuf/cmd/protoc-gen-go@latest && \
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest && \
    make proto && make orm && go build -o /tracer-server ./cmd/

FROM alpine:3.21

RUN apk add --no-cache ca-certificates

COPY --from=builder /tracer-server /usr/local/bin/tracer-server

EXPOSE 8080 4317

CMD ["tracer-server"]
