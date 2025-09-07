@echo off
chcp 65001
color 0A

REM go clean --modcache
REM go mod tidy
REM go mod Vendor
del ".\excelToJsonGo" /f /q
del ".\excelToJsonGo.exe" /f /q
set CGO_ENABLED=1
go build -ldflags="-s -w"  -trimpath -mod=readonly -o excelToJsonGo.exe
set GOOS=linux
set GOARCH=amd64
go build  -ldflags="-s -w"  -trimpath -mod=readonly -o excelToJsonGo
.\upx\upx.exe -9 --brute .\excelToJsonGo.exe
.\upx\upx.exe -9 --brute .\excelToJsonGo
pause
