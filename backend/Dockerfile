# Build stage
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/calculator-server .

# Runtime stage: a minimal image with only the compiled server
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/calculator-server /calculator-server
EXPOSE 8080
ENTRYPOINT ["/calculator-server"]
