FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/open-redirect/ ./challenges/open-redirect/

WORKDIR /app/challenges/open-redirect
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /open-redirect .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /open-redirect /usr/bin/open-redirect

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["open-redirect"]
CMD ["serve"]
