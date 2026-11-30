FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/portfolio-ssh . \
    && mkdir -p /out/data \
    && touch /out/data/.keep \
    && chown -R 65532:65532 /out/data

FROM gcr.io/distroless/static-debian12
COPY --from=build /out/portfolio-ssh /portfolio-ssh
COPY --from=build /out/data /data
USER 65532:65532
VOLUME /data
ENV HOST=0.0.0.0 PORT=2222 HOST_KEY_PATH=/data/host_key
EXPOSE 2222
ENTRYPOINT ["/portfolio-ssh"]
