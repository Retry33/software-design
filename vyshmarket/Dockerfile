FROM golang:1.25-alpine AS source
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal

FROM source AS tests
COPY tests ./tests
COPY migrations ./migrations
CMD ["go", "test", "-count=1", "-v", "./tests"]

FROM source AS build
ARG SERVICE
RUN CGO_ENABLED=0 go build -trimpath -o /service ./cmd/${SERVICE}

FROM alpine:3.22
COPY --from=build /service /service
USER 10001:10001
EXPOSE 8080
ENTRYPOINT ["/service"]
