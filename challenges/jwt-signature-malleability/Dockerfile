FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/jwt-signature-malleability/ ./challenges/jwt-signature-malleability/

WORKDIR /app/challenges/jwt-signature-malleability
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /jwt-signature-malleability .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /jwt-signature-malleability /usr/bin/jwt-signature-malleability

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["jwt-signature-malleability"]
CMD ["serve"]
