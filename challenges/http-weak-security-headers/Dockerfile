FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/http-weak-security-headers/ ./challenges/http-weak-security-headers/

WORKDIR /app/challenges/http-weak-security-headers
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /http-weak-security-headers .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /http-weak-security-headers /usr/bin/http-weak-security-headers

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["http-weak-security-headers"]
CMD ["serve"]
