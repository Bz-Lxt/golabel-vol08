FROM golang:1.25

ENV TZ=Asia/Shanghai \
    GOTOOLCHAIN=local

WORKDIR /app
COPY . .

RUN go vet ./... && go test ./... && go build ./...

CMD ["bash"]
