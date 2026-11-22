@echo off
REM 初始化 beaver_circle / beaver_moment 库表（圈子/动态）
setlocal enabledelayedexpansion

for %%i in ("%~dp0..") do set "ROOT_DIR=%%~fi"

wt new-tab --title "Social DB Init" cmd /k "cd /d !ROOT_DIR! && go run main.go -db"
