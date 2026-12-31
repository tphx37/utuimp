#!/usr/bin/env bash
# Build the release companion and its notices for a supported Rust target.
set -euo pipefail

target=${1:?usage: build-librespot.sh TARGET OUTPUT_DIRECTORY}
output=${2:?usage: build-librespot.sh TARGET OUTPUT_DIRECTORY}
case "$target" in
    x86_64-pc-windows-msvc)
        name=utuimp-librespot.exe
        export CARGO_TARGET_X86_64_PC_WINDOWS_MSVC_RUSTFLAGS="-C target-feature=+crt-static"
        ;;
    x86_64-unknown-linux-gnu|aarch64-apple-darwin|x86_64-apple-darwin) name=utuimp-librespot ;;
    *) echo "Unsupported librespot target: $target" >&2; exit 1 ;;
esac
repo=$(cd -- "$(dirname -- "$0")/.." && pwd)
license_config="$repo/packaging/librespot"
revision=$(cat "$license_config/REVISION")
features=rustls-tls-native-roots,rodio-backend
source_url=https://github.com/stefanbd/librespot
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
source="$work/source"

git init -q "$source"
git -C "$source" fetch --quiet --depth 1 "$source_url.git" "$revision"
git -C "$source" checkout --quiet --detach FETCH_HEAD
test "$(git -C "$source" rev-parse HEAD)" = "$revision"

{ printf 'targets = ["%s"]\n' "$target"; cat "$license_config/about.toml"; } > "$work/about.toml"
cargo about generate --manifest-path "$source/Cargo.toml" --config "$work/about.toml" \
    --locked --fail --no-default-features --features "$features" \
    "$license_config/about.hbs" > "$work/NOTICE-librespot.html"
test -s "$work/NOTICE-librespot.html"

rustup target add "$target"
cargo build --manifest-path "$source/Cargo.toml" --target-dir "$work/target" --target "$target" --release --locked \
    --no-default-features --features "$features" --bin librespot
built="$work/target/$target/release/librespot"
if [[ "$name" == *.exe ]]; then built="$built.exe"; fi
if [[ "$(rustc -vV | sed -n 's/^host: //p')" == "$target" ]]; then
    version=$("$built" --version)
    printf '%s\n' "$version"
    [[ "$version" == *"${revision:0:7}"* ]]
fi

mkdir -p "$output"
cp "$source/LICENSE" "$work/LICENSE-librespot"
printf '\nSource revision: %s/tree/%s\n\nSee NOTICE-librespot.html for dependency licenses and corresponding sources.\n' \
    "$source_url" "$revision" >> "$work/LICENSE-librespot"
install -m 755 "$built" "$output/$name"
install -m 644 "$work/LICENSE-librespot" "$work/NOTICE-librespot.html" "$output/"
