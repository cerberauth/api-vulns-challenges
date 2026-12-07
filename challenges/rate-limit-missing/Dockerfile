FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/rate-limit-missing/ ./challenges/rate-limit-missing/

WORKDIR /app/challenges/rate-limit-missing
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /rate-limit-missing .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /rate-limit-missing /usr/bin/rate-limit-missing

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["rate-limit-missing"]
CMD ["serve"]
