package main

import (
	"flag"
	"io"
	"io/ioutil"
	"log/slog"
	"os"
	"time"

	"k8s.io/apimachinery/pkg/api/resource"
)

var (
	argMemTotal         = flag.String("mem-total", "0", "total memory to be consumed. Memory will be consumed via multiple allocations.")
	argMemStepSize      = flag.String("mem-alloc-size", "4Ki", "amount of memory to be consumed in each allocation")
	argMemSleepDuration = flag.Duration("mem-alloc-sleep", time.Millisecond, "duration to sleep between allocations")
	argCpus             = flag.Int("cpus", 0, "total number of CPUs to utilize")
	buffer              [][]byte
)

func init() {
	logLevel := &slog.LevelVar{}
	if logLevelEnv := os.Getenv("LOG_LEVEL"); logLevelEnv != "" {
		switch logLevelEnv {
		case "ERROR":
			logLevel.Set(slog.LevelError)
		case "WARN":
			logLevel.Set(slog.LevelWarn)
		case "INFO":
			logLevel.Set(slog.LevelInfo)
		case "DEBUG":
			logLevel.Set(slog.LevelDebug)
		default:
			logLevel.Set(slog.LevelInfo)
		}
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	}))

	// Replace the default logger
	slog.SetDefault(logger)
}

func main() {
	flag.Parse()

	total := resource.MustParse(*argMemTotal)
	stepSize := resource.MustParse(*argMemStepSize)

	slog.Info("Allocating memory", "total_memory", total.String(), "chunks", stepSize.String(), "duration_between_allocations", *argMemSleepDuration)
	
	burnCPU()
	allocateMemory(total, stepSize)
	
	slog.Info("Allocated memory", "total_memory", total.String())

	select {}
}

func burnCPU() {
	src, err := os.Open("/dev/zero")
	if err != nil {
		slog.Error("failed to open /dev/zero", "error", err)

		os.Exit(1)
	}

	for i := 0; i < *argCpus; i++ {
		slog.Info("Spawning a thread to consume CPU")

		go func() {
			_, err := io.Copy(ioutil.Discard, src)
			if err != nil {
				slog.Error("failed to copy from /dev/zero to /dev/null", "error", err)

				os.Exit(1)
			}
		}()
	}
}

func allocateMemory(total, stepSize resource.Quantity) {
	for i := int64(1); i*stepSize.Value() <= total.Value(); i++ {
		newBuffer := make([]byte, stepSize.Value())

		for i := range newBuffer {
			newBuffer[i] = 0
		}

		buffer = append(buffer, newBuffer)

		time.Sleep(*argMemSleepDuration)
	}
}
