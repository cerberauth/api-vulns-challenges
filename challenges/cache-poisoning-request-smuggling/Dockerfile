FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/cache-poisoning-request-smuggling/ ./challenges/cache-poisoning-request-smuggling/

WORKDIR /app/challenges/cache-poisoning-request-smuggling
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /cache-poisoning-request-smuggling .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /cache-poisoning-request-smuggling /usr/bin/cache-poisoning-request-smuggling

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["cache-poisoning-request-smuggling"]
CMD ["serve"]
