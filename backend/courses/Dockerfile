FROM golang:1.26-alpine AS base
WORKDIR /src/courses

FROM base AS deps
COPY shared/go.mod shared/go.sum /src/shared/
COPY courses/go.mod courses/go.sum ./
RUN go mod download

FROM deps AS build
COPY shared/ /src/shared/
COPY courses/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app .

FROM gcr.io/distroless/static-debian12:nonroot AS runtime
COPY --from=build /out/app /app
USER 65532:65532
ENV PORT=8080
EXPOSE 8080

HEALTHCHECK --interval=10s --timeout=5s --start-period=15s --retries=3 \
    CMD ["/app", "healthcheck"]

ENTRYPOINT ["/app"]
