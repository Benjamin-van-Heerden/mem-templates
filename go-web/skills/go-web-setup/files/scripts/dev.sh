#!/bin/sh
# The development loop behind `mise run dev`. portless sets PORT (where the browser connects) and PORTLESS_URL;
# templ's proxy listens on PORT, reloads the browser after changes, and forwards to the app on PORT + 1000.
set -eu
PORT="${PORT:-7331}"
export HTTP_ADDR="127.0.0.1:$((PORT + 1000))"
trap 'kill 0' INT TERM EXIT
tailwindcss -i assets/css/app.css -o assets/css/output.css --watch=always &
go tool shadcn-templ bundle --watch --silent &
go tool templ generate --watch --open-browser=false \
  --proxy="http://$HTTP_ADDR" --proxyport="$PORT" --proxybind=127.0.0.1 \
  --cmd="go run ./cmd/app"
