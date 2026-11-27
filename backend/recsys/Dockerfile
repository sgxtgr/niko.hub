FROM golang:1.27.4-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/recsys ./cmd/recsys
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/recsys /recsys
EXPOSE 8082
USER nonroot:nonroot
ENTRYPOINT ["/recsys"]
