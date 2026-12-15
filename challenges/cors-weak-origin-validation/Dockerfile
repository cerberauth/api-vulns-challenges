FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/cors-weak-origin-validation/ ./challenges/cors-weak-origin-validation/

WORKDIR /app/challenges/cors-weak-origin-validation
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /cors-weak-origin-validation .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /cors-weak-origin-validation /usr/bin/cors-weak-origin-validation

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["cors-weak-origin-validation"]
CMD ["serve"]
