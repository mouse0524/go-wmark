@echo off
setlocal

REM ============================================================
REM  go-watermark 编译脚本 (Windows)
REM ============================================================

set "PROJECT_DIR=%~dp0"
set "BIN_NAME=wmark"
set "BIN_PATH=%PROJECT_DIR%%BIN_NAME%.exe"
set "MAIN_PATH=.\cmd\wmark"

REM 默认目标:build
if "%~1"=="" goto :build

if /i "%~1"=="build" goto :build
if /i "%~1"=="test" goto :test
if /i "%~1"=="integration" goto :integration
if /i "%~1"=="all" goto :all
if /i "%~1"=="clean" goto :clean
if /i "%~1"=="install" goto :install
if /i "%~1"=="help" goto :help
if /i "%~1"=="-h" goto :help
if /i "%~1"=="--help" goto :help

echo [ERROR] 未知目标: %~1
echo.
call :help
exit /b 1

:build
echo [BUILD] 编译 %BIN_NAME%.exe
go build -o "%BIN_PATH%" %MAIN_PATH%
if errorlevel 1 (
    echo [FAIL] 编译失败
    exit /b 1
)
echo [OK] 输出: %BIN_PATH%
exit /b 0

:test
echo [TEST] 运行单元测试
go test ./...
if errorlevel 1 (
    echo [FAIL] 单元测试失败
    exit /b 1
)
echo [OK] 单元测试通过
exit /b 0

:integration
echo [TEST] 运行单元 + 集成测试
go test ./...
if errorlevel 1 exit /b 1
go test -tags integration ./test/... -v
if errorlevel 1 (
    echo [FAIL] 集成测试失败
    exit /b 1
)
echo [OK] 全部测试通过
exit /b 0

:all
call :build
if errorlevel 1 exit /b 1
call :test
if errorlevel 1 exit /b 1
call :integration
if errorlevel 1 exit /b 1
echo [OK] build + test + integration 全部通过
exit /b 0

:clean
echo [CLEAN] 清理构建产物
if exist "%BIN_PATH%" del /f /q "%BIN_PATH%"
go clean
echo [OK] 清理完成
exit /b 0

:install
call :build
if errorlevel 1 exit /b 1
echo [INSTALL] 安装到 GOPATH\bin
go install %MAIN_PATH%
if errorlevel 1 (
    echo [FAIL] 安装失败
    exit /b 1
)
echo [OK] 已安装,可在命令行使用 %BIN_NAME%
exit /b 0

:help
echo go-watermark 编译脚本
echo.
echo 用法: build.bat [target]
echo.
echo 目标:
echo   build         编译 wmark.exe (默认)
echo   test          运行单元测试
echo   integration   运行单元 + 集成测试
echo   all           build + test + integration
echo   install       编译并安装到 GOPATH\bin
echo   clean         清理构建产物
echo   help          显示此帮助
echo.
echo 示例:
echo   build.bat              REM 编译
echo   build.bat test         REM 跑单测
echo   build.bat all          REM 全量验证
echo   build.bat install      REM 编译并安装
exit /b 0
