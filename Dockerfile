FROM node:22-alpine AS web-build
WORKDIR /src/apps/web
COPY apps/web/package.json apps/web/package-lock.json ./
RUN npm ci
COPY apps/web/ ./
RUN npm run build

FROM golang:1.27-alpine AS api-build
WORKDIR /src/apps/api
COPY apps/api/go.mod apps/api/go.sum ./
RUN go mod download
COPY apps/api/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/ecigo-api ./cmd/server

FROM alpine:3.24
RUN apk upgrade --no-cache
RUN adduser -D -H -u 10001 ecigo
WORKDIR /app
COPY --from=api-build /out/ecigo-api /app/ecigo-api
COPY --from=web-build /src/apps/web/dist /app/web-dist
COPY apps/api/migrations /app/migrations
USER ecigo
ENV PORT=8080
EXPOSE 8080
ENTRYPOINT ["/app/ecigo-api"]
