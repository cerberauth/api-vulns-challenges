FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/websocket-misconfigurations/ ./challenges/websocket-misconfigurations/

WORKDIR /app/challenges/websocket-misconfigurations
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /websocket-misconfigurations .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /websocket-misconfigurations /usr/bin/websocket-misconfigurations

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["websocket-misconfigurations"]
CMD ["serve"]
