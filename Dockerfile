FROM golang:1.26-bookworm AS build
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/sitefactory ./cmd/sitefactory
RUN CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/sitefactory-backup ./cmd/sitefactory-backup

FROM debian:bookworm-slim
RUN useradd --create-home --uid 10001 sitefactory
WORKDIR /app
COPY --from=build /out/sitefactory /usr/local/bin/sitefactory
COPY --from=build /out/sitefactory-backup /usr/local/bin/sitefactory-backup
COPY backend/rules /app/backend/rules
COPY .env.example /app/.env.example
RUN mkdir -p /app/data /app/exports /app/workspaces && chown -R sitefactory:sitefactory /app
USER sitefactory
EXPOSE 8080
ENTRYPOINT ["sitefactory"]
CMD ["serve"]
