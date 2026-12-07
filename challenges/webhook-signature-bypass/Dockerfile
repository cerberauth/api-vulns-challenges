FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/webhook-signature-bypass/ ./challenges/webhook-signature-bypass/

WORKDIR /app/challenges/webhook-signature-bypass
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /webhook-signature-bypass .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /webhook-signature-bypass /usr/bin/webhook-signature-bypass

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["webhook-signature-bypass"]
CMD ["serve"]
