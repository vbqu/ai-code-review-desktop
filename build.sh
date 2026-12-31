#!/bin/sh
set -eu
go test ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w" -o ForgeDeskSetup.exe .
