@echo off
REM 启动 social API 服务（圈子/动态）
setlocal enabledelayedexpansion

for %%i in ("%~dp0..") do set "ROOT_DIR=%%~fi"

wt new-tab --title "Social API" cmd /k "cd /d !ROOT_DIR!\app\social\social_api && go run social.go"
