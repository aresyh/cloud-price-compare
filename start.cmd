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
if errorlevel 1 (
    echo ERROR: go is not installed or not in PATH
    echo.
    echo Please install Go from https://golang.org/dl/ and add it to PATH
    echo.
    pause
    exit /b 1
)
echo ✓ go is installed: 
go version

echo.

REM Check Node.js
where node >nul 2>&1
if errorlevel 1 (
    echo ERROR: node is not installed or not in PATH
    echo.
    echo Please install Node.js from https://nodejs.org/ and add it to PATH
    echo.
    pause
    exit /b 1
)
echo ✓ node is installed:
node --version

echo.

REM Check npm
where npm >nul 2>&1
if errorlevel 1 (
    echo ERROR: npm is not installed or not in PATH
    echo.
    pause
    exit /b 1
)
echo ✓ npm is installed:
npm --version

echo.
echo All environments check passed.
echo.
pause
