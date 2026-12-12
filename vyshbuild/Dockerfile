FROM golang:1.24.4-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY internal ./internal
ARG SERVICE
COPY services/${SERVICE} ./services/${SERVICE}
RUN CGO_ENABLED=0 go build -trimpath -o /app ./services/${SERVICE}/cmd

FROM alpine:3.22
RUN mkdir /data && chown 10001:10001 /data
COPY --from=builder /app /usr/local/bin/vyshbuild
USER 10001:10001
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/vyshbuild"]
