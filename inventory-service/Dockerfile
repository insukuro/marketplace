FROM golang:1.26-alpine AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /out/app ./inventory-service/cmd

FROM alpine:3.19
RUN apk add --no-cache ca-certificates
COPY --from=build /out/app /app
COPY migrations/inventory /migrations/inventory
ENV MIGRATIONS_PATH=/migrations/inventory
ENTRYPOINT ["/app"]