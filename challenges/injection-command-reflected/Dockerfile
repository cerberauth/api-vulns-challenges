FROM golang:1.27 AS builder

WORKDIR /app

COPY common/ ./common/
COPY challenges/injection-command-reflected/ ./challenges/injection-command-reflected/

WORKDIR /app/challenges/injection-command-reflected
RUN CGO_ENABLED=0 GOWORK=off GOOS=linux go build -o /injection-command-reflected .

# the vulnerable mode shells out, so the runner needs a shell
FROM busybox:1.36 AS runner

WORKDIR /

COPY --from=builder --chown=65534:65534 /injection-command-reflected /usr/bin/injection-command-reflected

EXPOSE 8080

USER 65534:65534

ENTRYPOINT ["injection-command-reflected"]
CMD ["serve"]
