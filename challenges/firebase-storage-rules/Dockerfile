FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/firebase-storage-rules/ ./challenges/firebase-storage-rules/

WORKDIR /app/challenges/firebase-storage-rules
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /firebase-storage-rules .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /firebase-storage-rules /usr/bin/firebase-storage-rules

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["firebase-storage-rules"]
CMD ["serve"]
