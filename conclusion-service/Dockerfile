# syntax=docker/dockerfile:1
ARG GO_IMAGE=golang:1.27.4-alpine
FROM $GO_IMAGE AS builder
WORKDIR /src
ENV GOWORK=off
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN mkdir -p /out && CGO_ENABLED=0 go build -mod=readonly -trimpath -o /out/conclusion ./cmd/conclusion

FROM alpine:3.23
WORKDIR /app
COPY --from=builder /out/conclusion /usr/local/bin/conclusion
USER 65532:65532
EXPOSE 8082 50052
ENTRYPOINT ["/usr/local/bin/conclusion"]
