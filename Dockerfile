FROM node:22-alpine AS web
WORKDIR /src/web
COPY web/package*.json ./
RUN npm ci --registry=https://registry.npmmirror.com
COPY web/ ./
RUN npm run build
FROM golang:1.24-alpine AS build
WORKDIR /src
COPY server/ ./server/
RUN cd server && GOPROXY=https://goproxy.cn,direct go mod download && CGO_ENABLED=0 go build -o /out/llm-auth-demo ./cmd/server
FROM alpine:3.20
RUN addgroup -S app && adduser -S app -G app
WORKDIR /app
ENV WEB_DIST_DIR=/app/web/dist
COPY --from=build /out/llm-auth-demo ./llm-auth-demo
COPY --from=web /src/web/dist ./web/dist
RUN chown -R app:app /app
USER app
EXPOSE 8080
CMD ["./llm-auth-demo"]
