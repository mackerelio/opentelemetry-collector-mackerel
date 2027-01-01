@echo off
rem =====================================================================
rem  Build the Windows x64 binary and MSI installer for otelcol-mackerel.
rem
rem  Requirements (on a Windows machine):
rem    - Go (version from ..\..\..\go.mod)
rem    - WiX Toolset v5, installed as a .NET tool:
rem        dotnet tool install --global wix --version 5.0.2
rem      (the `wix` command must be on PATH)
rem
rem  Usage:
rem    build.bat <version>        e.g.  build.bat 0.18.1
rem
rem  Output:
rem    build\otelcol-mackerel.exe
rem    build\otelcol-mackerel_<version>_windows_amd64.zip   (standalone binary)
rem    build\otelcol-mackerel-x64-<version>.msi             (service installer)
rem =====================================================================
setlocal

if "%~1"=="" (
  echo Usage: build.bat ^<version^>   e.g.  build.bat 0.18.1
  exit /b 1
)
set VERSION=%~1

cd /d "%~dp0"

echo === Generating collector sources (OpenTelemetry Collector Builder) ===
pushd ..
call go generate .
if errorlevel 1 ( popd & echo go generate failed & exit /b 1 )
popd

echo === Building otelcol-mackerel.exe (windows/amd64) ===
if not exist build mkdir build
pushd ..\_build
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
call go build -ldflags "-s -w" -o "%~dp0build\otelcol-mackerel.exe" .
if errorlevel 1 ( popd & echo go build failed & exit /b 1 )
popd

echo === Packaging standalone zip ===
powershell -NoProfile -Command "Compress-Archive -Force -Path 'build\otelcol-mackerel.exe' -DestinationPath 'build\otelcol-mackerel_%VERSION%_windows_amd64.zip'"
if errorlevel 1 ( echo zip failed & exit /b 1 )

echo === Ensuring WiX UI extension is available ===
rem Extension version must match the wix tool version (v5.0.2).
call wix extension add -g WixToolset.UI.wixext/5.0.2
if errorlevel 1 ( echo failed to add WiX UI extension & exit /b 1 )

echo === Building MSI (wix build) ===
call wix build -arch x64 -d Version=%VERSION% -ext WixToolset.UI.wixext -out "build\otelcol-mackerel-x64-%VERSION%.msi" otelcol-mackerel.wxs
if errorlevel 1 ( echo wix build failed & exit /b 1 )

echo.
echo === Done: build\otelcol-mackerel-x64-%VERSION%.msi ===
endlocal
