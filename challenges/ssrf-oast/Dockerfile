FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/ssrf-oast/ ./challenges/ssrf-oast/

WORKDIR /app/challenges/ssrf-oast
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /ssrf-oast .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /ssrf-oast /usr/bin/ssrf-oast

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["ssrf-oast"]
CMD ["serve"]
