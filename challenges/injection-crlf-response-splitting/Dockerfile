FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/injection-crlf-response-splitting/ ./challenges/injection-crlf-response-splitting/

WORKDIR /app/challenges/injection-crlf-response-splitting
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /injection-crlf-response-splitting .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /injection-crlf-response-splitting /usr/bin/injection-crlf-response-splitting

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["injection-crlf-response-splitting"]
CMD ["serve"]
