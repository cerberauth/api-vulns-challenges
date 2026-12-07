FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/api-zombie-version/ ./challenges/api-zombie-version/

WORKDIR /app/challenges/api-zombie-version
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /api-zombie-version .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /api-zombie-version /usr/bin/api-zombie-version

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["api-zombie-version"]
CMD ["serve"]
