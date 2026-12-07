FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/exposed-files-base-path/ ./challenges/exposed-files-base-path/

WORKDIR /app/challenges/exposed-files-base-path
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /exposed-files-base-path .

FROM gcr.io/distroless/static-debian11:nonroot AS runner

WORKDIR /

COPY --from=builder --chown=nonroot:nonroot /exposed-files-base-path /usr/bin/exposed-files-base-path

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["exposed-files-base-path"]
CMD ["serve"]
