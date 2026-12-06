FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/firebase-functions-exposure/ ./challenges/firebase-functions-exposure/

WORKDIR /app/challenges/firebase-functions-exposure
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /firebase-functions-exposure .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /firebase-functions-exposure /usr/bin/firebase-functions-exposure

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["firebase-functions-exposure"]
CMD ["serve"]
