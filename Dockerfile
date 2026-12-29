FROM --platform=$BUILDPLATFORM node:26-slim AS frontend
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY frontend .
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd cmd
COPY internal internal
COPY --from=frontend /src/internal/web/dist internal/web/dist
ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /fortidsminder ./cmd/fortidsminder

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /fortidsminder /fortidsminder
EXPOSE 8080
ENTRYPOINT ["/fortidsminder"]
CMD ["serve"]
