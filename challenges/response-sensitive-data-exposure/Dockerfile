FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/response-sensitive-data-exposure/ ./challenges/response-sensitive-data-exposure/

WORKDIR /app/challenges/response-sensitive-data-exposure
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /response-sensitive-data-exposure .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /response-sensitive-data-exposure /usr/bin/response-sensitive-data-exposure

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["response-sensitive-data-exposure"]
CMD ["serve"]
