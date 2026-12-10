#!/bin/sh
# Starts Autobudget in a container. The first start generates an app key in the storage volume
# (unless APP_KEY is set) and every start runs migrations. With SEED_DEMO_DATA=true the first
# start also loads a sample household (demo@autobudget.test, password "password").
set -e

key_file=storage/app/.app_key
seeded_file=storage/app/.seeded

# The app reads .env from its directory; variables from compose take precedence over it.
[ -f .env ] || cp .env.example .env

if [ "$1" = "serve" ]; then
    if [ -z "${APP_KEY:-}" ]; then
        if [ ! -s "$key_file" ]; then
            autobudget key:generate --show > "$key_file"
            echo "Generated an app key in the storage volume. Keep the volume, or set APP_KEY, so sign-ins survive a redeploy."
        fi
        APP_KEY=$(cat "$key_file")
        export APP_KEY
    fi

    # SQLite creates its database file, but not the folder it goes in.
    case "${DATABASE_URL:-}" in
        sqlite:*)
            db_path=${DATABASE_URL#sqlite:}
            db_path=${db_path#//}
            db_path=${db_path%%\?*}
            [ "$db_path" = ":memory:" ] || mkdir -p "$(dirname "$db_path")"
            ;;
    esac

    autobudget migrate --force

    if [ "${SEED_DEMO_DATA:-false}" = "true" ] && [ ! -f "$seeded_file" ]; then
        autobudget db:seed --force
        touch "$seeded_file"
        echo "Seeded the sample household. Sign in as demo@autobudget.test with password \"password\"."
    fi

    exec autobudget
fi

exec autobudget "$@"
