#!/bin/sh
# The VM's deploy agent, run every minute by APP-deploy.timer. When the repository's latest GitHub Release is newer
# than the installed one, it downloads the binary, checks its sha256, installs it beside the previous releases,
# switches /opt/APP/current to it and restarts the service. If /healthz does not report the new version within 60
# seconds, it switches back. GitHub is read with a read-only fine-grained token; nothing on GitHub can reach the VM.
#
# Settings, in /etc/APP/deploy.env: REPO (owner/name), APP (the service name); the token in /etc/APP/github-token.
set -eu
. /etc/"${APP:?}"/deploy.env
TOKEN=$(cat /etc/"$APP"/github-token)
ROOT=/opt/"$APP"
API=https://api.github.com/repos/"$REPO"
HEALTH=http://127.0.0.1:${PORT:-8080}/healthz

gh() { curl -fsSL --max-time 60 -H "Authorization: Bearer $TOKEN" -H "X-GitHub-Api-Version: 2022-11-28" "$@"; }

release=$(gh -H "Accept: application/vnd.github+json" "$API/releases/latest")
tag=$(printf '%s' "$release" | jq -r .tag_name)
[ -n "$tag" ] && [ "$tag" != null ] || { echo "no release found" >&2; exit 1; }
current=$(readlink "$ROOT/current" 2>/dev/null | xargs -r basename || true)
[ "$tag" = "$current" ] && exit 0

asset_url() { printf '%s' "$release" | jq -r --arg n "$1" '.assets[] | select(.name == $n) | .url'; }
dir="$ROOT/releases/$tag"
mkdir -p "$dir"
gh -H "Accept: application/octet-stream" -o "$dir/app" "$(asset_url app-linux-amd64)"
gh -H "Accept: application/octet-stream" -o "$dir/sha256sums.txt" "$(asset_url sha256sums.txt)"
(cd "$dir" && sed 's/app-linux-amd64/app/' sha256sums.txt | sha256sum -c --quiet -) || { echo "checksum mismatch for $tag" >&2; rm -rf "$dir"; exit 1; }
chmod 0755 "$dir/app"

previous=$(readlink "$ROOT/current" 2>/dev/null || true)
ln -sfn "$dir" "$ROOT/current.new" && mv -T "$ROOT/current.new" "$ROOT/current"
systemctl restart "$APP"

for _ in $(seq 1 30); do
  if curl -fsS --max-time 2 "$HEALTH" 2>/dev/null | grep -q "ok $tag"; then
    echo "deployed $tag"
    ls -1dt "$ROOT"/releases/* | tail -n +6 | xargs -r rm -rf   # keep the last five releases
    exit 0
  fi
  sleep 2
done

echo "$tag did not become healthy; rolling back to ${previous:-nothing}" >&2
if [ -n "$previous" ]; then
  ln -sfn "$previous" "$ROOT/current.new" && mv -T "$ROOT/current.new" "$ROOT/current"
  systemctl restart "$APP"
fi
rm -rf "$dir"
exit 1
