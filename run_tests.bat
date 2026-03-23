@echo off
REM AmosChain 测试运行脚本

echo ========================================
echo AmosChain Test Runner
echo ========================================
echo.

REM 检查 Go 是否安装
go version >nul 2>&1
if errorlevel 1 (
    echo [ERROR] Go is not installed or not in PATH
    exit /b 1
)

echo [INFO] Running all tests...
echo.

REM 运行所有测试并生成覆盖率
go test -v -coverprofile=coverage.out ./... 2>&1 | tee test_output.txt

REM 检查测试结果
if errorlevel 1 (
    echo.
    echo ========================================
    echo [FAILED] Some tests failed
    echo ========================================
    echo.
    echo See test_output.txt for details
    exit /b 1
)

echo.
echo ========================================
echo [SUCCESS] All tests passed!
echo ========================================
echo.

REM 生成 HTML 覆盖率报告
echo [INFO] Generating coverage report...
go tool cover -html=coverage.out -o coverage.html

echo [INFO] Coverage report saved to coverage.html
echo.

REM 显示覆盖率摘要
echo [INFO] Coverage summary:
go tool cover -func=coverage.out | findstr "total:"

echo.
echo Done!
pause
