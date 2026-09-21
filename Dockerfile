FROM gcr.io/distroless/static-debian12:nonroot
ARG TARGETPLATFORM
COPY ${TARGETPLATFORM}/stargo /stargo
USER nonroot:nonroot
ENTRYPOINT ["/stargo"]