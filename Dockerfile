FROM golang:1.25-bookworm
WORKDIR /app
COPY go.mod go.sum *.go ./
RUN go build -o board .
RUN mkdir /data && chown 65532:65532 /data
ENV SQLITE_PATH=/data/board.db
USER 65532:65532
EXPOSE 8080
CMD ["./board"]
