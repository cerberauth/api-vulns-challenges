FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/firebase-auth-config/ ./challenges/firebase-auth-config/

WORKDIR /app/challenges/firebase-auth-config
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /firebase-auth-config .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /firebase-auth-config /usr/bin/firebase-auth-config

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["firebase-auth-config"]
CMD ["serve"]
