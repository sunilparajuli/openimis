FROM golang:1.22-alpine AS build
WORKDIR /src
# go mod tidy must see the source to know which deps are used, so we copy
# everything first. This means a source change invalidates the dep cache,
# but it makes `docker compose up --build` work without a pre-existing
# go.sum (first-time UX matters more than rebuild speed here).
COPY . .
RUN go mod tidy && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM alpine:3.20
RUN adduser -D -u 10001 app
COPY --from=build /out/api /usr/local/bin/api
USER app
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/api"]
