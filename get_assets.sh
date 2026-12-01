#!/bin/sh
# Download assets from upstream rather than keeping them here
set -e

if [ -n "${ASSET_VER}" ]; then
    URL=https://github.com/Twarner491/AvianVisitors/archive/${ASSET_VER}.tar.gz
else
    URL=https://github.com/Twarner491/AvianVisitors/archive/refs/heads/avian-visitors.tar.gz
fi
mkdir -p upstream_assets
echo $URL
curl -L $URL | tar -C upstream_assets --strip-components=1 -xzf -
for img in cutouts illustrations; do
    mkdir -p assets/$img
    cp -prf upstream_assets/avian/assets/$img/. assets/$img
done
rm -rf upstream_assets

