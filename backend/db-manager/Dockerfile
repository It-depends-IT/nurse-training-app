FROM golang:1.26-alpine AS base
WORKDIR /src/db-manager

FROM base AS deps
COPY shared/go.mod shared/go.sum /src/shared/
COPY db-manager/go.mod db-manager/go.sum ./
RUN go mod download

FROM deps AS build
COPY shared/ /src/shared/
COPY db-manager/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app .

FROM gcr.io/distroless/static-debian12:nonroot AS runtime
COPY --from=build /out/app /app
USER 65532:65532

HEALTHCHECK NONE

ENTRYPOINT ["/app"]
