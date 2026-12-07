FROM golang:1.27.3-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/backend ./cmd

FROM alpine:3.22

WORKDIR /app
COPY --from=build /out/backend /app/backend
COPY db_scripts/ /app/db_scripts/
COPY data/graph/ /app/data/graph/
COPY data/tests/ /app/data/tests/

EXPOSE 8080
ENTRYPOINT ["/app/backend"]
