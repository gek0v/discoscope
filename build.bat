@echo off
setlocal enabledelayedexpansion

REM ==============================================================================
REM DiscoScope Build & Automation Script (Windows)
REM ==============================================================================

set APP_NAME=discoscope
set LDFLAGS=-s -w
set GCFLAGS=

if "%1"=="clean" goto clean
if "%1"=="vet" goto vet
if "%1"=="test" goto test
if "%1"=="release" goto release
if "%1"=="all" goto all
if "%1"=="help" goto help
if "%1"=="" goto build

:build
if exist "resource.rc" (
    where windres >nul 2>nul
    if not errorlevel 1 (
        echo [DiscoScope] Compiling Windows resource icon...
        windres.exe -O coff -F pe-x86-64 -i resource.rc -o rsrc_windows_amd64.syso
    )
)
echo [DiscoScope] Compiling local optimized binary (%APP_NAME%.exe)...
set CGO_ENABLED=0
go build -ldflags="%LDFLAGS%" -trimpath -o %APP_NAME%.exe .
set CGO_ENABLED=
if errorlevel 1 (
    echo [ERROR] Local compilation failed.
    exit /b 1
)
echo [DiscoScope] Local build completed successfully: %APP_NAME%.exe
goto end

:vet
echo [DiscoScope] Running go vet...
go vet ./...
if errorlevel 1 (
    echo [ERROR] go vet failed.
    exit /b 1
)
echo [DiscoScope] go vet passed!
goto end

:test
echo [DiscoScope] Running test suite with race detector...
go test -v -race ./...
if errorlevel 1 (
    echo [ERROR] Tests failed.
    exit /b 1
)
echo [DiscoScope] All tests passed!
goto end

:release
echo [DiscoScope] Creating bin\ directory...
if not exist "bin" mkdir bin

echo [1/5] Building Windows amd64 (bin\%APP_NAME%-windows-amd64.exe)...
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
go build -ldflags="%LDFLAGS%" -trimpath -o bin\%APP_NAME%-windows-amd64.exe .
if errorlevel 1 (
    echo [ERROR] Windows amd64 build failed.
    exit /b 1
)

echo [2/5] Building Linux amd64 (bin\%APP_NAME%-linux-amd64)...
set GOOS=linux
set GOARCH=amd64
set CGO_ENABLED=0
go build -ldflags="%LDFLAGS%" -trimpath -o bin\%APP_NAME%-linux-amd64 .
if errorlevel 1 (
    echo [ERROR] Linux amd64 build failed.
    exit /b 1
)

echo [3/5] Building Linux arm64 (bin\%APP_NAME%-linux-arm64)...
set GOOS=linux
set GOARCH=arm64
set CGO_ENABLED=0
go build -ldflags="%LDFLAGS%" -trimpath -o bin\%APP_NAME%-linux-arm64 .
if errorlevel 1 (
    echo [ERROR] Linux arm64 build failed.
    exit /b 1
)

echo [4/5] Building macOS Darwin arm64 (Apple Silicon) (bin\%APP_NAME%-darwin-arm64)...
set GOOS=darwin
set GOARCH=arm64
set CGO_ENABLED=0
go build -ldflags="%LDFLAGS%" -trimpath -o bin\%APP_NAME%-darwin-arm64 .
if errorlevel 1 (
    echo [ERROR] Darwin arm64 build failed.
    exit /b 1
)

echo [5/5] Building macOS Darwin amd64 (Intel) (bin\%APP_NAME%-darwin-amd64)...
set GOOS=darwin
set GOARCH=amd64
set CGO_ENABLED=0
go build -ldflags="%LDFLAGS%" -trimpath -o bin\%APP_NAME%-darwin-amd64 .
if errorlevel 1 (
    echo [ERROR] Darwin amd64 build failed.
    exit /b 1
)

REM Reset environment variables
set GOOS=
set GOARCH=
set CGO_ENABLED=

echo [DiscoScope] Multi-OS cross-compilation release complete in bin/
dir bin
goto end

:all
call :clean
call :vet
call :test
call :build
call :release
goto end

:clean
echo [DiscoScope] Cleaning artifacts...
if exist "%APP_NAME%.exe" del /f /q "%APP_NAME%.exe"
if exist "bin" rd /s /q "bin"
echo [DiscoScope] Clean complete.
goto end

:help
echo DiscoScope Build Script
echo.
echo Usage: build.bat [command]
echo.
echo Commands:
echo   (none)   Build default local binary (discoscope.exe)
echo   vet      Run go vet static analysis
echo   test     Run test suite with race condition detection
echo   release  Cross-compile static binaries for Windows, Linux, and macOS
echo   all      Clean, vet, test, build, and release
echo   clean    Remove generated binaries and bin directory
echo   help     Display this help message
goto end

:end
endlocal
