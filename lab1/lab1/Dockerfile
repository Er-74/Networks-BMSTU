FROM --platform=$BUILDPLATFORM golang:1.24 AS build
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY go.mod ./
COPY protocol/ ./protocol/
COPY server/main.go ./server/
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -o /lab1-server ./server

FROM scratch
COPY --from=build /lab1-server /lab1-server
USER 65534:65534
EXPOSE 8080
ENTRYPOINT ["/lab1-server", "-addr", "0.0.0.0:8080"]
