@echo off
setlocal
cd /d "%~dp0"
echo POZOR: Tohle neni finalni verze Cestiny.
echo Sestavujes a spoustis ji na vlastni nebezpeci.
echo.
go version >nul 2>nul
if errorlevel 1 (
  echo Chybi Go. Stahni ho z https://go.dev/dl a spust tenhle soubor znovu.
  goto konec
)
echo 1/2 Sestavuji zavadec v Go...
if exist zavadec\knihovna rmdir /s /q zavadec\knihovna
xcopy /e /i /q /y knihovna zavadec\knihovna >nul
cd zavadec
set CGO_ENABLED=0
go build -trimpath -o zavadec.exe .
if errorlevel 1 goto chyba
cd ..
echo 2/2 Zavadec preklada Cestinu...
zavadec\zavadec.exe prekladac/hlavni.cestina sestav prekladac/hlavni.cestina cestina-nova.exe --windows --bez-radku --zdroje .
if errorlevel 1 goto chyba
set SOUCET=
for /f "skip=1 delims=" %%s in ('certutil -hashfile cestina-nova.exe SHA256 2^>nul') do if not defined SOUCET set SOUCET=%%s
if defined SOUCET echo SHA256: %SOUCET%
echo Porovnej ho se souctem v howtobuild.html.
goto konec
:chyba
echo Sestaveni se nepovedlo.
:konec
pause
