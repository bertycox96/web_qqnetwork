FROM golang:1.17 as builder

WORKDIR /go/src/gitlab.com/mpps/qqnetwork

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /usr/local/bin/qqnetwork gitlab.com/mpps/qqnetwork

FROM alpine:3.9

COPY --from=builder /usr/local/bin/qqnetwork /usr/local/bin/qqnetwork
RUN apk add --no-cache ca-certificates

EXPOSE 8080

ENTRYPOINT ["qqnetwork"]