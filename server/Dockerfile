FROM golang:1.25-alpine AS builder

RUN apk update && apk add --no-cache make
WORKDIR /app
ENV CGO_ENABLED=0

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN make install

RUN go build -o /app/bin/main .

# Development stage
FROM builder AS development
RUN go install github.com/air-verse/air@latest

EXPOSE 5000
EXPOSE 8081

CMD ["air"]

# Production stage
FROM alpine:latest AS production
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /app/bin/main ./main
COPY --from=builder /app/prompts ./prompts


EXPOSE 5000
EXPOSE 8081

CMD ["./main"]

