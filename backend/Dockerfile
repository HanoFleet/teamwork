FROM golang:1.26.11-alpine@sha256:3cd4009543b6995c36819599c61d8996d79ae20e6685ddc693e1208c600a8ef6 AS build
WORKDIR /src
COPY go.mod go.sum ./
ARG GOPROXY=https://proxy.golang.org,direct
RUN GOPROXY="$GOPROXY" go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o /out/server ./cmd/server \
 && CGO_ENABLED=0 GOOS=linux go build -trimpath -o /out/worker ./cmd/worker

FROM alpine:3.21@sha256:be821edd173bd3110cc852c507f4d37b710a7e33cf20b7327a84fb34dd01923d
RUN apk add --no-cache ca-certificates
COPY --from=build /out/server /server
COPY --from=build /out/worker /worker
EXPOSE 8080
CMD ["/server"]
