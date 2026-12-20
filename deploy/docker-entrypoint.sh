#!/bin/sh
set -e

# Fix application and data directory permissions when running as root.
# Docker named volumes / host bind-mounts or existing container layers may be owned by root,
# preventing the non-root sub2api user from writing files or performing in-place updates.
if [ "$(id -u)" = "0" ]; then
    mkdir -p /app/data
    # Ensure /app itself is writable by sub2api for in-place binary updates (non-recursive).
    chown sub2api:sub2api /app 2>/dev/null || true
    # Use || true to avoid failure on read-only mounted files (e.g. config.yaml:ro)
    chown -R sub2api:sub2api /app/data 2>/dev/null || true
    # Re-invoke this script as sub2api so the flag-detection below
    # also runs under the correct user.
    exec su-exec sub2api "$0" "$@"
fi

# Compatibility: if the first arg looks like a flag (e.g. --help),
# prepend the default binary so it behaves the same as the old
# ENTRYPOINT ["/app/sub2api"] style.
if [ "${1#-}" != "$1" ]; then
    set -- /app/sub2api "$@"
fi

exec "$@"
