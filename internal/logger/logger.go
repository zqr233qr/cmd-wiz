package logger

import (
	"os"
	"path/filepath"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

var logFile *os.File

// Init initializes the global logger.
// If debug is true, it writes logs to ~/tmp/cmdwiz.log with Debug Level.
func Init(debug bool) {
	// Default to disabled/error only if not in debug mode
	zerolog.SetGlobalLevel(zerolog.Disabled)

	if !debug {
		return
	}

	zerolog.SetGlobalLevel(zerolog.DebugLevel)
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnixMs

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return
	}

	logDir := filepath.Join(homeDir, "tmp")
	if _, err := os.Stat(logDir); os.IsNotExist(err) {
		_ = os.MkdirAll(logDir, 0755)
	}

	path := filepath.Join(logDir, "cmdwiz.log")
	
	// Open file for appending
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return // Silently fail to interfere with stdout/stderr
	}
	logFile = f

	// Set global logger to write to this file
	// We use a console writer for the file to make it human-readable in tail -f, 
	// or use pure JSON if preferred. For debugging, human-readable is often nicer.
	// But let's stick to JSON for maximum data structure capability, or ConsoleWriter for readability.
	// Let's use ConsoleWriter which renders nicely even in files for tail -f
	output := zerolog.ConsoleWriter{Out: f, TimeFormat: "15:04:05.000"}
	log.Logger = zerolog.New(output).With().Timestamp().Caller().Logger()

	log.Debug().Str("path", path).Msg("Logger initialized")
}

// Close closes the log file handle
func Close() {
	if logFile != nil {
		logFile.Close()
	}
}