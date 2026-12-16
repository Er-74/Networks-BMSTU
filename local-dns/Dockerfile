FROM golang:1.24.6-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY main.go main_test.go ./
RUN go test ./... && CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w" -o /dns-server .

FROM scratch
COPY --from=build /dns-server /dns-server
ENV DNS_ADDR=:5353
USER 65532:65532
EXPOSE 5353/udp
ENTRYPOINT ["/dns-server"]
