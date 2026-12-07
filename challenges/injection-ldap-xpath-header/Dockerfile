FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/injection-ldap-xpath-header/ ./challenges/injection-ldap-xpath-header/

WORKDIR /app/challenges/injection-ldap-xpath-header
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /injection-ldap-xpath-header .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /injection-ldap-xpath-header /usr/bin/injection-ldap-xpath-header

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["injection-ldap-xpath-header"]
CMD ["serve"]
