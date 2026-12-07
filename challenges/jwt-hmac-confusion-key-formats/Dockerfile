FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/jwt-hmac-confusion-key-formats/ ./challenges/jwt-hmac-confusion-key-formats/

WORKDIR /app/challenges/jwt-hmac-confusion-key-formats
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /jwt-hmac-confusion-key-formats .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /jwt-hmac-confusion-key-formats /usr/bin/jwt-hmac-confusion-key-formats

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["jwt-hmac-confusion-key-formats"]
CMD ["serve"]
