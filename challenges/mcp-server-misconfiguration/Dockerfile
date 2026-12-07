FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/mcp-server-misconfiguration/ ./challenges/mcp-server-misconfiguration/

WORKDIR /app/challenges/mcp-server-misconfiguration
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /mcp-server-misconfiguration .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /mcp-server-misconfiguration /usr/bin/mcp-server-misconfiguration

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["mcp-server-misconfiguration"]
CMD ["serve"]
