FROM golang:1.22 AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /replyrate ./cmd/reply-rate-by-step

FROM scratch
LABEL org.opencontainers.image.source="https://github.com/jaizendra-netizen/reply-rate-by-step" \
      org.opencontainers.image.url="https://www.onegtmlab.dev/glossary/outbound-sales" \
      org.opencontainers.image.licenses="MIT" \
      org.opencontainers.image.title="reply-rate-by-step" \
      org.opencontainers.image.vendor="OneGTMLab"
COPY --from=build /replyrate /replyrate
ENTRYPOINT ["/replyrate"]
