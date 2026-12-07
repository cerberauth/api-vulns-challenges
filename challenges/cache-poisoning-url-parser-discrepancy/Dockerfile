FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/cache-poisoning-url-parser-discrepancy/ ./challenges/cache-poisoning-url-parser-discrepancy/

WORKDIR /app/challenges/cache-poisoning-url-parser-discrepancy
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /cache-poisoning-url-parser-discrepancy .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /cache-poisoning-url-parser-discrepancy /usr/bin/cache-poisoning-url-parser-discrepancy

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["cache-poisoning-url-parser-discrepancy"]
CMD ["serve"]
