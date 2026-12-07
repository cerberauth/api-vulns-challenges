FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/injection-sql-error-based/ ./challenges/injection-sql-error-based/

WORKDIR /app/challenges/injection-sql-error-based
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /injection-sql-error-based .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /injection-sql-error-based /usr/bin/injection-sql-error-based

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["injection-sql-error-based"]
CMD ["serve"]
