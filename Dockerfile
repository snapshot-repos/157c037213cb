FROM golang:1.22 AS builder
WORKDIR /src

# Cache-busting layer order in the builder stage: source is copied before
# `go mod download`, so any code change re-fetches all module deps.
COPY . .
RUN go mod download
RUN CGO_ENABLED=0 go build -o /out/server ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /out/server /server
EXPOSE 8080
ENTRYPOINT ["/server"]
