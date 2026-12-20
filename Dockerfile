FROM node:24-alpine AS frontend
WORKDIR /src
COPY callcap/package.json callcap/package-lock.json ./
RUN npm ci
COPY callcap/ ./
RUN npm run build

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY callcap/ ./
COPY --from=frontend /src/public/build ./public/build
RUN CGO_ENABLED=0 GOPROXY=off go build -mod=vendor -o app .

FROM alpine:3.21
RUN apk add --no-cache ca-certificates wget \
	&& adduser -D -H -u 1000 callcap
WORKDIR /app
COPY --from=build /src/app /app/app
COPY --from=build /src/public /app/public
COPY callcap/storage /app/storage
COPY docker/entrypoint.sh /entrypoint.sh
RUN sed -i 's/\r$//' /entrypoint.sh \
	&& chmod 755 /entrypoint.sh \
	&& mkdir -p /app/storage/app /app/storage/framework/sessions /app/storage/logs \
	&& chown -R callcap:callcap /app
USER callcap
EXPOSE 8000
ENTRYPOINT ["/entrypoint.sh"]
