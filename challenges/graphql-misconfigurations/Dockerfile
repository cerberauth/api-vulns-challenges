FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/graphql-misconfigurations/ ./challenges/graphql-misconfigurations/

WORKDIR /app/challenges/graphql-misconfigurations
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /graphql-misconfigurations .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /graphql-misconfigurations /usr/bin/graphql-misconfigurations

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["graphql-misconfigurations"]
CMD ["serve"]
