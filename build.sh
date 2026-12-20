#!/bin/sh
set -e
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w -H=windowsgui" -o ../JuiceDash-0.3.exe .
