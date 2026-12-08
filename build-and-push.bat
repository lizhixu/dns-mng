@echo off
REM DNS Manager - Build and Push multi-architecture images to Docker Hub
REM Usage: build-and-push.bat [version]

setlocal

set VERSION=%1
if "%VERSION%"=="" set VERSION=latest

set DOCKER_USERNAME=jacyli
set IMAGE_NAME=dns-mng
set PLATFORMS=linux/amd64,linux/arm64
set BUILDER_NAME=dns-mng-multiarch

set BACKEND_IMAGE=%DOCKER_USERNAME%/%IMAGE_NAME%:backend
set BACKEND_VERSION_IMAGE=%DOCKER_USERNAME%/%IMAGE_NAME%:backend-%VERSION%
set FRONTEND_IMAGE=%DOCKER_USERNAME%/%IMAGE_NAME%:frontend
set FRONTEND_VERSION_IMAGE=%DOCKER_USERNAME%/%IMAGE_NAME%:frontend-%VERSION%

echo.
echo Building multi-architecture DNS Manager images...
echo Version: %VERSION%
echo Platforms: %PLATFORMS%
echo.

echo Logging in to Docker Hub...
docker login
if errorlevel 1 goto :error

echo Preparing multi-architecture Buildx builder...
docker buildx inspect %BUILDER_NAME% >nul 2>&1
if errorlevel 1 docker buildx create --name %BUILDER_NAME% --driver docker-container --use
if errorlevel 1 goto :error
docker buildx use %BUILDER_NAME%
if errorlevel 1 goto :error
docker buildx inspect --bootstrap
if errorlevel 1 goto :error

echo Building and pushing backend image...
docker buildx build --platform %PLATFORMS% --push -t %BACKEND_VERSION_IMAGE% -t %BACKEND_IMAGE% ./backend
if errorlevel 1 goto :error

echo Building and pushing frontend image...
docker buildx build --platform %PLATFORMS% --push -t %FRONTEND_VERSION_IMAGE% -t %FRONTEND_IMAGE% ./frontend
if errorlevel 1 goto :error

echo.
echo All multi-architecture images pushed successfully.
echo Backend:  %BACKEND_VERSION_IMAGE%
echo Backend:  %BACKEND_IMAGE%
echo Frontend: %FRONTEND_VERSION_IMAGE%
echo Frontend: %FRONTEND_IMAGE%
echo.
echo To use the images:
echo   docker-compose pull
echo   docker-compose up -d
echo.
goto :end

:error
echo.
echo Build or push failed.
echo.
exit /b 1

:end
endlocal
