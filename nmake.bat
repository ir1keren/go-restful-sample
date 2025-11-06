@echo off
REM Build wrapper for Visual Studio nmake
REM Usage: build.bat [target]
REM Example: build.bat help

REM Check if nmake.exe is already in PATH (VS environment already initialized)
where nmake.exe >nul 2>nul
if %errorlevel% equ 0 (
    REM nmake is already available, just use it
    nmake.exe %*
    exit /b %errorlevel%
)

REM nmake not found, try to find Visual Studio installation using vswhere
setlocal EnableDelayedExpansion
set "VSWHERE=%ProgramFiles(x86)%\Microsoft Visual Studio\Installer\vswhere.exe"

if exist "!VSWHERE!" (
    REM Use vswhere to find the latest VS installation
    for /f "usebackq delims=" %%i in (`"!VSWHERE!" -latest -property installationPath 2^>nul`) do (
        set "VSINSTALLPATH=%%i"
    )
    
    if defined VSINSTALLPATH (
        if exist "!VSINSTALLPATH!\Common7\Tools\VsDevCmd.bat" (
            call "!VSINSTALLPATH!\Common7\Tools\VsDevCmd.bat"
            nmake.exe %*
            exit /b !errorlevel!
        )
    )
)

REM Fallback: Try hardcoded paths for VS 2022
if exist "C:\Program Files\Microsoft Visual Studio\2022\Community\Common7\Tools\VsDevCmd.bat" (
    call "C:\Program Files\Microsoft Visual Studio\2022\Community\Common7\Tools\VsDevCmd.bat"
    nmake.exe %*
) else if exist "C:\Program Files\Microsoft Visual Studio\2022\Professional\Common7\Tools\VsDevCmd.bat" (
    call "C:\Program Files\Microsoft Visual Studio\2022\Professional\Common7\Tools\VsDevCmd.bat"
    nmake.exe %*
) else if exist "C:\Program Files\Microsoft Visual Studio\2022\Enterprise\Common7\Tools\VsDevCmd.bat" (
    call "C:\Program Files\Microsoft Visual Studio\2022\Enterprise\Common7\Tools\VsDevCmd.bat"
    nmake.exe %*
) else (
    echo ERROR: Visual Studio not found!
    echo Please install Visual Studio 2022 with C++ build tools or use build.ps1 instead.
    echo.
    echo You can download Visual Studio from:
    echo https://visualstudio.microsoft.com/downloads/
    exit /b 1
)
endlocal
