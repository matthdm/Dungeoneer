@echo off
rem Watch a bot play Dungeoneer. Runs from a scratch folder so the bot's
rem deaths and wins never touch your real save (src\meta.json).
rem Usage: autoplay.bat [speed] [runs]     e.g. autoplay.bat 4 2
setlocal
set SPEED=%1
if "%SPEED%"=="" set SPEED=1
set RUNS=%2
if "%RUNS%"=="" set RUNS=1
pushd "%~dp0"
go build -o dungeoneer.exe . || (popd & exit /b 1)
popd
set WORK=%TEMP%\dungeoneer-autoplay
if exist "%WORK%" rmdir /s /q "%WORK%"
mkdir "%WORK%\shots"
pushd "%WORK%"
"%~dp0dungeoneer.exe" -autoplay -autoplay-shots shots -autoplay-shot-every 600 -autoplay-ticks 200000 -autoplay-runs %RUNS% -autoplay-speed %SPEED%
popd
echo Screenshots: %WORK%\shots
