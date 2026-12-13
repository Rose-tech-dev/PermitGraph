@echo off
setlocal
cd /d "%~dp0"
if exist "bin\permitgraph.exe" (
  "bin\permitgraph.exe" plan --input examples\settlement.json --at 2026-11-10T10:00:00Z
) else (
  go run ./cmd/permitgraph plan --input examples\settlement.json --at 2026-11-10T10:00:00Z
)
echo.
pause
