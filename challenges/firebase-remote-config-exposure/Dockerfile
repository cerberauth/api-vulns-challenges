FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/firebase-remote-config-exposure/ ./challenges/firebase-remote-config-exposure/

WORKDIR /app/challenges/firebase-remote-config-exposure
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /firebase-remote-config-exposure .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /firebase-remote-config-exposure /usr/bin/firebase-remote-config-exposure

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["firebase-remote-config-exposure"]
CMD ["serve"]
