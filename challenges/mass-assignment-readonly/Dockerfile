FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/mass-assignment-readonly/ ./challenges/mass-assignment-readonly/

WORKDIR /app/challenges/mass-assignment-readonly
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /mass-assignment-readonly .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /mass-assignment-readonly /usr/bin/mass-assignment-readonly

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["mass-assignment-readonly"]
CMD ["serve"]
