FROM golang:1.26-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o /out/employees-api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/employees-api /employees-api
EXPOSE 8080
ENTRYPOINT ["/employees-api"]
