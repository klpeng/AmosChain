package main

import (
	"log"
	"os"
)

var (
	InfoLogger  *log.Logger
	ErrorLogger *log.Logger
	MinerLogger *log.Logger
)

func initLoggers() {
	// 主程序日志
	InfoLogger = log.New(os.Stdout, "INFO: ", log.Ldate|log.Ltime)
	ErrorLogger = log.New(os.Stderr, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile)

	// 挖矿日志，只写文件，不输出到控制台
	minerLogFile, err := os.OpenFile("miner.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		ErrorLogger.Fatal("Failed to open miner.log:", err)
	}
	MinerLogger = log.New(minerLogFile, "MINER: ", log.Ldate|log.Ltime)
}

// LogInfo 输出信息级别日志到控制台
func LogInfo(format string, v ...interface{}) {
	if len(v) == 0 {
		InfoLogger.Println(format)
	} else {
		InfoLogger.Printf(format, v...)
	}
}

// LogError 输出错误级别日志到控制台
func LogError(format string, v ...interface{}) {
	if len(v) == 0 {
		ErrorLogger.Println(format)
	} else {
		ErrorLogger.Printf(format, v...)
	}
}

// LogMiner 输出挖矿日志到文件（不输出到控制台）
func LogMiner(format string, v ...interface{}) {
	if len(v) == 0 {
		MinerLogger.Println(format)
	} else {
		MinerLogger.Printf(format, v...)
	}
}
