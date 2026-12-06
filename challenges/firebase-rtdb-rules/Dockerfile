FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/firebase-rtdb-rules/ ./challenges/firebase-rtdb-rules/

WORKDIR /app/challenges/firebase-rtdb-rules
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /firebase-rtdb-rules .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /firebase-rtdb-rules /usr/bin/firebase-rtdb-rules

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["firebase-rtdb-rules"]
CMD ["serve"]
