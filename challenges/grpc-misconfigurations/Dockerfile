FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/grpc-misconfigurations/ ./challenges/grpc-misconfigurations/

WORKDIR /app/challenges/grpc-misconfigurations
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /grpc-misconfigurations .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /grpc-misconfigurations /usr/bin/grpc-misconfigurations

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["grpc-misconfigurations"]
CMD ["serve"]
