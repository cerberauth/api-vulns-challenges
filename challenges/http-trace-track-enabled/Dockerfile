FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/http-trace-track-enabled/ ./challenges/http-trace-track-enabled/

WORKDIR /app/challenges/http-trace-track-enabled
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /http-trace-track-enabled .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /http-trace-track-enabled /usr/bin/http-trace-track-enabled

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["http-trace-track-enabled"]
CMD ["serve"]
