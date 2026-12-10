FROM golang:1.25-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" -o /out/board .

FROM debian:bookworm-slim
LABEL org.opencontainers.image.source="https://github.com/microvolnovkkka/team-board-api-mfm"
RUN mkdir -p /data && chown 65532:65532 /data
COPY --from=build /out/board /usr/local/bin/board
USER 65532:65532
ENV SQLITE_PATH=/data/board.db
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/board"]
