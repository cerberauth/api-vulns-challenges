FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/firebase-hosting-misconfiguration/ ./challenges/firebase-hosting-misconfiguration/

WORKDIR /app/challenges/firebase-hosting-misconfiguration
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /firebase-hosting-misconfiguration .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /firebase-hosting-misconfiguration /usr/bin/firebase-hosting-misconfiguration

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["firebase-hosting-misconfiguration"]
CMD ["serve"]
