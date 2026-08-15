FROM golang:1.25.3-alpine AS builder

WORKDIR /src

RUN apk --no-cache add build-base make ca-certificates tzdata

RUN adduser \
    --disabled-password \
    --gecos "" \
    --home "/nonexistent" \
    --shell "/sbin/nologin" \
    --no-create-home \
    --uid 10001 \
    appuser

RUN mkdir /app-data && chown 10001:10001 /app-data

COPY go.mod go.sum Makefile ./

RUN make install

COPY . .

RUN make build

FROM scratch AS final

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /etc/passwd /etc/passwd
COPY --from=builder /etc/group /etc/group

COPY --from=builder --chown=10001:10001 /app-data /app-data
COPY --from=builder /src/mock /app-data/mock
COPY --from=builder /src/bin/find-me-a-job /bin/find-me-a-job

USER appuser:appuser

WORKDIR /app-data

ENTRYPOINT [ "/bin/find-me-a-job" ]
