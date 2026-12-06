FROM golang:1.26.4-alpine AS build
WORKDIR /src
COPY sink.go .
RUN CGO_ENABLED=0 go build -trimpath -o /sink sink.go
FROM alpine:3.22
COPY --from=build /sink /sink
USER 65534:65534
ENTRYPOINT ["/sink"]
