FROM busybox:1.36

WORKDIR /specs

COPY challenges/openapi-insecure-spec/specs/ ./

EXPOSE 8080

# this challenge ships static config files for a spec-level lint/static
# analysis command rather than a running API; the container just serves
# the documents over HTTP so they can be fetched for linting
ENTRYPOINT ["httpd", "-f", "-p", "8080", "-h", "/specs"]
