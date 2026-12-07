FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/injection-xxe/ ./challenges/injection-xxe/

WORKDIR /app/challenges/injection-xxe
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /injection-xxe .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /injection-xxe /usr/bin/injection-xxe

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["injection-xxe"]
CMD ["serve"]
