FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/bola-bfla-two-identities/ ./challenges/bola-bfla-two-identities/

WORKDIR /app/challenges/bola-bfla-two-identities
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /bola-bfla-two-identities .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /bola-bfla-two-identities /usr/bin/bola-bfla-two-identities

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["bola-bfla-two-identities"]
CMD ["serve"]
