FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/oidc-authorization-server-posture/ ./challenges/oidc-authorization-server-posture/

WORKDIR /app/challenges/oidc-authorization-server-posture
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /oidc-authorization-server-posture .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /oidc-authorization-server-posture /usr/bin/oidc-authorization-server-posture

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["oidc-authorization-server-posture"]
CMD ["serve"]
