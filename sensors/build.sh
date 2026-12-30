#!/bin/bash
set -eu
cd "$(dirname "$0")"
dotnet restore --locked-mode
dotnet build -c Release --no-restore
(cd bin/Release/net472/win-x64 && LC_ALL=C sha256sum *.dll LinkDesk.Sensors.exe LinkDesk.Sensors.exe.config) > ../desktop/helper.sha256
