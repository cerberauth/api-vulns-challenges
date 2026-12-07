FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/verbose-errors-version-disclosure/ ./challenges/verbose-errors-version-disclosure/

WORKDIR /app/challenges/verbose-errors-version-disclosure
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /verbose-errors-version-disclosure .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /verbose-errors-version-disclosure /usr/bin/verbose-errors-version-disclosure

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["verbose-errors-version-disclosure"]
CMD ["serve"]
