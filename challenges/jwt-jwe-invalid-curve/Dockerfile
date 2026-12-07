FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/jwt-jwe-invalid-curve/ ./challenges/jwt-jwe-invalid-curve/

WORKDIR /app/challenges/jwt-jwe-invalid-curve
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /jwt-jwe-invalid-curve .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /jwt-jwe-invalid-curve /usr/bin/jwt-jwe-invalid-curve

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["jwt-jwe-invalid-curve"]
CMD ["serve"]
