FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/openapi-response-conformance/ ./challenges/openapi-response-conformance/

WORKDIR /app/challenges/openapi-response-conformance
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /openapi-response-conformance .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /openapi-response-conformance /usr/bin/openapi-response-conformance

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["openapi-response-conformance"]
CMD ["serve"]
