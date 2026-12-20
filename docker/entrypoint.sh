#!/bin/sh
set -eu
cd /app

mkdir -p storage/app storage/framework/sessions storage/logs

if [ -z "${APP_KEY:-}" ]; then
	if [ -f storage/app/app.key ]; then
		APP_KEY=$(cat storage/app/app.key)
	else
		APP_KEY="base64:$(dd if=/dev/urandom bs=32 count=1 2>/dev/null | base64 | tr -d '\n')"
		printf '%s' "$APP_KEY" > storage/app/app.key
		chmod 600 storage/app/app.key
	fi
	export APP_KEY
fi

i=0
until ./app migrate --force; do
	i=$((i + 1))
	if [ "$i" -ge 30 ]; then
		echo "migrate failed after waiting for the database" >&2
		exit 1
	fi
	sleep 1
done

if [ "$#" -eq 0 ]; then
	exec ./app
fi
exec ./app "$@"
