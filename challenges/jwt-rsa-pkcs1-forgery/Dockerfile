FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/jwt-rsa-pkcs1-forgery/ ./challenges/jwt-rsa-pkcs1-forgery/

WORKDIR /app/challenges/jwt-rsa-pkcs1-forgery
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /jwt-rsa-pkcs1-forgery .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /jwt-rsa-pkcs1-forgery /usr/bin/jwt-rsa-pkcs1-forgery

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["jwt-rsa-pkcs1-forgery"]
CMD ["serve"]
