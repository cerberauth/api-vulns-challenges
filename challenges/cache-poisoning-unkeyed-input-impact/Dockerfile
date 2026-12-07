FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/cache-poisoning-unkeyed-input-impact/ ./challenges/cache-poisoning-unkeyed-input-impact/

WORKDIR /app/challenges/cache-poisoning-unkeyed-input-impact
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /cache-poisoning-unkeyed-input-impact .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /cache-poisoning-unkeyed-input-impact /usr/bin/cache-poisoning-unkeyed-input-impact

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["cache-poisoning-unkeyed-input-impact"]
CMD ["serve"]
