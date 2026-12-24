#!/bin/sh
set -e
cd "$(dirname "$0")"
echo "POZOR: Tohle není finální verze Češtiny."
echo "Sestavuješ a spouštíš ji na vlastní nebezpečí."
echo
rm -rf zavadec/knihovna
cp -r knihovna zavadec/knihovna
(cd zavadec && CGO_ENABLED=0 go build -trimpath -o zavadec .)
./zavadec/zavadec prekladac/hlavni.cestina sestav prekladac/hlavni.cestina cestina-nova.exe --windows --bez-radku --zdroje .
sha256sum cestina-nova.exe
echo "Porovnej ho se součtem v howtobuild.html."
