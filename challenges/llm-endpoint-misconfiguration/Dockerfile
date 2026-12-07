FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/llm-endpoint-misconfiguration/ ./challenges/llm-endpoint-misconfiguration/

WORKDIR /app/challenges/llm-endpoint-misconfiguration
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /llm-endpoint-misconfiguration .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /llm-endpoint-misconfiguration /usr/bin/llm-endpoint-misconfiguration

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["llm-endpoint-misconfiguration"]
CMD ["serve"]
