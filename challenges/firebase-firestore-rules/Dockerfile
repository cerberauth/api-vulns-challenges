FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/firebase-firestore-rules/ ./challenges/firebase-firestore-rules/

WORKDIR /app/challenges/firebase-firestore-rules
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /firebase-firestore-rules .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /firebase-firestore-rules /usr/bin/firebase-firestore-rules

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["firebase-firestore-rules"]
CMD ["serve"]
