FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/jwt-jws-json-serialization/ ./challenges/jwt-jws-json-serialization/

WORKDIR /app/challenges/jwt-jws-json-serialization
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /jwt-jws-json-serialization .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /jwt-jws-json-serialization /usr/bin/jwt-jws-json-serialization

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["jwt-jws-json-serialization"]
CMD ["serve"]
