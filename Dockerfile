FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/portfolio-ssh .

FROM gcr.io/distroless/static-debian12
COPY --from=build /out/portfolio-ssh /portfolio-ssh
VOLUME /data
ENV HOST=0.0.0.0 PORT=22 HOST_KEY_PATH=/data/host_key
EXPOSE 22
ENTRYPOINT ["/portfolio-ssh"]
