FROM golang:1.26.4-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/psp-simulator ./cmd/psp-simulator

FROM build AS test

CMD ["go", "test", "-mod=readonly", "-count=1", "-v", "./integration"]

FROM alpine:3.22 AS runtime

RUN addgroup -S app && adduser -S -G app app

WORKDIR /app

COPY --from=build --chown=app:app /out/psp-simulator ./psp-simulator
COPY --chown=app:app api/openapi/bacen ./api/openapi/bacen
COPY --chown=app:app internal/postgres/migrations ./internal/postgres/migrations

USER app

EXPOSE 8080

ENTRYPOINT ["./psp-simulator"]
