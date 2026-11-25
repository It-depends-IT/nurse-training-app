FROM golang:1.26-alpine AS base
WORKDIR /src/queue_worker

FROM base AS deps
COPY shared/go.mod shared/go.sum /src/shared/
COPY queue_worker/go.mod queue_worker/go.sum ./
RUN go mod download

FROM deps AS build
COPY shared/ /src/shared/
COPY queue_worker/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app .

FROM gcr.io/distroless/static-debian12:nonroot AS runtime
COPY --from=build /out/app /app

ENTRYPOINT ["/app"]
