@echo off
chcp 65001 >nul
title Start Cloud Price Comparison System

echo.
echo ========================================
echo    Start Cloud Price Comparison System
echo ========================================
echo.

REM Step 1: Check required environments
echo Checking required environments...
echo.

REM Check Go
where go >nul 2>&1
if %errorlevel% neq 0 (
    echo ERROR: go is not installed or not in PATH
    echo.
    echo Please install Go from https://golang.org/dl/ and add it to PATH
    pause
    exit /b 1
)
echo ✓ go is installed: 
go version

REM Check Node.js
where node >nul 2>&1
if %errorlevel% neq 0 (
    echo ERROR: node is not installed or not in PATH
    echo.
    echo Please install Node.js from https://nodejs.org/ and add it to PATH
    pause
    exit /b 1
)
echo ✓ node is installed:
node --version

REM Check npm
where npm >nul 2>&1
if %errorlevel% neq 0 (
    echo ERROR: npm is not installed or not in PATH
    pause
    exit /b 1
)
echo ✓ npm is installed:
npm --version

echo.
echo All environments check passed.
echo.

REM Step 2: Check and kill processes if ports are occupied
echo Checking ports 8080 and 5173...
echo.

for /f "tokens=5" %%a in ('netstat -aon ^| findstr ":8080" ^| findstr "LISTENING"') do (
    echo Killing process on port 8080 (PID: %%a)
    taskkill /F /PID %%a >nul 2>&1
)

for /f "tokens=5" %%a in ('netstat -aon ^| findstr ":5173" ^| findstr "LISTENING"') do (
    echo Killing process on port 5173 (PID: %%a)
    taskkill /F /PID %%a >nul 2>&1
)

echo.
echo Port check completed.
echo.

REM Step 3: Compile backend if needed
set NEED_BUILD=0

if not exist "cloud-price-compare.exe" (
    set NEED_BUILD=1
) else (
    REM Compare modification times: if backend sources are newer than exe, rebuild
    for /f "delims=" %%i in ('dir /b /s /od backend\*.go') do (
        if "%%~ti" gtr "%%~ti cloud-price-compare.exe" (
            set NEED_BUILD=1
        )
    )
)

if %NEED_BUILD% equ 1 (
    echo Building backend...
    cd backend
    go build -o ..\cloud-price-compare.exe .
    if %errorlevel% neq 0 (
        echo.
        echo ERROR: Backend build failed
        echo Please check the error above and fix
        cd ..
        pause
        exit /b 1
    )
    cd ..
    echo ✓ Backend build completed
) else (
    echo ✓ Backend executable is up to date, skipping build
)
echo.

REM Step 4: Check frontend dependencies and install if needed
echo Checking frontend dependencies...
if not exist "frontend\node_modules" (
    echo Installing frontend dependencies...
    cd frontend
    call npm install
    if %errorlevel% neq 0 (
        echo.
        echo ERROR: npm install failed
        echo Please check the error above and fix
        cd ..
        pause
        exit /b 1
    )
    cd ..
    echo ✓ Dependencies installed
) else (
    echo ✓ Frontend dependencies already installed
)
echo.

REM Step 5: Start backend in new cmd window
echo Starting backend...
start cmd /k "title Cloud Price Compare Backend && echo Starting backend on port 8080... && echo. && cloud-price-compare.exe"
echo ✓ Backend started in separate window
echo.

REM Wait a second before starting frontend
timeout /t 1 /nobreak >nul

REM Step 6: Start frontend in new cmd window
echo Starting frontend...
start cmd /k "title Cloud Price Compare Frontend && cd frontend && echo Starting frontend dev server on port 5173... && echo. && npm run dev"
echo ✓ Frontend started in separate window
echo.

REM Step 7: Show access info
echo ========================================
echo.
echo All services started!
echo.
echo Frontend access address: http://localhost:5173
echo Backend API address: http://localhost:8080
echo.
echo Close this window to exit.
echo.
echo ========================================
echo.
pause
