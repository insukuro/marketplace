FROM golang:1.26-alpine AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /out/app ./order-service/cmd

FROM alpine:3.19
RUN apk add --no-cache ca-certificates
COPY --from=build /out/app /app
COPY migrations/orders /migrations/orders
ENV MIGRATIONS_PATH=/migrations/orders
ENTRYPOINT ["/app"]